package actions

import (
	"context"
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
	if limite <= 0 {
		limite = 100
	}
	svcs := services.From(ctx)
	if svcs == nil || svcs.DataJud == nil || svcs.Cache == nil {
		return 0, 0, 0
	}

	pendentes, err := orquestrador.ListarRetriesVencidos(ctx, limite)
	if err != nil || len(pendentes) == 0 {
		return 0, 0, 0
	}
	verificados = len(pendentes)

	numeros := make([]string, 0, len(pendentes))
	for _, item := range pendentes {
		numeros = append(numeros, item.NumeroFormatado)
	}

	encontrados, errosTrib := svcs.DataJud.ConsultarProcessosLote(ctx, numeros)
	persist := orquestrador.NovaSQLitePersistencia()

	for _, item := range pendentes {
		if proc, ok := encontrados[item.NumeroDigitos]; ok && proc != nil {
			svcs.Cache.Definir("datajud:"+item.NumeroDigitos, proc, orquestrador.ValidadeDataJud)
			svcs.Cache.Definir("datajud_coleta:"+item.NumeroDigitos, time.Now().UTC(), orquestrador.ValidadeDataJud)
			svcs.Cache.Definir("datajud_backoff:"+item.NumeroDigitos, false, 1*time.Millisecond)
			persist.SalvarSnapshot(ctx, proc, true)
			persist.RemoverRetry(ctx, item.NumeroDigitos)
			_ = SincronizarMovimentacoesGlobalPorCNJ(ctx, proc)
			sincronizados++
			continue
		}

		if errTrib, falhou := errosTrib[item.Tribunal]; falhou && errTrib != nil {
			orquestrador.ReagendarOuExpirarRetry(ctx, item, errTrib.Error())
			reagendados++
			continue
		}

		// Tribunal respondeu 200 OK mas o processo não consta no DataJud (ex: recém-distribuído ou segredo)
		if item.Tentativas < 2 {
			orquestrador.ReagendarOuExpirarRetry(ctx, item, "processo ainda não indexado no DataJud")
			reagendados++
		} else {
			persist.RemoverRetry(ctx, item.NumeroDigitos)
		}
	}

	return verificados, sincronizados, reagendados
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
