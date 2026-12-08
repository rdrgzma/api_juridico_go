package planos

import (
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

type planoRow struct {
	ID                           int64   `json:"id" db:"id"`
	Slug                         string  `json:"slug" db:"slug"`
	Nome                         string  `json:"nome" db:"nome"`
	Descricao                    *string `json:"descricao" db:"descricao"`
	PerfilPadrao                 string  `json:"perfil_padrao" db:"perfil_padrao"`
	ValorMensalCentavos          int64   `json:"valor_mensal_centavos" db:"valor_mensal_centavos"`
	LimiteMensal                 int64   `json:"limite_mensal" db:"limite_mensal"`
	LimitePorMinuto              int64   `json:"limite_por_minuto" db:"limite_por_minuto"`
	IncluiRelatorios             bool    `json:"inclui_relatorios" db:"inclui_relatorios"`
	LimiteRelatoriosMes          int64   `json:"limite_relatorios_mes" db:"limite_relatorios_mes"`
	PeriodicidadeRelatorioPadrao string  `json:"periodicidade_relatorio_padrao" db:"periodicidade_relatorio_padrao"`
	IncluiEquipeWhitelabel       bool    `json:"inclui_equipe_whitelabel" db:"inclui_equipe_whitelabel"`
	IncluiAgenda                 bool    `json:"inclui_agenda" db:"inclui_agenda"`
	AgendaMultiplosColaboradores bool    `json:"agenda_multiplos_colaboradores" db:"agenda_multiplos_colaboradores"`
	IncluiCadastrosJuridicos     bool    `json:"inclui_cadastros_juridicos" db:"inclui_cadastros_juridicos"`
	IncluiGED                    bool    `json:"inclui_ged" db:"inclui_ged"`
	IncluiFaturamentoCliente     bool    `json:"inclui_faturamento_cliente" db:"inclui_faturamento_cliente"`
	IncluiCalculadora            bool    `json:"inclui_calculadora" db:"inclui_calculadora"`
	IncluiMNI                    bool    `json:"inclui_mni" db:"inclui_mni"`
	IncluiAlertas                bool    `json:"inclui_alertas" db:"inclui_alertas"`
	IncluiAcompanhamento         bool    `json:"inclui_acompanhamento" db:"inclui_acompanhamento"`
	Ativo                        bool    `json:"ativo" db:"ativo"`
	Ordem                        int64   `json:"ordem" db:"ordem"`
	TotalClientes                int64   `json:"total_clientes" db:"total_clientes"`
	ClientesAtivos               int64   `json:"clientes_ativos" db:"clientes_ativos"`
	MRRCentavos                  int64   `json:"mrr_centavos" db:"mrr_centavos"`
}

type StorePlano struct {
	Nome                         string `json:"nome"`
	Slug                         string `json:"slug"`
	Descricao                    string `json:"descricao"`
	PerfilPadrao                 string `json:"perfil_padrao"`
	ValorMensalCentavos          int64  `json:"valor_mensal_centavos"`
	LimiteMensal                 int64  `json:"limite_mensal"`
	LimitePorMinuto              int64  `json:"limite_por_minuto"`
	IncluiRelatorios             bool   `json:"inclui_relatorios"`
	LimiteRelatoriosMes          int64  `json:"limite_relatorios_mes"`
	PeriodicidadeRelatorioPadrao string `json:"periodicidade_relatorio_padrao"`
	IncluiEquipeWhitelabel       bool   `json:"inclui_equipe_whitelabel"`
	IncluiAgenda                 bool   `json:"inclui_agenda"`
	AgendaMultiplosColaboradores bool   `json:"agenda_multiplos_colaboradores"`
	IncluiCadastrosJuridicos     bool   `json:"inclui_cadastros_juridicos"`
	IncluiGED                    bool   `json:"inclui_ged"`
	IncluiFaturamentoCliente     bool   `json:"inclui_faturamento_cliente"`
	IncluiCalculadora            bool   `json:"inclui_calculadora"`
	IncluiMNI                    bool   `json:"inclui_mni"`
	IncluiAlertas                bool   `json:"inclui_alertas"`
	IncluiAcompanhamento         bool   `json:"inclui_acompanhamento"`
	Ordem                        int64  `json:"ordem"`
	Ativo                        bool   `json:"ativo"`
	AplicarAosClientes           bool   `json:"aplicar_aos_clientes"`
	AplicarPerfilAosClientes     bool   `json:"aplicar_perfil_aos_clientes"`
}

func (f *StorePlano) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nome, rule.Required, rule.Max(120)),
		rule.Field(&f.PerfilPadrao, rule.In("", "api", "web", "ambos")),
		rule.Field(&f.LimiteMensal, rule.Min(1)),
		rule.Field(&f.LimitePorMinuto, rule.Min(1)),
	)
}

