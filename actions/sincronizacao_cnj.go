package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/juridico/cnj"
	"app/juridico/domain"
	"app/juridico/orquestrador"
	"app/models"
	"app/services"
)

// SincronizarMovimentacoesGlobalPorCNJ atualiza todos os processos correspondentes nas carteiras
// de clientes ativos a partir de um snapshot obtido do DataJud/Orquestrador, sem novas chamadas externas.
func SincronizarMovimentacoesGlobalPorCNJ(ctx context.Context, apiProc *domain.Processo) int {
	if ctx == nil || apiProc == nil {
		return 0
	}
	alvoCNJ := strings.TrimSpace(apiProc.Numero)
	if parsed := cnj.Parse(alvoCNJ); parsed.Valido {
		alvoCNJ = parsed.Formatado
	}
	if alvoCNJ == "" {
		return 0
	}

	procs, err := model.Query[models.ProcessoJuridico]().
		WhereEq("numero_cnj", alvoCNJ).
		Get(ctx)
	if err != nil || len(procs) == 0 {
		return 0
	}

	totalNovas := 0
	now := time.Now().UTC()
	for i := range procs {
		novas := SincronizarMovimentacoesEmProcExistente(ctx, &procs[i], apiProc)
		totalNovas += novas
		_, _ = db.Exec(ctx, `UPDATE processos_juridicos SET ultimo_sincronizado_em = ?, updated_at = ? WHERE id = ?`, now, now, procs[i].ID)
	}
	return totalNovas
}

// ProcessarFilaSincronizacaoCNJ consome itens pendentes na fila_sincronizacao_cnj (gerados quando
// um tribunal responde HTTP 429 ou timeout no DataJud), consultando em lote por tribunal (`terms`).
func ProcessarFilaSincronizacaoCNJ(ctx context.Context, limite int) (verificados int, sincronizados int, reagendados int) {
	res := ProcessarFilaSincronizacaoCNJComMetricas(ctx, limite, "manual")
	return res.ItensProcessados, res.ItensConcluidos, res.ItensReagendados
}

