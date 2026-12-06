package leads

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type filterQuery struct {
	Status string `json:"status"`
	Origem string `json:"origem"`
	Q      string `json:"q"`
}

type StoreLead struct {
	Nome           string `json:"nome"`
	Email          string `json:"email" transform:"lowercase"`
	Whatsapp       string `json:"whatsapp"`
	OAB            string `json:"oab"`
	NumeroProcesso string `json:"numero_processo"`
	StatusLead     string `json:"status_lead"`
	Origem         string `json:"origem"`
	Tags           string `json:"tags"`
	ValorEstimado  string `json:"valor_estimado"`
	ObservacoesCRM string `json:"observacoes_crm"`
}

func (f *StoreLead) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nome, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Max(150)),
		rule.Field(&f.StatusLead, rule.Max(50)),
		rule.Field(&f.ObservacoesCRM, rule.Max(2000)),
	)
}

type UpdateLead struct {
	Nome           *string `json:"nome"`
	Email          *string `json:"email"`
	Whatsapp       *string `json:"whatsapp"`
	OAB            *string `json:"oab"`
	NumeroProcesso *string `json:"numero_processo"`
	Origem         *string `json:"origem"`
	Tags           *string `json:"tags"`
	StatusLead     string  `json:"status_lead"`
	ObservacoesCRM string  `json:"observacoes_crm"`
}

func (f *UpdateLead) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StatusLead, rule.Required, rule.Max(50)),
		rule.Field(&f.ObservacoesCRM, rule.Max(2000)),
	)
}

type ConvertLeadInput struct {
	Plano  string `json:"plano"`
	Perfil string `json:"perfil"`
}

type StoreCRMTokenInput struct {
	Nome string `json:"nome"`
}