type TransferirPlanoInput struct {
	DestinoPlanoID     int64 `json:"destino_plano_id"`
	SincronizarLimites bool  `json:"sincronizar_limites"`
	SincronizarPerfil  bool  `json:"sincronizar_perfil"`
}

func Index(r *web.Request) *web.Response {
	if err := actions.EnsureDefaultPlanos(r); err != nil {
		return web.Fail(err)
	}

	rows, err := db.Select[planoRow](r, `
		SELECT p.id, p.slug, p.nome, p.descricao, p.perfil_padrao,
		       p.valor_mensal_centavos, p.limite_mensal, p.limite_por_minuto,
		       p.inclui_relatorios, p.limite_relatorios_mes, p.periodicidade_relatorio_padrao,
		       p.inclui_equipe_whitelabel, p.inclui_agenda, p.agenda_multiplos_colaboradores, p.inclui_cadastros_juridicos, p.inclui_ged, p.inclui_faturamento_cliente, p.inclui_calculadora, p.inclui_mni, p.inclui_alertas, p.inclui_acompanhamento,
		       p.ativo, p.ordem,
		       (SELECT COUNT(*) FROM clientes c WHERE c.plano = p.slug) AS total_clientes,
		       (SELECT COUNT(*) FROM clientes c WHERE c.plano = p.slug AND c.ativo = 1) AS clientes_ativos,
		       (SELECT COALESCE(SUM(c.valor_mensal_centavos), 0) FROM clientes c WHERE c.plano = p.slug AND c.ativo = 1) AS mrr_centavos
		FROM planos p
		ORDER BY p.ordem ASC, p.id ASC
	`)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Planos", inertia.Props{
		"planos": rows,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePlano]()
	if err != nil {
		return web.Fail(err)
	}

	slugRaw := form.Slug
	if strings.TrimSpace(slugRaw) == "" {
		slugRaw = form.Nome
	}
	slug := actions.SlugifyPlano(slugRaw)
	if slug == "" {
		r.Session().Flash("erro", "Informe um nome ou identificador válido para o plano.")
		return web.RedirectRoute("admin.planos.index")
	}

	_, existsErr := model.Query[models.PlanoConfig]().WhereEq("slug", slug).First(r)
	if existsErr == nil {
		r.Session().Flash("erro", fmt.Sprintf("Já existe um plano com o identificador '%s'.", slug))
		return web.RedirectRoute("admin.planos.index")
	} else if !db.IsNotFound(existsErr) {
		return web.Fail(existsErr)
	}

	var desc *string
	if trimmed := strings.TrimSpace(form.Descricao); trimmed != "" {
		desc = &trimmed
	}

	limiteRel := max(int64(0), form.LimiteRelatoriosMes)
	if !form.IncluiRelatorios {
		limiteRel = 0
	}

	plano := models.PlanoConfig{
		Slug:                         slug,
		Nome:                         strings.TrimSpace(form.Nome),
		Descricao:                    desc,
		PerfilPadrao:                 normalizePerfil(form.PerfilPadrao),
		ValorMensalCentavos:          max(int64(0), form.ValorMensalCentavos),
		LimiteMensal:                 form.LimiteMensal,
		LimitePorMinuto:              form.LimitePorMinuto,
		IncluiRelatorios:             form.IncluiRelatorios,
		LimiteRelatoriosMes:          limiteRel,
		PeriodicidadeRelatorioPadrao: models.NormalizarPeriodicidade(form.PeriodicidadeRelatorioPadrao),
		IncluiEquipeWhitelabel:       form.IncluiEquipeWhitelabel,
		IncluiAgenda:                 form.IncluiAgenda,
		AgendaMultiplosColaboradores: form.AgendaMultiplosColaboradores,
		IncluiCadastrosJuridicos:     form.IncluiCadastrosJuridicos,
		IncluiGED:                    form.IncluiGED,
		IncluiFaturamentoCliente:     form.IncluiFaturamentoCliente,
		IncluiCalculadora:            form.IncluiCalculadora,
		IncluiMNI:                    form.IncluiMNI,
		IncluiAlertas:                form.IncluiAlertas,
		IncluiAcompanhamento:         form.IncluiAcompanhamento,
		Ativo:                        form.Ativo,
		Ordem:                        form.Ordem,
	}
	if err := model.Create(r, &plano); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"plano_criado",
		fmt.Sprintf("plano:%s", plano.Slug),
		fmt.Sprintf("Plano '%s' (%s) criado com %d consultas/mês", plano.Nome, plano.Slug, plano.LimiteMensal),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Plano '%s' criado com sucesso.", plano.Nome))
	return web.RedirectRoute("admin.planos.index")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("plano")
	if err != nil {
		return web.Fail(err)
	}

	plano, err := model.Find[models.PlanoConfig](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	form, err := r.Validate[StorePlano]()
	if err != nil {
		return web.Fail(err)
	}

	var desc *string
	if trimmed := strings.TrimSpace(form.Descricao); trimmed != "" {
		desc = &trimmed
	}

	plano.Nome = strings.TrimSpace(form.Nome)
	plano.Descricao = desc
	if strings.TrimSpace(form.PerfilPadrao) != "" {
		plano.PerfilPadrao = normalizePerfil(form.PerfilPadrao)
	}
	plano.ValorMensalCentavos = max(int64(0), form.ValorMensalCentavos)
	plano.LimiteMensal = form.LimiteMensal
	plano.LimitePorMinuto = form.LimitePorMinuto
	plano.IncluiRelatorios = form.IncluiRelatorios
	plano.IncluiEquipeWhitelabel = form.IncluiEquipeWhitelabel
	plano.IncluiAgenda = form.IncluiAgenda
	plano.AgendaMultiplosColaboradores = form.AgendaMultiplosColaboradores
	plano.IncluiCadastrosJuridicos = form.IncluiCadastrosJuridicos
	plano.IncluiGED = form.IncluiGED
	plano.IncluiFaturamentoCliente = form.IncluiFaturamentoCliente
	plano.IncluiCalculadora = form.IncluiCalculadora
	plano.IncluiMNI = form.IncluiMNI
	plano.IncluiAlertas = form.IncluiAlertas
	plano.IncluiAcompanhamento = form.IncluiAcompanhamento
	if form.IncluiRelatorios {
		plano.LimiteRelatoriosMes = max(int64(0), form.LimiteRelatoriosMes)
	} else {
		plano.LimiteRelatoriosMes = 0
	}
	if strings.TrimSpace(form.PeriodicidadeRelatorioPadrao) != "" {
		plano.PeriodicidadeRelatorioPadrao = models.NormalizarPeriodicidade(form.PeriodicidadeRelatorioPadrao)
	}
	plano.Ativo = form.Ativo
	plano.Ordem = form.Ordem

	if err := model.Save(r, &plano); err != nil {
		return web.Fail(err)
	}

	var sincronizados int64
	if form.AplicarAosClientes {
		now := date.Now(r).UTC()
		if form.AplicarPerfilAosClientes {
			res, err := db.Exec(r, `
				UPDATE clientes
				SET valor_mensal_centavos = ?, limite_mensal = ?, limite_por_minuto = ?,
				    relatorios_habilitados = ?, limite_relatorios_mes = ?, relatorio_periodicidade = ?,
				    equipe_whitelabel_habilitado = ?, agenda_habilitada = ?, agenda_multiplos_colaboradores = ?,
				    cadastros_juridicos_habilitado = ?, ged_habilitado = ?, faturamento_cliente_habilitado = ?, calculadora_habilitada = ?, mni_habilitado = ?, alertas_habilitados = ?, acompanhamento_habilitado = ?,
				    perfil = ?, updated_at = ?
				WHERE plano = ?
			`, plano.ValorMensalCentavos, plano.LimiteMensal, plano.LimitePorMinuto,
				plano.IncluiRelatorios, plano.LimiteRelatoriosMes, plano.PeriodicidadeRelatorioPadrao,
				plano.IncluiEquipeWhitelabel, plano.IncluiAgenda, plano.AgendaMultiplosColaboradores,
				plano.IncluiCadastrosJuridicos, plano.IncluiGED, plano.IncluiFaturamentoCliente, plano.IncluiCalculadora, plano.IncluiMNI, plano.IncluiAlertas, plano.IncluiAcompanhamento,
				plano.PerfilPadrao, now, plano.Slug)
			if err != nil {
				return web.Fail(err)
			}
			sincronizados, _ = res.RowsAffected()
		} else {
			res, err := db.Exec(r, `
				UPDATE clientes
				SET valor_mensal_centavos = ?, limite_mensal = ?, limite_por_minuto = ?,
				    relatorios_habilitados = ?, limite_relatorios_mes = ?, relatorio_periodicidade = ?,
				    equipe_whitelabel_habilitado = ?, agenda_habilitada = ?, agenda_multiplos_colaboradores = ?,
				    cadastros_juridicos_habilitado = ?, ged_habilitado = ?, faturamento_cliente_habilitado = ?, calculadora_habilitada = ?, mni_habilitado = ?, alertas_habilitados = ?, acompanhamento_habilitado = ?,
				    updated_at = ?
				WHERE plano = ?
			`, plano.ValorMensalCentavos, plano.LimiteMensal, plano.LimitePorMinuto,
				plano.IncluiRelatorios, plano.LimiteRelatoriosMes, plano.PeriodicidadeRelatorioPadrao,
				plano.IncluiEquipeWhitelabel, plano.IncluiAgenda, plano.AgendaMultiplosColaboradores,
				plano.IncluiCadastrosJuridicos, plano.IncluiGED, plano.IncluiFaturamentoCliente, plano.IncluiCalculadora, plano.IncluiMNI, plano.IncluiAlertas, plano.IncluiAcompanhamento,
				now, plano.Slug)
			if err != nil {
				return web.Fail(err)
			}
			sincronizados, _ = res.RowsAffected()
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"plano_atualizado",
		fmt.Sprintf("plano:%s", plano.Slug),
		fmt.Sprintf("Plano '%s' atualizado (sincronizados=%d clientes)", plano.Nome, sincronizados),
		r.IP(),
	)

	msg := fmt.Sprintf("Plano '%s' atualizado com sucesso.", plano.Nome)
	if form.AplicarAosClientes {
		msg = fmt.Sprintf("Plano '%s' atualizado e aplicado a %d cliente(s).", plano.Nome, sincronizados)
	}
	r.Session().Flash("toast", msg)
	return web.RedirectRoute("admin.planos.index")
}

func Transfer(r *web.Request) *web.Response {
	id, err := r.PathInt("plano")
	if err != nil {
		return web.Fail(err)
	}

	origem, err := model.Find[models.PlanoConfig](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	input, err := r.Bind[TransferirPlanoInput]()
	if err != nil || input.DestinoPlanoID <= 0 {
		r.Session().Flash("erro", "Selecione um plano de destino válido para transferir os clientes.")
		return web.RedirectRoute("admin.planos.index")
	}

	destino, err := model.Find[models.PlanoConfig](r, input.DestinoPlanoID)
	if err != nil {
		if db.IsNotFound(err) {
			r.Session().Flash("erro", "Plano de destino não encontrado.")
			return web.RedirectRoute("admin.planos.index")
		}
		return web.Fail(err)
	}

	movidos, err := actions.TransferirClientesDePlano(r, origem.Slug, destino, input.SincronizarLimites, input.SincronizarPerfil)
	if err != nil {
		r.Session().Flash("erro", err.Error())
		return web.RedirectRoute("admin.planos.index")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"plano_transferido",
		fmt.Sprintf("plano:%s->%s", origem.Slug, destino.Slug),
		fmt.Sprintf("%d cliente(s) transferidos de '%s' para '%s'", movidos, origem.Nome, destino.Nome),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("%d cliente(s) transferido(s) de '%s' para '%s'.", movidos, origem.Nome, destino.Nome))
	return web.RedirectRoute("admin.planos.index")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("plano")
	if err != nil {
		return web.Fail(err)
	}

	plano, err := model.Find[models.PlanoConfig](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	vinculados, err := model.Query[models.Cliente]().WhereEq("plano", plano.Slug).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if vinculados > 0 {
		r.Session().Flash("erro", fmt.Sprintf(
			"Não é possível excluir o plano '%s' porque existem %d cliente(s) vinculado(s). Transfira-os para outro plano primeiro.",
			plano.Nome, vinculados,
		))
		return web.RedirectRoute("admin.planos.index")
	}

	if err := model.Delete(r, &plano); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"plano_excluido",
		fmt.Sprintf("plano:%s", plano.Slug),
		fmt.Sprintf("Plano '%s' (%s) removido", plano.Nome, plano.Slug),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Plano '%s' removido com sucesso.", plano.Nome))
	return web.RedirectRoute("admin.planos.index")
}

func normalizePerfil(raw string) models.PerfilCliente {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "web":
		return models.PerfilWeb
	case "ambos":
		return models.PerfilAmbos
	default:
		return models.PerfilAPI
	}
}