func ProcessarFilaSincronizacaoCNJComMetricas(ctx context.Context, limite int, origem string) orquestrador.ExecucaoFilaCNJMetricas {
	inicio := time.Now().UTC()
	if limite <= 0 {
		limite = 100
	}
	svcs := services.From(ctx)
	if svcs == nil || svcs.DataJud == nil || svcs.Cache == nil {
		return orquestrador.ExecucaoFilaCNJMetricas{Origem: origem}
	}

	// Mantém execução abaixo da trava WithoutOverlappingFor(4m) do scheduler
	ctxRun := ctx
	var cancel context.CancelFunc
	const janelaMax = 3*time.Minute + 30*time.Second
	if dl, ok := ctx.Deadline(); !ok || time.Until(dl) > janelaMax {
		ctxRun, cancel = context.WithTimeout(ctx, janelaMax)
		defer cancel()
	}

	pendentes, err := orquestrador.ListarRetriesVencidos(ctxRun, limite)
	if err != nil {
		pend, idade := orquestrador.RegistrarExecucaoFilaCNJ(ctx, origem, inicio, time.Now().UTC(), 0, 0, 0, 1, err.Error())
		return orquestrador.ExecucaoFilaCNJMetricas{
			Origem:             origem,
			ItensComErro:       1,
			PendentesRestantes: pend,
			IdadeMaisAntigoSeg: idade,
			UltimoErro:         err.Error(),
		}
	}
	if len(pendentes) == 0 {
		pend, idade := orquestrador.RegistrarExecucaoFilaCNJ(ctx, origem, inicio, time.Now().UTC(), 0, 0, 0, 0, "")
		return orquestrador.ExecucaoFilaCNJMetricas{
			Origem:             origem,
			PendentesRestantes: pend,
			IdadeMaisAntigoSeg: idade,
		}
	}

	numeros := make([]string, 0, len(pendentes))
	for _, item := range pendentes {
		numeros = append(numeros, item.NumeroFormatado)
	}

	encontrados, errosItem, errosTrib := svcs.DataJud.ConsultarProcessosLoteDetalhado(ctxRun, numeros)
	persist := orquestrador.NovaSQLitePersistencia()

	var concluidos, reagendados, comErro int
	var ultimoErro string
	for _, item := range pendentes {
		if ctxRun.Err() != nil {
			reagendados++
			ultimoErro = ctxRun.Err().Error()
			_, _, _ = orquestrador.ReagendarOuExpirarRetryComEspera(context.WithoutCancel(ctx), item, "execução interrompida: "+ctxRun.Err().Error(), 0)
			continue
		}

		if proc, ok := encontrados[item.NumeroDigitos]; ok && proc != nil {
			coleta := time.Now().UTC()
			svcs.Cache.Definir("datajud:"+item.NumeroDigitos, proc, orquestrador.ValidadeDataJud)
			svcs.Cache.Definir("datajud_coleta:"+item.NumeroDigitos, coleta, orquestrador.ValidadeDataJud)
			svcs.Cache.Definir("datajud_backoff:"+item.NumeroDigitos, false, 1*time.Millisecond)
			if errSnap := persist.SalvarSnapshotComColeta(ctxRun, proc, true, coleta); errSnap != nil {
				comErro++
				ultimoErro = "erro ao gravar snapshot"
				_, _, _ = orquestrador.ReagendarOuExpirarRetryComEspera(ctxRun, item, ultimoErro, 0)
				continue
			}
			persist.RemoverRetry(ctxRun, item.NumeroDigitos)
			_ = SincronizarMovimentacoesGlobalPorCNJ(ctxRun, proc)
			concluidos++
			continue
		}

		errAlvo := errosItem[item.NumeroDigitos]
		if errAlvo == nil {
			errAlvo = errosTrib[item.Tribunal]
		}
		if errAlvo != nil {
			retryAfterSeg := 0
			var apiErr *domain.ErroAPI
			if errors.As(errAlvo, &apiErr) && apiErr.TentarEm > 0 {
				retryAfterSeg = apiErr.TentarEm
			}
			motivo := errAlvo.Error()
			ultimoErro = motivo
			reag, exp, _ := orquestrador.ReagendarOuExpirarRetryComEspera(ctxRun, item, motivo, retryAfterSeg)
			if exp {
				comErro++
			} else if reag {
				reagendados++
			}
			continue
		}

		// Tribunal respondeu 200 OK mas este item específico não consta no retorno do lote
		if item.Tentativas < 2 {
			motivo := "processo ausente no lote 200 OK do DataJud"
			ultimoErro = motivo
			reag, _, _ := orquestrador.ReagendarOuExpirarRetryComEspera(ctxRun, item, motivo, 0)
			if reag {
				reagendados++
			}
		} else {
			comErro++
			ultimoErro = "processo não indexado após 2 tentativas no lote"
			persist.RemoverRetry(ctxRun, item.NumeroDigitos)
		}
	}

	fim := time.Now().UTC()
	pend, idade := orquestrador.RegistrarExecucaoFilaCNJ(ctx, origem, inicio, fim, len(pendentes), concluidos, reagendados, comErro, ultimoErro)
	return orquestrador.ExecucaoFilaCNJMetricas{
		Origem:             origem,
		UltimaExecucaoEm:   fim.Format(time.RFC3339),
		DuracaoMs:          fim.Sub(inicio).Milliseconds(),
		ItensProcessados:   len(pendentes),
		ItensConcluidos:    concluidos,
		ItensReagendados:   reagendados,
		ItensComErro:       comErro,
		PendentesRestantes: pend,
		IdadeMaisAntigoSeg: idade,
		UltimoErro:         ultimoErro,
	}
}

// SincronizarCarteirasEmLote executa atualização preventiva em lote (ideal para janela da madrugada)
// buscando até 50 processos por requisição por tribunal no DataJud e atualizando cache L2 + carteiras.
func SincronizarCarteirasEmLote(ctx context.Context, limite int) (totalDistintos int, sincronizados int, novasMovs int) {
	if limite <= 0 {
		limite = 300
	}
	svcs := services.From(ctx)
	if svcs == nil || svcs.Orquestrador == nil {
		return 0, 0, 0
	}

	type cnjRow struct {
		NumeroCNJ string `db:"numero_cnj"`
	}
	rows, err := db.Select[cnjRow](ctx, `
		SELECT p.numero_cnj
		FROM processos_juridicos p
		INNER JOIN clientes c ON c.id = p.cliente_id
		WHERE c.ativo = 1 AND p.numero_cnj != ''
		GROUP BY p.numero_cnj
		ORDER BY MIN(COALESCE(p.ultimo_sincronizado_em, '1970-01-01')) ASC
		LIMIT ?
	`, limite)
	if err != nil || len(rows) == 0 {
		return 0, 0, 0
	}

	numeros := make([]string, 0, len(rows))
	for _, r := range rows {
		numeros = append(numeros, r.NumeroCNJ)
	}
	totalDistintos = len(numeros)

	obtidos := svcs.Orquestrador.PreAquecerProcessosLote(ctx, numeros)
	for _, proc := range obtidos {
		if proc == nil {
			continue
		}
		sincronizados++
		novasMovs += SincronizarMovimentacoesGlobalPorCNJ(ctx, proc)
	}

	return totalDistintos, sincronizados, novasMovs
}
