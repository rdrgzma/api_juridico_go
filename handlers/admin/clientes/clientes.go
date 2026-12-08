package clientes

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/juridico/apikey"
	"app/models"
)

type filterQuery struct {
	Q      string `json:"q"`
	Perfil string `json:"perfil"`
}

type clienteRow struct {
	ID                     int64   `json:"id" db:"id"`
	Nome                   string  `json:"nome" db:"nome"`
	Email                  string  `json:"email" db:"email"`
	Empresa                string  `json:"empresa" db:"empresa"`
	Plano                  string  `json:"plano" db:"plano"`
	Perfil                 string  `json:"perfil" db:"perfil"`
	ValorMensalCentavos    int64   `json:"valor_mensal_centavos" db:"valor_mensal_centavos"`
	LimiteMensal           int64   `json:"limite_mensal" db:"limite_mensal"`
	LimitePorMinuto        int64   `json:"limite_por_minuto" db:"limite_por_minuto"`
	RelatoriosHabilitados      bool    `json:"relatorios_habilitados" db:"relatorios_habilitados"`
	LimiteRelatoriosMes        int64   `json:"limite_relatorios_mes" db:"limite_relatorios_mes"`
	RelatorioPeriodicidade     string  `json:"relatorio_periodicidade" db:"relatorio_periodicidade"`
	RelatorioHorario           string  `json:"relatorio_horario" db:"relatorio_horario"`
	EquipeWhitelabelHabilitado   bool    `json:"equipe_whitelabel_habilitado" db:"equipe_whitelabel_habilitado"`
	AgendaHabilitada             bool    `json:"agenda_habilitada" db:"agenda_habilitada"`
	AgendaMultiplosColaboradores bool    `json:"agenda_multiplos_colaboradores" db:"agenda_multiplos_colaboradores"`
	CadastrosJuridicosHabilitado bool    `json:"cadastros_juridicos_habilitado" db:"cadastros_juridicos_habilitado"`
	GedHabilitado                bool    `json:"ged_habilitado" db:"ged_habilitado"`
	FaturamentoClienteHabilitado bool    `json:"faturamento_cliente_habilitado" db:"faturamento_cliente_habilitado"`
	CalculadoraHabilitada        bool    `json:"calculadora_habilitada" db:"calculadora_habilitada"`
	MNIHabilitado                bool    `json:"mni_habilitado" db:"mni_habilitado"`
	AlertasHabilitados           bool    `json:"alertas_habilitados" db:"alertas_habilitados"`
	AcompanhamentoHabilitado     bool    `json:"acompanhamento_habilitado" db:"acompanhamento_habilitado"`
	Ativo                        bool    `json:"ativo" db:"ativo"`
	Observacoes            *string `json:"observacoes" db:"observacoes"`
	ChavesAtivas           int64   `json:"chaves_ativas" db:"chaves_ativas"`
	UsadoMes               int64   `json:"usado_mes" db:"usado_mes"`
	RelatoriosUsadosMes    int64   `json:"relatorios_usados_mes" db:"relatorios_usados_mes"`
}

type StoreCliente struct {
	Nome                   string `json:"nome"`
	Email                  string `json:"email" transform:"lowercase"`
	Empresa                string `json:"empresa"`
	Plano                  string `json:"plano"`
	Perfil                 string `json:"perfil"`
	ValorMensalCentavos    int64  `json:"valor_mensal_centavos"`
	LimiteMensal           int64  `json:"limite_mensal"`
	LimitePorMinuto        int64  `json:"limite_por_minuto"`
	RelatoriosHabilitados      bool   `json:"relatorios_habilitados"`
	LimiteRelatoriosMes        int64  `json:"limite_relatorios_mes"`
	RelatorioPeriodicidade     string `json:"relatorio_periodicidade"`
	RelatorioHorario           string `json:"relatorio_horario"`
	EquipeWhitelabelHabilitado   bool   `json:"equipe_whitelabel_habilitado"`
	AgendaHabilitada             bool   `json:"agenda_habilitada"`
	AgendaMultiplosColaboradores bool   `json:"agenda_multiplos_colaboradores"`
	CadastrosJuridicosHabilitado bool   `json:"cadastros_juridicos_habilitado"`
	GedHabilitado                bool   `json:"ged_habilitado"`
	FaturamentoClienteHabilitado bool   `json:"faturamento_cliente_habilitado"`
	CalculadoraHabilitada        bool   `json:"calculadora_habilitada"`
	MNIHabilitado                bool   `json:"mni_habilitado"`
	AlertasHabilitados           bool   `json:"alertas_habilitados"`
	AcompanhamentoHabilitado     bool   `json:"acompanhamento_habilitado"`
	Ativo                        bool   `json:"ativo"`
	Observacoes            string `json:"observacoes"`
	SenhaPortal            string `json:"senha_portal"`
}

