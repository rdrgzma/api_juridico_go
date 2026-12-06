package leads

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreEtapaInput struct {
	Nome          string `json:"nome"`
	Slug          string `json:"slug"`
	Cor           string `json:"cor"`
	Ordem         int64  `json:"ordem"`
	PadraoInicial bool   `json:"padrao_inicial"`
	EhConvertido  bool   `json:"eh_convertido"`
}

func (f *StoreEtapaInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nome, rule.Required, rule.Max(80)),
		rule.Field(&f.Cor, rule.In("", "slate", "sky", "amber", "indigo", "emerald", "rose", "purple")),
	)
}

type DestroyEtapaQuery struct {
	DestinoSlug string `json:"destino_slug"`
}

func StoreEtapa(r *web.Request) *web.Response {
	if err := actions.EnsureDefaultCRMEtapas(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreEtapaInput]()
	if err != nil {
		return web.Fail(err)
	}

	slugBase := form.Slug
	if strings.TrimSpace(slugBase) == "" {
		slugBase = form.Nome
	}
	slug := actions.SlugifyPlano(slugBase)
	if slug == "" {
		r.Session().Flash("erro", "Informe um nome válido para a etapa do Kanban.")
		return web.RedirectRoute("admin.leads.index")
	}

	_, existsErr := model.Query[models.CRMEtapa]().WhereEq("slug", slug).First(r)
	if existsErr == nil {
		r.Session().Flash("erro", fmt.Sprintf("Já existe uma etapa com o identificador '%s'.", slug))
		return web.RedirectRoute("admin.leads.index")
	} else if !db.IsNotFound(existsErr) {
		return web.Fail(existsErr)
	}

	cor := strings.TrimSpace(form.Cor)
	if cor == "" {
		cor = "indigo"
	}

	ordem := form.Ordem
	if ordem <= 0 {
		maxOrdem, _ := db.SelectOne[int64](r, "SELECT COALESCE(MAX(ordem), 0) FROM crm_etapas")
		ordem = maxOrdem + 1
	}

	if form.PadraoInicial {
		_, _ = db.Exec(r, "UPDATE crm_etapas SET padrao_inicial = 0")
	}

	etapa := models.CRMEtapa{
		Slug:          slug,
		Nome:          strings.TrimSpace(form.Nome),
		Cor:           cor,
		Ordem:         ordem,
		PadraoInicial: form.PadraoInicial,
		EhConvertido:  form.EhConvertido,
	}
	if err := model.Create(r, &etapa); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"crm_etapa_criada",
		fmt.Sprintf("crm_etapa:%s", etapa.Slug),
		fmt.Sprintf("Etapa Kanban '%s' (%s) criada", etapa.Nome, etapa.Slug),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Etapa '%s' adicionada ao fluxo Kanban.", etapa.Nome))
	return web.RedirectRoute("admin.leads.index")
}

func UpdateEtapa(r *web.Request) *web.Response {
	id, err := r.PathInt("etapa")
	if err != nil {
		return web.Fail(err)
	}

	etapa, err := model.Find[models.CRMEtapa](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	form, err := r.Validate[StoreEtapaInput]()
	if err != nil {
		return web.Fail(err)
	}

	if form.PadraoInicial {
		_, _ = db.Exec(r, "UPDATE crm_etapas SET padrao_inicial = 0 WHERE id != ?", etapa.ID)
	}

	etapa.Nome = strings.TrimSpace(form.Nome)
	if cor := strings.TrimSpace(form.Cor); cor != "" {
		etapa.Cor = cor
	}
	if form.Ordem > 0 {
		etapa.Ordem = form.Ordem
	}
	etapa.PadraoInicial = form.PadraoInicial
	etapa.EhConvertido = form.EhConvertido

	if err := model.Save(r, &etapa); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"crm_etapa_atualizada",
		fmt.Sprintf("crm_etapa:%s", etapa.Slug),
		fmt.Sprintf("Etapa Kanban '%s' atualizada (ordem=%d, cor=%s)", etapa.Nome, etapa.Ordem, etapa.Cor),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Etapa '%s' atualizada.", etapa.Nome))
	return web.RedirectRoute("admin.leads.index")
}

func DestroyEtapa(r *web.Request) *web.Response {
	id, err := r.PathInt("etapa")
	if err != nil {
		return web.Fail(err)
	}

	etapa, err := model.Find[models.CRMEtapa](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	totalEtapas, err := model.Query[models.CRMEtapa]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if totalEtapas <= 1 {
		r.Session().Flash("erro", "O CRM precisa ter pelo menos uma etapa ativa no fluxo.")
		return web.RedirectRoute("admin.leads.index")
	}

	q, _ := r.Query[DestroyEtapaQuery]()
	destino := strings.ToLower(strings.TrimSpace(q.DestinoSlug))

	leadsNaEtapa, err := model.Query[models.CalculoSalvo]().WhereEq("status_lead", etapa.Slug).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	if leadsNaEtapa > 0 {
		if destino == "" || destino == etapa.Slug {
			// Tenta escolher automaticamente outra etapa se nenhuma foi informada
			outra, findErr := db.SelectOne[models.CRMEtapa](r, "SELECT * FROM crm_etapas WHERE id != ? ORDER BY ordem ASC, id ASC LIMIT 1", etapa.ID)
			if findErr != nil {
				r.Session().Flash("erro", "Selecione uma etapa de destino para os leads antes de excluir.")
				return web.RedirectRoute("admin.leads.index")
			}
			destino = outra.Slug
		}
		ok, _ := actions.EtapaValidaNoCRM(r, destino)
		if !ok || destino == etapa.Slug {
			r.Session().Flash("erro", "Etapa de destino inválida para mover os leads.")
			return web.RedirectRoute("admin.leads.index")
		}

		now := date.Now(r).UTC()
		if _, err := db.Exec(r, "UPDATE calculos_salvos SET status_lead = ?, updated_at = ? WHERE status_lead = ?", destino, now, etapa.Slug); err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Delete(r, &etapa); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"crm_etapa_removida",
		fmt.Sprintf("crm_etapa:%s", etapa.Slug),
		fmt.Sprintf("Etapa Kanban '%s' removida (%d leads movidos para '%s')", etapa.Nome, leadsNaEtapa, destino),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Etapa '%s' removida do fluxo Kanban.", etapa.Nome))
	return web.RedirectRoute("admin.leads.index")
}
