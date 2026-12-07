package actions

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/juridico/cnj"
	"app/juridico/domain"
	"app/models"
)

type syncedParte struct {
	Nome         string `json:"nome"`
	Polo         string `json:"polo"`
	TipoSugerido string `json:"tipo_sugerido"`
}

// SincronizarMovimentacoesDeConsulta aproveita o resultado de qualquer consulta (Portal Web,
// API v1, Relatórios ou Sincronização) para atualizar automaticamente o histórico de movimentações
// do processo correspondente na carteira do cliente, sem executar novas chamadas externas.
func SincronizarMovimentacoesDeConsulta(ctx context.Context, clienteID int64, apiProc *domain.Processo) (novas int, encontrado bool, procID int64) {
	if ctx == nil || clienteID <= 0 || apiProc == nil {
		return 0, false, 0
	}

	alvoCNJ := strings.TrimSpace(apiProc.Numero)
	if parsed := cnj.Parse(alvoCNJ); parsed.Valido {
		alvoCNJ = parsed.Formatado
	}
	if alvoCNJ == "" {
		return 0, false, 0
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("cliente_id", clienteID).
		WhereEq("numero_cnj", alvoCNJ).
		First(ctx)
	if err != nil {
		return 0, false, 0
	}

	novas = SincronizarMovimentacoesEmProcExistente(ctx, &proc, apiProc)
	return novas, true, proc.ID
}

// SincronizarMovimentacoesEmProcExistente persiste apenas as movimentações inéditas e completa
// metadados ausentes de um ProcessoJuridico já carregado a partir de um *domain.Processo.
func SincronizarMovimentacoesEmProcExistente(ctx context.Context, proc *models.ProcessoJuridico, apiProc *domain.Processo) int {
	if ctx == nil || proc == nil || apiProc == nil {
		return 0
	}

	metaChanged := false
	if proc.Titulo == "" && apiProc.Titulo != "" {
		proc.Titulo = apiProc.Titulo
		metaChanged = true
	}
	if proc.Tribunal == "" && apiProc.Tribunal != "" {
		proc.Tribunal = apiProc.Tribunal
		metaChanged = true
	}
	if proc.ValorCausaCentavos == 0 && apiProc.ValorCausa != nil && *apiProc.ValorCausa > 0 {
		proc.ValorCausaCentavos = int64(*apiProc.ValorCausa * 100)
		metaChanged = true
	}
	if strings.TrimSpace(proc.PartesJSON) == "" || proc.PartesJSON == "[]" {
		var partes []syncedParte
		for _, p := range apiProc.Polos.Ativo {
			nome := strings.TrimSpace(p.Nome)
			if nome != "" {
				partes = append(partes, syncedParte{Nome: nome, Polo: "ATIVO", TipoSugerido: inferirTipoPorNome(nome)})
			}
		}
		for _, p := range apiProc.Polos.Passivo {
			nome := strings.TrimSpace(p.Nome)
			if nome != "" {
				partes = append(partes, syncedParte{Nome: nome, Polo: "PASSIVO", TipoSugerido: inferirTipoPorNome(nome)})
			}
		}
		for _, p := range apiProc.Polos.Terceiros {
			nome := strings.TrimSpace(p.Nome)
			if nome != "" {
				partes = append(partes, syncedParte{Nome: nome, Polo: "TERCEIRO", TipoSugerido: inferirTipoPorNome(nome)})
			}
		}
		if len(partes) > 0 {
			if raw, err := json.Marshal(partes); err == nil {
				proc.PartesJSON = string(raw)
				metaChanged = true
			}
		}
	}

	type movKeyRow struct {
		IDExterno     string `db:"id_externo"`
		DataFormatada string `db:"data_formatada"`
		Descricao     string `db:"descricao"`
	}
	existentes, _ := db.Select[movKeyRow](ctx, `
		SELECT id_externo, data_formatada, descricao
		FROM processo_movimentacoes
		WHERE processo_juridico_id = ?
	`, proc.ID)

	jaExiste := make(map[string]bool, len(existentes)*2)
	for _, ex := range existentes {
		if ex.IDExterno != "" {
			jaExiste["id:"+ex.IDExterno] = true
		}
		jaExiste["k:"+ex.DataFormatada+"|"+strings.ToLower(strings.TrimSpace(ex.Descricao))] = true
	}

	primeiraCarga := proc.UltimoSincronizadoEm == nil
	novas := 0
	var movsCriadas []models.ProcessoMovimentacao
	for _, m := range apiProc.Movimentacoes {
		k1 := ""
		if m.IDExterno != "" {
			k1 = "id:" + m.IDExterno
			if jaExiste[k1] {
				continue
			}
		}
		k2 := "k:" + m.DataFormatada + "|" + strings.ToLower(strings.TrimSpace(m.Descricao))
		if jaExiste[k2] {
			continue
		}

		var dtPtr *time.Time
		if !m.Data.IsZero() {
			tCopy := m.Data
			dtPtr = &tCopy
		}
		desc := strings.TrimSpace(m.Descricao)
		if len(desc) > 250 {
			desc = desc[:250]
		}
		mov := models.ProcessoMovimentacao{
			ProcessoJuridicoID: proc.ID,
			ClienteID:          proc.ClienteID,
			DataMovimento:      dtPtr,
			DataFormatada:      m.DataFormatada,
			Tipo:               m.Tipo,
			Descricao:          desc,
			Complemento:        m.Complemento,
			Orgao:              m.Orgao,
			Fonte:              m.Fonte,
			IDExterno:          m.IDExterno,
		}
		if err := model.Create(ctx, &mov); err == nil {
			novas++
			movsCriadas = append(movsCriadas, mov)
			if k1 != "" {
				jaExiste[k1] = true
			}
			jaExiste[k2] = true
		}
	}

	now := time.Now().UTC()
	if metaChanged || novas > 0 || proc.UltimoSincronizadoEm == nil || now.Sub(*proc.UltimoSincronizadoEm) >= 2*time.Minute {
		proc.UltimoSincronizadoEm = &now
		_ = model.Save(ctx, proc)
	}

	if len(movsCriadas) > 0 {
		_ = EnfileirarAlertasDeMovimentacoes(ctx, proc, movsCriadas, primeiraCarga)
	}

	return novas
}

func inferirTipoPorNome(nome string) string {
	upper := strings.ToUpper(nome)
	for _, suf := range []string{"LTDA", "S/A", "S.A.", "EIRELI", "BANCO", "INSS", "ESTADO", "MUNICIPIO", "UNIAO", "COMERCIO", "SERVICOS"} {
		if strings.Contains(upper, suf) {
			return "PJ"
		}
	}
	return "PF"
}
