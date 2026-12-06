package calculos

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
	"app/services"
)

type processoOptRow struct {
	ID        int64  `json:"id" db:"id"`
	NumeroCNJ string `json:"numero_cnj" db:"numero_cnj"`
	Titulo    string `json:"titulo" db:"titulo"`
	Tribunal  string `json:"tribunal" db:"tribunal"`
}

func resolveCalculadoraAccess(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}
	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}
	if !cliente.CalculadoraHabilitada {
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return cliente, nil
}

func listarProcessosDoCliente(r *web.Request, clienteID int64) []processoOptRow {
	rows, err := db.Select[processoOptRow](r, `
		SELECT id, numero_cnj, titulo, tribunal
		FROM processos_juridicos
		WHERE cliente_id = ?
		ORDER BY id DESC
		LIMIT 200
	`, clienteID)
	if err != nil {
		return []processoOptRow{}
	}
	return rows
}

func Calculadora(r *web.Request) *web.Response {
	cliente, fail := resolveCalculadoraAccess(r)
	if fail != nil {
		return fail
	}

	indices := services.From(r).CalcEngine.Repositorio().ListarIndices()
	user := models.CurrentUser(r)

	prefill := map[string]string{
		"nome":     cliente.Nome,
		"email":    cliente.Email,
		"whatsapp": "",
	}
	if user != nil {
		if user.Name != "" {
			prefill["nome"] = user.Name
		}
		if user.Email != "" {
			prefill["email"] = user.Email
		}
		if user.Whatsapp != "" {
			prefill["whatsapp"] = user.Whatsapp
		}
	}

	var prefillProcessoID *int64
	prefillCNJ := ""
	q, _ := r.Query[struct {
		ProcessoID string `json:"processo_id"`
		CNJ        string `json:"cnj"`
	}]()
	if pidStr := strings.TrimSpace(q.ProcessoID); pidStr != "" {
		if pid, pErr := strconv.ParseInt(pidStr, 10, 64); pErr == nil && pid > 0 {
			if pj, fErr := model.Query[models.ProcessoJuridico]().
				WhereEq("id", pid).
				WhereEq("cliente_id", cliente.ID).
				First(r); fErr == nil {
				prefillProcessoID = &pj.ID
				prefillCNJ = pj.NumeroCNJ
			}
		}
	}
	if prefillCNJ == "" && strings.TrimSpace(q.CNJ) != "" {
		prefillCNJ = strings.TrimSpace(q.CNJ)
	}

	return inertia.Render("Public/Calculadora", inertia.Props{
		"indices":           indices,
		"hoje":              actions.AgoraAdmin(r).Format("2006-01-02"),
		"inPortal":          true,
		"prefillLead":       prefill,
		"processosOpts":     listarProcessosDoCliente(r, cliente.ID),
		"prefillProcessoID": prefillProcessoID,
		"prefillCNJ":        prefillCNJ,
	})
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveCalculadoraAccess(r)
	if fail != nil {
		return fail
	}

	type calcRow struct {
		models.CalculoSalvo
		ProcessoTitulo    string `json:"processo_titulo" db:"processo_titulo"`
		ProcessoNumeroCNJ string `json:"processo_numero_cnj" db:"processo_numero_cnj"`
		CriadoEmFormatado string `json:"criado_em_formatado"`
	}

	rawCalculos, err := model.Query[models.CalculoSalvo]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	processosOpts := listarProcessosDoCliente(r, cliente.ID)
	procMap := make(map[int64]processoOptRow, len(processosOpts))
	for _, p := range processosOpts {
		procMap[p.ID] = p
	}

	views := make([]calcRow, 0, len(rawCalculos))
	for _, c := range rawCalculos {
		item := calcRow{
			CalculoSalvo:      c,
			CriadoEmFormatado: actions.FormatarDataHoraAdmin(r, c.CreatedAt),
		}
		if c.ProcessoJuridicoID != nil {
			if p, ok := procMap[*c.ProcessoJuridicoID]; ok {
				item.ProcessoTitulo = p.Titulo
				item.ProcessoNumeroCNJ = p.NumeroCNJ
			}
		}
		views = append(views, item)
	}

	return inertia.Render("Portal/Calculos", inertia.Props{
		"cliente":       cliente,
		"calculos":      views,
		"processosOpts": processosOpts,
	})
}

