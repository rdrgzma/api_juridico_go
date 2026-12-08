package actions

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9_-]+`)

func SlugifyPlano(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "ã", "a", "â", "a",
		"é", "e", "ê", "e",
		"í", "i",
		"ó", "o", "õ", "o", "ô", "o",
		"ú", "u", "ü", "u",
		"ç", "c",
		" ", "_",
	)
	s = replacer.Replace(s)
	s = nonSlugChars.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_-")
	if len(s) > 60 {
		s = s[:60]
	}
	return s
}

func EnsureDefaultPlanos(ctx context.Context) error {
	count, err := model.Query[models.PlanoConfig]().Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	descBasico := "Ideal para escritórios iniciando consultas automatizadas e cálculos judiciais."
	descPro := "Plano completo para equipes jurídicas com maior volume mensal e acesso Web + API."
	descEnterprise := "Alta escala com maior throughput por minuto, webhooks dedicados e suporte prioritário."

	defaults := []models.PlanoConfig{
		{
			Slug:                         "basico",
			Nome:                         "Básico",
			Descricao:                    &descBasico,
			PerfilPadrao:                 models.PerfilAPI,
			ValorMensalCentavos:          19900,
			LimiteMensal:                 1000,
			LimitePorMinuto:              60,
			IncluiRelatorios:             false,
			LimiteRelatoriosMes:          0,
			PeriodicidadeRelatorioPadrao: models.PeriodicidadeSobDemanda,
			Ativo:                        true,
			Ordem:                        1,
		},
		{
			Slug:                         "pro",
			Nome:                         "Pro",
			Descricao:                    &descPro,
			PerfilPadrao:                 models.PerfilAmbos,
			ValorMensalCentavos:          49900,
			LimiteMensal:                 5000,
			LimitePorMinuto:              120,
			IncluiRelatorios:             true,
			LimiteRelatoriosMes:          30,
			PeriodicidadeRelatorioPadrao: models.PeriodicidadeDiario,
			IncluiEquipeWhitelabel:       true,
			IncluiAgenda:                 true,
			AgendaMultiplosColaboradores: false,
			IncluiCadastrosJuridicos:     true,
			IncluiGED:                    true,
			IncluiFaturamentoCliente:     true,
			IncluiCalculadora:            true,
			IncluiMNI:                    true,
			IncluiAlertas:                true,
			IncluiAcompanhamento:         true,
			Ativo:                        true,
			Ordem:                        2,
		},
		{
			Slug:                         "enterprise",
			Nome:                         "Enterprise",
			Descricao:                    &descEnterprise,
			PerfilPadrao:                 models.PerfilAmbos,
			ValorMensalCentavos:          149900,
			LimiteMensal:                 25000,
			LimitePorMinuto:              300,
			IncluiRelatorios:             true,
			LimiteRelatoriosMes:          300,
			PeriodicidadeRelatorioPadrao: models.PeriodicidadeDiario,
			IncluiEquipeWhitelabel:       true,
			IncluiAgenda:                 true,
			AgendaMultiplosColaboradores: true,
			IncluiCadastrosJuridicos:     true,
			IncluiGED:                    true,
			IncluiFaturamentoCliente:     true,
			IncluiCalculadora:            true,
			IncluiMNI:                    true,
			IncluiAlertas:                true,
			IncluiAcompanhamento:         true,
			Ativo:                        true,
			Ordem:                        3,
		},
	}

	for i := range defaults {
		if err := model.Create(ctx, &defaults[i]); err != nil {
			return err
		}
	}

	return nil
}

func ListarPlanos(ctx context.Context) ([]models.PlanoConfig, error) {
	if err := EnsureDefaultPlanos(ctx); err != nil {
		return nil, err
	}
	return model.Query[models.PlanoConfig]().OrderBy("ordem").OrderBy("id").Get(ctx)
}

func BuscarPlanoPorSlug(ctx context.Context, slug string) (*models.PlanoConfig, error) {
	if err := EnsureDefaultPlanos(ctx); err != nil {
		return nil, err
	}
	p, err := model.Query[models.PlanoConfig]().WhereEq("slug", strings.ToLower(strings.TrimSpace(slug))).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// TransferirClientesDePlano move todos os clientes de origemSlug para destino,
// atualizando opcionalmente preço/limites e perfil de acesso.
func TransferirClientesDePlano(
	ctx context.Context,
	origemSlug string,
	destino models.PlanoConfig,
	sincronizarLimites bool,
	sincronizarPerfil bool,
) (int64, error) {
	if origemSlug == destino.Slug {
		return 0, fmt.Errorf("o plano de destino deve ser diferente do plano de origem")
	}

	now := date.Now(ctx).UTC()

	return db.TransactionValue(ctx, func(txCtx context.Context) (int64, error) {
		var (
			res sql.Result
			err error
		)

		switch {
		case sincronizarLimites && sincronizarPerfil:
			res, err = db.Exec(txCtx, `
				UPDATE clientes
				SET plano = ?, valor_mensal_centavos = ?, limite_mensal = ?, limite_por_minuto = ?,
				    relatorios_habilitados = ?, limite_relatorios_mes = ?, relatorio_periodicidade = ?,
				    equipe_whitelabel_habilitado = ?, agenda_habilitada = ?, agenda_multiplos_colaboradores = ?,
				    cadastros_juridicos_habilitado = ?, ged_habilitado = ?, faturamento_cliente_habilitado = ?, calculadora_habilitada = ?, mni_habilitado = ?, alertas_habilitados = ?, acompanhamento_habilitado = ?,
				    perfil = ?, updated_at = ?
				WHERE plano = ?
			`, destino.Slug, destino.ValorMensalCentavos, destino.LimiteMensal, destino.LimitePorMinuto,
				destino.IncluiRelatorios, destino.LimiteRelatoriosMes, destino.PeriodicidadeRelatorioPadrao,
				destino.IncluiEquipeWhitelabel, destino.IncluiAgenda, destino.AgendaMultiplosColaboradores,
				destino.IncluiCadastrosJuridicos, destino.IncluiGED, destino.IncluiFaturamentoCliente, destino.IncluiCalculadora, destino.IncluiMNI, destino.IncluiAlertas, destino.IncluiAcompanhamento,
				destino.PerfilPadrao, now, origemSlug)
		case sincronizarLimites:
			res, err = db.Exec(txCtx, `
				UPDATE clientes
				SET plano = ?, valor_mensal_centavos = ?, limite_mensal = ?, limite_por_minuto = ?,
				    relatorios_habilitados = ?, limite_relatorios_mes = ?, relatorio_periodicidade = ?,
				    equipe_whitelabel_habilitado = ?, agenda_habilitada = ?, agenda_multiplos_colaboradores = ?,
				    cadastros_juridicos_habilitado = ?, ged_habilitado = ?, faturamento_cliente_habilitado = ?, calculadora_habilitada = ?, mni_habilitado = ?, alertas_habilitados = ?, acompanhamento_habilitado = ?,
				    updated_at = ?
				WHERE plano = ?
			`, destino.Slug, destino.ValorMensalCentavos, destino.LimiteMensal, destino.LimitePorMinuto,
				destino.IncluiRelatorios, destino.LimiteRelatoriosMes, destino.PeriodicidadeRelatorioPadrao,
				destino.IncluiEquipeWhitelabel, destino.IncluiAgenda, destino.AgendaMultiplosColaboradores,
				destino.IncluiCadastrosJuridicos, destino.IncluiGED, destino.IncluiFaturamentoCliente, destino.IncluiCalculadora, destino.IncluiMNI, destino.IncluiAlertas, destino.IncluiAcompanhamento,
				now, origemSlug)
		case sincronizarPerfil:
			res, err = db.Exec(txCtx, `
				UPDATE clientes
				SET plano = ?, perfil = ?, updated_at = ?
				WHERE plano = ?
			`, destino.Slug, destino.PerfilPadrao, now, origemSlug)
		default:
			res, err = db.Exec(txCtx, `
				UPDATE clientes
				SET plano = ?, updated_at = ?
				WHERE plano = ?
			`, destino.Slug, now, origemSlug)
		}
		if err != nil {
			return 0, err
		}

		affected, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		return affected, nil
	})
}

func TransferirClienteParaPlano(
	ctx context.Context,
	cliente *models.Cliente,
	destino models.PlanoConfig,
	sincronizarLimites bool,
	sincronizarPerfil bool,
) error {
	cliente.Plano = models.Plano(destino.Slug)
	if sincronizarLimites {
		cliente.ValorMensalCentavos = destino.ValorMensalCentavos
		cliente.LimiteMensal = destino.LimiteMensal
		cliente.LimitePorMinuto = destino.LimitePorMinuto
		cliente.RelatoriosHabilitados = destino.IncluiRelatorios
		cliente.LimiteRelatoriosMes = destino.LimiteRelatoriosMes
		cliente.EquipeWhitelabelHabilitado = destino.IncluiEquipeWhitelabel
		cliente.AgendaHabilitada = destino.IncluiAgenda
		cliente.AgendaMultiplosColaboradores = destino.AgendaMultiplosColaboradores
		cliente.CadastrosJuridicosHabilitado = destino.IncluiCadastrosJuridicos
		cliente.GedHabilitado = destino.IncluiGED
		cliente.FaturamentoClienteHabilitado = destino.IncluiFaturamentoCliente
		cliente.CalculadoraHabilitada = destino.IncluiCalculadora
		cliente.MNIHabilitado = destino.IncluiMNI
		cliente.AlertasHabilitados = destino.IncluiAlertas
		cliente.AcompanhamentoHabilitado = destino.IncluiAcompanhamento
		if destino.PeriodicidadeRelatorioPadrao != "" {
			cliente.RelatorioPeriodicidade = destino.PeriodicidadeRelatorioPadrao
		}
	}
	if sincronizarPerfil {
		cliente.Perfil = destino.PerfilPadrao
	}
	return model.Save(ctx, cliente)
}