func Index(r *web.Request) *web.Response {
	q, _ := r.Query[filterQuery]()
	status := strings.ToLower(strings.TrimSpace(q.Status))
	origem := strings.ToLower(strings.TrimSpace(q.Origem))
	busca := strings.TrimSpace(q.Q)

	calculos, err := queryLeads(r, status, origem, busca, 200)
	if err != nil {
		return web.Fail(err)
	}

	etapas, err := actions.ListarCRMEtapas(r)
	if err != nil {
		return web.Fail(err)
	}

	type countRow struct {
		Status string `db:"status_lead"`
		Total  int64  `db:"total"`
	}
	counts, err := db.Select[countRow](r, `SELECT status_lead, COUNT(*) AS total FROM calculos_salvos GROUP BY status_lead`)
	if err != nil {
		return web.Fail(err)
	}

	contadores := map[string]int64{
		"todos": 0,
	}
	for _, et := range etapas {
		contadores[et.Slug] = 0
	}
	for _, c := range counts {
		contadores[c.Status] = c.Total
		contadores["todos"] += c.Total
	}

	planos, err := actions.ListarPlanos(r)
	if err != nil {
		return web.Fail(err)
	}

	tokens, err := model.Query[models.CRMToken]().
		OrderByDesc("id").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Leads", inertia.Props{
		"calculos":     calculos,
		"etapas":       etapas,
		"statusFiltro": status,
		"origemFiltro": origem,
		"busca":        busca,
		"contadores":   contadores,
		"planos":       planos,
		"crmTokens":    tokens,
		"baseUrl":      r.Root(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreLead]()
	if err != nil {
		return web.Fail(err)
	}

	lead, _, err := actions.CriarLeadCRM(r, actions.CriarLeadCRMInput{
		Nome:           form.Nome,
		Email:          form.Email,
		Whatsapp:       form.Whatsapp,
		OAB:            form.OAB,
		NumeroProcesso: form.NumeroProcesso,
		StatusLead:     form.StatusLead,
		Origem:         form.Origem,
		Tags:           form.Tags,
		ValorEstimado:  form.ValorEstimado,
		ObservacoesCRM: form.ObservacoesCRM,
	}, r.IP())
	if err != nil {
		r.Session().Flash("erro", err.Error())
		return web.RedirectRoute("admin.leads.index")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"lead_criado",
		fmt.Sprintf("lead:%d", lead.ID),
		fmt.Sprintf("Lead '%s' cadastrado manualmente no CRM (origem=%s)", form.Nome, lead.Origem),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Lead %s cadastrado no CRM com sucesso.", form.Nome))
	return web.RedirectRoute("admin.leads.index")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("calculo")
	if err != nil {
		return web.Fail(err)
	}

	calculo, err := model.Find[models.CalculoSalvo](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateLead]()
	if err != nil {
		return web.Fail(err)
	}

	statusSlug := strings.ToLower(strings.TrimSpace(form.StatusLead))
	okEtapa, err := actions.EtapaValidaNoCRM(r, statusSlug)
	if err != nil {
		return web.Fail(err)
	}
	if !okEtapa {
		r.Session().Flash("erro", fmt.Sprintf("Etapa '%s' não existe no fluxo Kanban configurado.", statusSlug))
		return web.RedirectRoute("admin.leads.index")
	}

	calculo.StatusLead = models.StatusLead(statusSlug)
	if trimmed := strings.TrimSpace(form.ObservacoesCRM); trimmed != "" {
		calculo.ObservacoesCRM = &trimmed
	} else {
		calculo.ObservacoesCRM = nil
	}
	if form.Nome != nil {
		calculo.LeadNome = optPtr(*form.Nome)
	}
	if form.Email != nil {
		calculo.LeadEmail = optPtr(strings.ToLower(*form.Email))
	}
	if form.Whatsapp != nil {
		calculo.LeadWhatsapp = optPtr(*form.Whatsapp)
	}
	if form.OAB != nil {
		calculo.LeadOAB = optPtr(*form.OAB)
	}
	if form.NumeroProcesso != nil {
		calculo.NumeroProcesso = optPtr(*form.NumeroProcesso)
	}
	if form.Origem != nil && strings.TrimSpace(*form.Origem) != "" {
		calculo.Origem = strings.ToLower(strings.TrimSpace(*form.Origem))
	}
	if form.Tags != nil {
		calculo.Tags = optPtr(*form.Tags)
	}

	if err := model.Save(r, &calculo); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"lead_atualizado",
		fmt.Sprintf("calculo:%s", calculo.UUID),
		fmt.Sprintf("Lead atualizado para status '%s'", calculo.StatusLead),
		r.IP(),
	)

	r.Session().Flash("toast", "Lead atualizado no CRM.")
	return web.RedirectRoute("admin.leads.index")
}