func Refresh(r *web.Request) *web.Response {
	cliente, fail := resolveCalculadoraAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("calculo")
	if err != nil {
		return web.Fail(err)
	}

	original, err := model.Query[models.CalculoSalvo]().
		WhereEq("id", id).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	atualizado, err := actions.AtualizarCalculoParaHoje(r, &original)
	if err != nil {
		r.Session().Flash("erro", "Não foi possível atualizar o cálculo: "+err.Error())
		if original.ProcessoJuridicoID != nil && strings.Contains(r.Request.Header.Get("Referer"), "/portal/processos/") {
			return web.RedirectRoute("portal.processos.show", "processo", *original.ProcessoJuridicoID)
		}
		return web.RedirectRoute("portal.calculos.index")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"calculo_atualizado",
		fmt.Sprintf("calculo:%s", atualizado.UUID),
		fmt.Sprintf("Cálculo %s atualizado para hoje (%s)", original.UUID[:8], atualizado.DataAtualizacao),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Novo laudo atualizado gerado (%s)!", atualizado.UUID[:8]))
	if original.ProcessoJuridicoID != nil && strings.Contains(r.Request.Header.Get("Referer"), "/portal/processos/") {
		return web.RedirectRoute("portal.processos.show", "processo", *original.ProcessoJuridicoID)
	}
	return web.RedirectRoute("portal.calculos.index")
}

func VincularProcesso(r *web.Request) *web.Response {
	cliente, fail := resolveCalculadoraAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("calculo")
	if err != nil {
		return web.Fail(err)
	}

	calculo, err := model.Query[models.CalculoSalvo]().
		WhereEq("id", id).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	var input struct {
		ProcessoJuridicoID *int64 `json:"processo_juridico_id"`
	}
	if err := r.BindInto(&input); err != nil {
		return web.Fail(err)
	}

	if input.ProcessoJuridicoID != nil && *input.ProcessoJuridicoID > 0 {
		proc, pErr := model.Query[models.ProcessoJuridico]().
			WhereEq("id", *input.ProcessoJuridicoID).
			WhereEq("cliente_id", cliente.ID).
			First(r)
		if pErr != nil {
			r.Session().Flash("erro", "Processo não encontrado na sua carteira.")
			return web.RedirectRoute("portal.calculos.index")
		}
		calculo.ProcessoJuridicoID = &proc.ID
		num := proc.NumeroCNJ
		if calculo.NumeroProcesso == nil || strings.TrimSpace(*calculo.NumeroProcesso) == "" {
			calculo.NumeroProcesso = &num
		}
		_ = model.Save(r, &calculo)

		agoraUTC := calculo.CreatedAt
		mov := models.ProcessoMovimentacao{
			ProcessoJuridicoID: proc.ID,
			ClienteID:          cliente.ID,
			DataMovimento:      &agoraUTC,
			DataFormatada:      actions.FormatarDataAdmin(r, agoraUTC),
			Tipo:               "calculo",
			Descricao:          fmt.Sprintf("Cálculo / Laudo #%s vinculado — Total: R$ %s (%s)", calculo.UUID[:8], calculo.TotalGeral.String(), calculo.IndexadorCodigo),
			Complemento:        fmt.Sprintf("Data-base: %s · Selo SHA-256: %s", calculo.DataAtualizacao, calculo.HashValidacao[:min(16, len(calculo.HashValidacao))]),
			Orgao:              "Calculadora Judicial",
			Fonte:              "calculadora",
			IDExterno:          "calc:" + calculo.UUID,
		}
		_, _ = db.Exec(r, `DELETE FROM processo_movimentacoes WHERE processo_juridico_id = ? AND id_externo = ?`, proc.ID, mov.IDExterno)
		_ = model.Create(r, &mov)

		r.Session().Flash("toast", fmt.Sprintf("Cálculo #%s vinculado ao processo %s.", calculo.UUID[:8], proc.NumeroCNJ))
	} else {
		calculo.ProcessoJuridicoID = nil
		_ = model.Save(r, &calculo)
		r.Session().Flash("toast", fmt.Sprintf("Vínculo com processo removido do cálculo #%s.", calculo.UUID[:8]))
	}

	return web.RedirectRoute("portal.calculos.index")
}
