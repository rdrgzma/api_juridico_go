package crm

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api/apierr"
	"app/models"
)

type listQuery struct {
	Status string `json:"status"`
	Origem string `json:"origem"`
	Q      string `json:"q"`
	Limit  string `json:"limit"`
}

type createLeadPayload struct {
	Nome           string `json:"nome"`
	Email          string `json:"email"`
	Whatsapp       string `json:"whatsapp"`
	OAB            string `json:"oab"`
	NumeroProcesso string `json:"numero_processo"`
	StatusLead     string `json:"status_lead"`
	Origem         string `json:"origem"`
	Tags           string `json:"tags"`
	ObservacoesCRM string `json:"observacoes_crm"`
	ValorEstimado  string `json:"valor_estimado"`
	Deduplicar     bool   `json:"deduplicar_email"`
}

type updateLeadPayload struct {
	Nome           *string `json:"nome"`
	Email          *string `json:"email"`
	Whatsapp       *string `json:"whatsapp"`
	OAB            *string `json:"oab"`
	NumeroProcesso *string `json:"numero_processo"`
	StatusLead     *string `json:"status_lead"`
	Origem         *string `json:"origem"`
	Tags           *string `json:"tags"`
	ObservacoesCRM *string `json:"observacoes_crm"`
}

type convertLeadPayload struct {
	Plano  string `json:"plano"`
	Perfil string `json:"perfil"`
}

func Index(r *web.Request) *web.Response {
	q, _ := r.Query[listQuery]()
	limit := 100
	if q.Limit != "" {
		if v, err := strconv.Atoi(q.Limit); err == nil && v >= 1 && v <= 200 {
			limit = v
		}
	}

	var conds []string
	var args []any

	if st := strings.ToLower(strings.TrimSpace(q.Status)); st != "" {
		conds = append(conds, "status_lead = ?")
		args = append(args, st)
	}
	if orig := strings.ToLower(strings.TrimSpace(q.Origem)); orig != "" {
		conds = append(conds, "origem = ?")
		args = append(args, orig)
	}
	if busca := strings.TrimSpace(q.Q); busca != "" {
		like := "%" + busca + "%"
		conds = append(conds, "(lead_nome LIKE ? OR lead_email LIKE ? OR lead_whatsapp LIKE ? OR lead_oab LIKE ? OR numero_processo LIKE ? OR tags LIKE ?)")
		args = append(args, like, like, like, like, like, like)
	}

	whereClause := ""
	if len(conds) > 0 {
		whereClause = "WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, limit)

	leads, err := db.Select[models.CalculoSalvo](r, fmt.Sprintf(`
		SELECT * FROM calculos_salvos
		%s
		ORDER BY id DESC
		LIMIT ?
	`, whereClause), args...)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao listar leads do CRM.")
	}

	type countRow struct {
		Status string `db:"status_lead"`
		Total  int64  `db:"total"`
	}
	counts, _ := db.Select[countRow](r, `SELECT status_lead, COUNT(*) AS total FROM calculos_salvos GROUP BY status_lead`)
	funil := map[string]int64{
		"novo":        0,
		"contatado":   0,
		"qualificado": 0,
		"convertido":  0,
		"perdido":     0,
	}
	for _, c := range counts {
		funil[c.Status] = c.Total
	}

	return web.JSON(map[string]any{
		"ok":    true,
		"total": len(leads),
		"funil": funil,
		"leads": leads,
	})
}

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[createLeadPayload]()
	if err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida", "Corpo JSON inválido para cadastro de lead.")
	}

	if body.StatusLead != "" {
		ok, err := actions.EtapaValidaNoCRM(r, body.StatusLead)
		if err != nil {
			return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao validar etapa do CRM.")
		}
		if !ok {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "status_invalido",
				"Etapa do funil inválida. Consulte GET /v1/crm/etapas para ver as etapas configuradas.")
		}
	}

	origem := body.Origem
	if strings.TrimSpace(origem) == "" {
		origem = "automacao"
	}

	lead, criado, err := actions.CriarLeadCRM(r, actions.CriarLeadCRMInput{
		Nome:           body.Nome,
		Email:          body.Email,
		Whatsapp:       body.Whatsapp,
		OAB:            body.OAB,
		NumeroProcesso: body.NumeroProcesso,
		StatusLead:     body.StatusLead,
		Origem:         origem,
		Tags:           body.Tags,
		ObservacoesCRM: body.ObservacoesCRM,
		ValorEstimado:  body.ValorEstimado,
		Deduplicar:     body.Deduplicar,
	}, r.IP())
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "lead_invalido", err.Error())
	}

	actions.RegistrarEvento(
		r,
		nil,
		"lead_crm_api",
		fmt.Sprintf("lead:%d", lead.ID),
		fmt.Sprintf("Lead cadastrado via API de automação (origem=%s, criado=%v)", lead.Origem, criado),
		r.IP(),
	)

	status := http.StatusCreated
	if !criado {
		status = http.StatusOK
	}

	return web.JSON(map[string]any{
		"ok":     true,
		"criado": criado,
		"lead":   lead,
	}).WithStatus(status)
}