func Convert(r *web.Request) *web.Response {
	id, err := r.PathInt("calculo")
	if err != nil {
		return web.Fail(err)
	}

	calculo, err := model.Find[models.CalculoSalvo](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	var input ConvertLeadInput
	_ = r.BindInto(&input)

	res, err := actions.ConverterLeadEmCliente(r, &calculo, input.Plano, input.Perfil)
	if err != nil {
		r.Session().Flash("erro", err.Error())
		return web.RedirectRoute("admin.leads.index")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"lead_convertido",
		fmt.Sprintf("cliente:%d", res.Cliente.ID),
		fmt.Sprintf("Lead %s convertido em cliente (plano=%s, perfil=%s)", res.Cliente.Email, res.Cliente.Plano, res.Cliente.Perfil),
		r.IP(),
	)

	msg := fmt.Sprintf("Lead %s convertido no plano %s (perfil %s)!", res.Cliente.Nome, res.Cliente.Plano, res.Cliente.Perfil)
	if res.SenhaProvisoria != "" {
		msg = fmt.Sprintf("Lead %s convertido! Senha provisória do portal: %s", res.Cliente.Nome, res.SenhaProvisoria)
	}
	if res.ChaveAPI != "" {
		r.Session().Flash("novaChave", res.ChaveAPI)
	}
	r.Session().Flash("toast", msg)

	return web.RedirectRoute("admin.leads.index")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("calculo")
	if err != nil {
		return web.Fail(err)
	}

	calculo, err := model.Find[models.CalculoSalvo](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if err := model.Delete(r, &calculo); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"lead_excluido",
		fmt.Sprintf("lead:%d", id),
		"Lead removido do CRM pelo administrador",
		r.IP(),
	)

	r.Session().Flash("toast", "Lead excluído do CRM.")
	return web.RedirectRoute("admin.leads.index")
}

func ExportCSV(r *web.Request) *web.Response {
	q, _ := r.Query[filterQuery]()
	leads, err := queryLeads(r, strings.ToLower(strings.TrimSpace(q.Status)), strings.ToLower(strings.TrimSpace(q.Origem)), strings.TrimSpace(q.Q), 1000)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	// BOM UTF-8 para abrir com acentuação correta no Excel
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write([]string{"ID", "Nome", "Email", "WhatsApp", "OAB", "Processo CNJ", "Status", "Origem", "Tags", "Valor", "Observacoes CRM", "Criado Em"})

	for _, l := range leads {
		_ = w.Write([]string{
			fmt.Sprintf("%d", l.ID),
			ptrVal(l.LeadNome),
			ptrVal(l.LeadEmail),
			ptrVal(l.LeadWhatsapp),
			ptrVal(l.LeadOAB),
			ptrVal(l.NumeroProcesso),
			string(l.StatusLead),
			l.Origem,
			ptrVal(l.Tags),
			l.TotalGeral.String(),
			ptrVal(l.ObservacoesCRM),
			l.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	w.Flush()

	return web.Attachment("crm-leads-robo-juridico.csv", bytes.NewReader(buf.Bytes())).
		WithHeader("Content-Type", "text/csv; charset=utf-8")
}

func StoreToken(r *web.Request) *web.Response {
	var input StoreCRMTokenInput
	_ = r.BindInto(&input)

	plain, record, err := actions.GerarTokenCRM(r, input.Nome)
	if err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"crm_token_criado",
		fmt.Sprintf("crm_token:%d", record.ID),
		fmt.Sprintf("Token de automação CRM '%s' (%s...) emitido", record.Nome, record.Prefixo),
		r.IP(),
	)

	r.Session().Flash("novoTokenCRM", plain)
	r.Session().Flash("toast", fmt.Sprintf("Token de automação '%s' gerado! Copie agora — ele não será exibido novamente.", record.Nome))
	return web.RedirectRoute("admin.leads.index")
}

func DestroyToken(r *web.Request) *web.Response {
	id, err := r.PathInt("token")
	if err != nil {
		return web.Fail(err)
	}

	record, err := model.Find[models.CRMToken](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if record.RevogadoEm == nil {
		now := date.Now(r).UTC()
		record.RevogadoEm = &now
		if err := model.Save(r, &record); err != nil {
			return web.Fail(err)
		}

		actions.RegistrarEvento(
			r,
			models.CurrentUser(r),
			"crm_token_revogado",
			fmt.Sprintf("crm_token:%d", record.ID),
			fmt.Sprintf("Token de automação CRM '%s' revogado", record.Nome),
			r.IP(),
		)
	}

	r.Session().Flash("toast", "Token de automação revogado com sucesso.")
	return web.RedirectRoute("admin.leads.index")
}

func queryLeads(r *web.Request, status, origem, busca string, limit int) ([]models.CalculoSalvo, error) {
	var conds []string
	var args []any

	if status != "" {
		conds = append(conds, "status_lead = ?")
		args = append(args, status)
	}
	if origem != "" {
		conds = append(conds, "origem = ?")
		args = append(args, origem)
	}
	if busca != "" {
		like := "%" + busca + "%"
		conds = append(conds, "(lead_nome LIKE ? OR lead_email LIKE ? OR lead_whatsapp LIKE ? OR lead_oab LIKE ? OR numero_processo LIKE ? OR tags LIKE ?)")
		args = append(args, like, like, like, like, like, like)
	}

	whereClause := ""
	if len(conds) > 0 {
		whereClause = "WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, limit)

	return db.Select[models.CalculoSalvo](r, fmt.Sprintf(`
		SELECT * FROM calculos_salvos
		%s
		ORDER BY id DESC
		LIMIT ?
	`, whereClause), args...)
}

func optPtr(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func ptrVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