func (f *StoreCliente) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nome, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&f.Plano, rule.Required, rule.Max(60)),
		rule.Field(&f.Perfil, rule.In("", "api", "web", "ambos")),
		rule.Field(&f.LimiteMensal, rule.Min(1)),
		rule.Field(&f.LimitePorMinuto, rule.Min(1)),
	)
}

type TransferirClientePlanoInput struct {
	PlanoSlug          string `json:"plano_slug"`
	SincronizarLimites bool   `json:"sincronizar_limites"`
	SincronizarPerfil  bool   `json:"sincronizar_perfil"`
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

func Index(r *web.Request) *web.Response {
	q, _ := r.Query[filterQuery]()
	busca := strings.TrimSpace(q.Q)
	perfilFiltro := strings.ToLower(strings.TrimSpace(q.Perfil))
	if perfilFiltro != "api" && perfilFiltro != "web" && perfilFiltro != "ambos" {
		perfilFiltro = ""
	}
	inicioMes := apikey.InicioDoMesBrasil(date.Now(r).UTC())

	var conds []string
	args := []any{inicioMes, inicioMes}
	if busca != "" {
		like := "%" + busca + "%"
		conds = append(conds, "(c.nome LIKE ? OR c.email LIKE ? OR c.empresa LIKE ?)")
		args = append(args, like, like, like)
	}
	if perfilFiltro != "" {
		conds = append(conds, "c.perfil = ?")
		args = append(args, perfilFiltro)
	}

	whereClause := ""
	if len(conds) > 0 {
		whereClause = "WHERE " + strings.Join(conds, " AND ")
	}

	rows, err := db.Select[clienteRow](r, fmt.Sprintf(`
		SELECT c.id, c.nome, c.email, c.empresa, c.plano, c.perfil, c.valor_mensal_centavos,
		       c.limite_mensal, c.limite_por_minuto,
		       c.relatorios_habilitados, c.limite_relatorios_mes, c.relatorio_periodicidade, c.relatorio_horario,
		       c.equipe_whitelabel_habilitado, c.agenda_habilitada, c.agenda_multiplos_colaboradores, c.cadastros_juridicos_habilitado, c.ged_habilitado, c.faturamento_cliente_habilitado, c.calculadora_habilitada, c.mni_habilitado, c.alertas_habilitados, c.acompanhamento_habilitado,
		       c.ativo, c.observacoes,
		       (SELECT COUNT(*) FROM chaves k WHERE k.cliente_id = c.id AND k.revogada_em IS NULL) AS chaves_ativas,
		       (SELECT COUNT(*) FROM usos u WHERE u.cliente_id = c.id AND u.cobrado = 1 AND u.momento >= ?) AS usado_mes,
		       (SELECT COUNT(*) FROM relatorios_processos rp WHERE rp.cliente_id = c.id AND rp.gerado_em >= ?) AS relatorios_usados_mes
		FROM clientes c
		%s
		ORDER BY c.id DESC
	`, whereClause), args...)
	if err != nil {
		return web.Fail(err)
	}

	planosDisponiveis, err := actions.ListarPlanos(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Clientes", inertia.Props{
		"clientes":     rows,
		"planos":       planosDisponiveis,
		"busca":        busca,
		"perfilFiltro": perfilFiltro,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCliente]()
	if err != nil {
		return web.Fail(err)
	}

	var obs *string
	if trimmed := strings.TrimSpace(form.Observacoes); trimmed != "" {
		obs = &trimmed
	}

	horarioRel := strings.TrimSpace(form.RelatorioHorario)
	if horarioRel == "" {
		horarioRel = "08:00"
	}

	cliente := models.Cliente{
		Nome:                          form.Nome,
		Email:                         form.Email,
		Empresa:                       strings.TrimSpace(form.Empresa),
		Plano:                         models.Plano(form.Plano),
		Perfil:                        normalizePerfil(form.Perfil),
		ValorMensalCentavos:           max(int64(0), form.ValorMensalCentavos),
		LimiteMensal:                  form.LimiteMensal,
		LimitePorMinuto:               form.LimitePorMinuto,
		RelatoriosHabilitados:         form.RelatoriosHabilitados,
		LimiteRelatoriosMes:           max(int64(0), form.LimiteRelatoriosMes),
		RelatorioPeriodicidade:        models.NormalizarPeriodicidade(form.RelatorioPeriodicidade),
		RelatorioHorario:              horarioRel,
		RelatorioProcessosMonitorados: "[]",
		EquipeWhitelabelHabilitado:    form.EquipeWhitelabelHabilitado,
		AgendaHabilitada:              form.AgendaHabilitada,
		AgendaMultiplosColaboradores:  form.AgendaMultiplosColaboradores,
		CadastrosJuridicosHabilitado:  form.CadastrosJuridicosHabilitado,
		GedHabilitado:                 form.GedHabilitado,
		FaturamentoClienteHabilitado:  form.FaturamentoClienteHabilitado,
		CalculadoraHabilitada:         form.CalculadoraHabilitada,
		MNIHabilitado:                 form.MNIHabilitado,
		AlertasHabilitados:            form.AlertasHabilitados,
		AcompanhamentoHabilitado:      form.AcompanhamentoHabilitado,
		AlertaEmailAtivo:              true,
		AlertaJanelaInicio:            "08:00",
		AlertaJanelaFim:               "20:00",
		Ativo:                         form.Ativo,
		Observacoes:                   obs,
	}
	if err := model.Create(r, &cliente); err != nil {
		return web.Fail(err)
	}

	// Se senha do portal foi informada, cria o usuário do portal se ainda não existir...
	if len(strings.TrimSpace(form.SenhaPortal)) >= 6 {
		_, userErr := model.Query[models.User]().WhereEq("email", cliente.Email).First(r)
		if db.IsNotFound(userErr) {
			hashed, err := hash.Make(r, strings.TrimSpace(form.SenhaPortal))
			if err == nil {
				user := models.User{
					Name:      cliente.Nome,
					Email:     cliente.Email,
					Password:  hashed,
					Role:      models.RoleCliente,
					Ativo:     cliente.Ativo,
					ClienteID: &cliente.ID,
				}
				_ = model.Create(r, &user)
			}
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"cliente_criado",
		fmt.Sprintf("cliente:%d", cliente.ID),
		fmt.Sprintf("Cliente '%s' (%s) criado no plano %s (perfil=%s)", cliente.Nome, cliente.Email, cliente.Plano, cliente.Perfil),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Cliente %s cadastrado com sucesso.", cliente.Nome))
	return web.RedirectRoute("admin.clientes.index")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("cliente")
	if err != nil {
		return web.Fail(err)
	}

	cliente, err := model.Find[models.Cliente](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCliente]()
	if err != nil {
		return web.Fail(err)
	}

	var obs *string
	if trimmed := strings.TrimSpace(form.Observacoes); trimmed != "" {
		obs = &trimmed
	}

	oldEmail := cliente.Email
	cliente.Nome = form.Nome
	cliente.Email = form.Email
	cliente.Empresa = strings.TrimSpace(form.Empresa)
	cliente.Plano = models.Plano(form.Plano)
	if strings.TrimSpace(form.Perfil) != "" {
		cliente.Perfil = normalizePerfil(form.Perfil)
	}
	cliente.ValorMensalCentavos = max(int64(0), form.ValorMensalCentavos)
	cliente.LimiteMensal = form.LimiteMensal
	cliente.LimitePorMinuto = form.LimitePorMinuto
	cliente.RelatoriosHabilitados = form.RelatoriosHabilitados
	cliente.EquipeWhitelabelHabilitado = form.EquipeWhitelabelHabilitado
	cliente.AgendaHabilitada = form.AgendaHabilitada
	cliente.AgendaMultiplosColaboradores = form.AgendaMultiplosColaboradores
	cliente.CadastrosJuridicosHabilitado = form.CadastrosJuridicosHabilitado
	cliente.GedHabilitado = form.GedHabilitado
	cliente.FaturamentoClienteHabilitado = form.FaturamentoClienteHabilitado
	cliente.CalculadoraHabilitada = form.CalculadoraHabilitada
	cliente.MNIHabilitado = form.MNIHabilitado
	cliente.AlertasHabilitados = form.AlertasHabilitados
	cliente.AcompanhamentoHabilitado = form.AcompanhamentoHabilitado
	cliente.LimiteRelatoriosMes = max(int64(0), form.LimiteRelatoriosMes)
	if strings.TrimSpace(form.RelatorioPeriodicidade) != "" {
		cliente.RelatorioPeriodicidade = models.NormalizarPeriodicidade(form.RelatorioPeriodicidade)
	}
	if h := strings.TrimSpace(form.RelatorioHorario); h != "" {
		cliente.RelatorioHorario = h
	}
	cliente.Ativo = form.Ativo
	cliente.Observacoes = obs

	if err := model.Save(r, &cliente); err != nil {
		return web.Fail(err)
	}

	_, _ = db.Exec(r, "UPDATE users SET ativo = ? WHERE cliente_id = ? AND role = ?", cliente.Ativo, cliente.ID, models.RoleCliente)

	if oldEmail != cliente.Email {
		if user, uErr := model.Query[models.User]().
			WhereEq("cliente_id", cliente.ID).
			WhereEq("email", oldEmail).
			First(r); uErr == nil {
			if _, existsErr := model.Query[models.User]().
				WhereEq("email", cliente.Email).
				WhereNe("id", user.ID).
				First(r); db.IsNotFound(existsErr) {
				user.Email = cliente.Email
				_ = model.Save(r, &user)
			}
		}
	}

	if len(strings.TrimSpace(form.SenhaPortal)) >= 6 {
		hashed, err := hash.Make(r, strings.TrimSpace(form.SenhaPortal))
		if err == nil {
			user, userErr := model.Query[models.User]().WhereEq("cliente_id", cliente.ID).First(r)
			if userErr == nil {
				user.Password = hashed
				user.Ativo = cliente.Ativo
				_ = model.Save(r, &user)
			} else if db.IsNotFound(userErr) {
				user := models.User{
					Name:      cliente.Nome,
					Email:     cliente.Email,
					Password:  hashed,
					Role:      models.RoleCliente,
					Ativo:     cliente.Ativo,
					ClienteID: &cliente.ID,
				}
				_ = model.Create(r, &user)
			}
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"cliente_atualizado",
		fmt.Sprintf("cliente:%d", cliente.ID),
		fmt.Sprintf("Cliente '%s' atualizado (plano=%s, perfil=%s, ativo=%v)", cliente.Nome, cliente.Plano, cliente.Perfil, cliente.Ativo),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Cliente %s atualizado com sucesso.", cliente.Nome))
	return web.RedirectRoute("admin.clientes.index")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("cliente")
	if err != nil {
		return web.Fail(err)
	}

	cliente, err := model.Find[models.Cliente](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if err := model.Delete(r, &cliente); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"cliente_excluido",
		fmt.Sprintf("cliente:%d", cliente.ID),
		fmt.Sprintf("Cliente '%s' (%s) removido", cliente.Nome, cliente.Email),
		r.IP(),
	)

	r.Session().Flash("toast", "Cliente removido com sucesso.")
	return web.RedirectRoute("admin.clientes.index")
}

func TransferPlan(r *web.Request) *web.Response {
	id, err := r.PathInt("cliente")
	if err != nil {
		return web.Fail(err)
	}

	cliente, err := model.Find[models.Cliente](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	input, err := r.Bind[TransferirClientePlanoInput]()
	if err != nil || strings.TrimSpace(input.PlanoSlug) == "" {
		r.Session().Flash("erro", "Selecione um plano válido para transferência.")
		return web.RedirectRoute("admin.clientes.index")
	}

	destino, err := actions.BuscarPlanoPorSlug(r, input.PlanoSlug)
	if err != nil {
		return web.Fail(err)
	}
	if destino == nil {
		r.Session().Flash("erro", "Plano de destino não encontrado.")
		return web.RedirectRoute("admin.clientes.index")
	}

	planoAnterior := string(cliente.Plano)
	if err := actions.TransferirClienteParaPlano(r, &cliente, *destino, input.SincronizarLimites, input.SincronizarPerfil); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"cliente_plano_transferido",
		fmt.Sprintf("cliente:%d", cliente.ID),
		fmt.Sprintf("Cliente '%s' transferido do plano '%s' para '%s'", cliente.Nome, planoAnterior, destino.Nome),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Cliente %s transferido para o plano %s.", cliente.Nome, destino.Nome))
	return web.RedirectRoute("admin.clientes.index")
}