func Show(r *web.Request) *web.Response {
	lead, err := findLeadByIDOrUUID(r, r.PathValue("id"))
	if err != nil {
		if db.IsNotFound(err) {
			return apierr.JSON(r, http.StatusNotFound, "lead_nao_encontrado", "Lead não encontrado no CRM.")
		}
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao buscar lead.")
	}

	return web.JSON(map[string]any{
		"ok":   true,
		"lead": lead,
	})
}

func Update(r *web.Request) *web.Response {
	lead, err := findLeadByIDOrUUID(r, r.PathValue("id"))
	if err != nil {
		if db.IsNotFound(err) {
			return apierr.JSON(r, http.StatusNotFound, "lead_nao_encontrado", "Lead não encontrado no CRM.")
		}
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao buscar lead.")
	}

	body, err := r.Bind[updateLeadPayload]()
	if err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida", "Corpo JSON inválido.")
	}

	if body.StatusLead != nil {
		ok, err := actions.EtapaValidaNoCRM(r, *body.StatusLead)
		if err != nil {
			return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao validar etapa do CRM.")
		}
		if !ok {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "status_invalido",
				"Etapa do funil inválida. Consulte GET /v1/crm/etapas para ver as etapas configuradas.")
		}
		lead.StatusLead = models.StatusLead(strings.ToLower(strings.TrimSpace(*body.StatusLead)))
	}
	if body.Nome != nil {
		lead.LeadNome = optPtr(*body.Nome)
	}
	if body.Email != nil {
		lead.LeadEmail = optPtr(strings.ToLower(*body.Email))
	}
	if body.Whatsapp != nil {
		lead.LeadWhatsapp = optPtr(*body.Whatsapp)
	}
	if body.OAB != nil {
		lead.LeadOAB = optPtr(*body.OAB)
	}
	if body.NumeroProcesso != nil {
		lead.NumeroProcesso = optPtr(*body.NumeroProcesso)
	}
	if body.Origem != nil && strings.TrimSpace(*body.Origem) != "" {
		lead.Origem = strings.ToLower(strings.TrimSpace(*body.Origem))
	}
	if body.Tags != nil {
		lead.Tags = optPtr(*body.Tags)
	}
	if body.ObservacoesCRM != nil {
		lead.ObservacoesCRM = optPtr(*body.ObservacoesCRM)
	}

	if err := model.Save(r, &lead); err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao atualizar lead.")
	}

	actions.RegistrarEvento(
		r,
		nil,
		"lead_atualizado_api",
		fmt.Sprintf("lead:%d", lead.ID),
		fmt.Sprintf("Lead #%d atualizado via API CRM (status=%s)", lead.ID, lead.StatusLead),
		r.IP(),
	)

	return web.JSON(map[string]any{
		"ok":   true,
		"lead": lead,
	})
}

func Convert(r *web.Request) *web.Response {
	lead, err := findLeadByIDOrUUID(r, r.PathValue("id"))
	if err != nil {
		if db.IsNotFound(err) {
			return apierr.JSON(r, http.StatusNotFound, "lead_nao_encontrado", "Lead não encontrado no CRM.")
		}
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao buscar lead.")
	}

	var body convertLeadPayload
	_ = r.BindInto(&body)

	res, err := actions.ConverterLeadEmCliente(r, &lead, body.Plano, body.Perfil)
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "erro_conversao", err.Error())
	}

	actions.RegistrarEvento(
		r,
		nil,
		"lead_convertido_api",
		fmt.Sprintf("cliente:%d", res.Cliente.ID),
		fmt.Sprintf("Lead #%d convertido via API CRM no plano %s (perfil=%s)", lead.ID, res.Cliente.Plano, res.Cliente.Perfil),
		r.IP(),
	)

	return web.JSON(map[string]any{
		"ok":               true,
		"lead":             lead,
		"cliente":          res.Cliente,
		"cliente_criado":   res.ClienteCriado,
		"senha_provisoria": res.SenhaProvisoria,
		"chave_api":        res.ChaveAPI,
	})
}

func Destroy(r *web.Request) *web.Response {
	lead, err := findLeadByIDOrUUID(r, r.PathValue("id"))
	if err != nil {
		if db.IsNotFound(err) {
			return apierr.JSON(r, http.StatusNotFound, "lead_nao_encontrado", "Lead não encontrado no CRM.")
		}
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao buscar lead.")
	}

	if err := model.Delete(r, &lead); err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao excluir lead.")
	}

	return web.JSON(map[string]any{
		"ok":       true,
		"removido": lead.ID,
	})
}

func Planos(r *web.Request) *web.Response {
	planos, err := actions.ListarPlanos(r)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao listar planos.")
	}

	return web.JSON(map[string]any{
		"ok":     true,
		"planos": planos,
	})
}

func Etapas(r *web.Request) *web.Response {
	etapas, err := actions.ListarCRMEtapas(r)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao listar etapas do Kanban.")
	}

	return web.JSON(map[string]any{
		"ok":     true,
		"etapas": etapas,
	})
}

func findLeadByIDOrUUID(r *web.Request, raw string) (models.CalculoSalvo, error) {
	raw = strings.TrimSpace(raw)
	if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return model.Find[models.CalculoSalvo](r, id)
	}
	return model.Query[models.CalculoSalvo]().WhereEq("uuid", raw).First(r)
}

func optPtr(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}
