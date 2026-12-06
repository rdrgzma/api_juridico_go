package seeders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	if err := seedPlanos(ctx); err != nil {
		return err
	}

	if err := seedCRMEtapas(ctx); err != nil {
		return err
	}

	if err := seedAdmin(ctx); err != nil {
		return err
	}

	if err := seedClienteDemo(ctx); err != nil {
		return err
	}

	return seedClienteWebDemo(ctx)
}

func seedCRMEtapas(ctx context.Context) error {
	defaults := []models.CRMEtapa{
		{Slug: "novo", Nome: "Novo", Cor: "sky", Ordem: 1, PadraoInicial: true, EhConvertido: false},
		{Slug: "contatado", Nome: "Contatado", Cor: "amber", Ordem: 2, PadraoInicial: false, EhConvertido: false},
		{Slug: "qualificado", Nome: "Qualificado", Cor: "indigo", Ordem: 3, PadraoInicial: false, EhConvertido: false},
		{Slug: "convertido", Nome: "Convertido", Cor: "emerald", Ordem: 4, PadraoInicial: false, EhConvertido: true},
		{Slug: "perdido", Nome: "Perdido", Cor: "rose", Ordem: 5, PadraoInicial: false, EhConvertido: false},
	}

	for i := range defaults {
		_, err := model.Query[models.CRMEtapa]().WhereEq("slug", defaults[i].Slug).First(ctx)
		if db.IsNotFound(err) {
			if err := model.Create(ctx, &defaults[i]); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func seedPlanos(ctx context.Context) error {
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
			Ativo:                        true,
			Ordem:                        3,
		},
	}

	for i := range defaults {
		existing, err := model.Query[models.PlanoConfig]().WhereEq("slug", defaults[i].Slug).First(ctx)
		if db.IsNotFound(err) {
			if err := model.Create(ctx, &defaults[i]); err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if defaults[i].IncluiRelatorios && !existing.IncluiRelatorios && existing.LimiteRelatoriosMes == 0 {
			existing.IncluiRelatorios = defaults[i].IncluiRelatorios
			existing.LimiteRelatoriosMes = defaults[i].LimiteRelatoriosMes
			existing.PeriodicidadeRelatorioPadrao = defaults[i].PeriodicidadeRelatorioPadrao
			if err := model.Save(ctx, &existing); err != nil {
				return err
			}
		}
	}

	return nil
}

func seedAdmin(ctx context.Context) error {
	_, err := model.Query[models.User]().WhereEq("email", "admin@empresa.com.br").First(ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}

	password, err := hash.Make(ctx, "admin123")
	if err != nil {
		return err
	}

	admin := models.User{
		Name:     "Administrador",
		Email:    "admin@empresa.com.br",
		Password: password,
		Role:     models.RoleAdmin,
		Ativo:    true,
	}

	return model.Create(ctx, &admin)
}

func seedClienteDemo(ctx context.Context) error {
	cliente, err := model.Query[models.Cliente]().WhereEq("email", "cliente@empresa.com.br").First(ctx)
	if db.IsNotFound(err) {
		cliente = models.Cliente{
			Nome:                   "Cliente Demonstração",
			Email:                  "cliente@empresa.com.br",
			Empresa:                "Escritório Exemplo Advocacia",
			Plano:                  models.PlanoPro,
			Perfil:                 models.PerfilAmbos,
			ValorMensalCentavos:    49900,
			LimiteMensal:           5000,
			LimitePorMinuto:        120,
			RelatoriosHabilitados:  true,
			LimiteRelatoriosMes:    30,
			RelatorioPeriodicidade: models.PeriodicidadeDiario,
			RelatorioHorario:       "08:00",
			Ativo:                  true,
		}
		if err := model.Create(ctx, &cliente); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if !cliente.RelatoriosHabilitados && cliente.LimiteRelatoriosMes == 0 && cliente.Plano == models.PlanoPro {
		cliente.RelatoriosHabilitados = true
		cliente.LimiteRelatoriosMes = 30
		cliente.RelatorioPeriodicidade = models.PeriodicidadeDiario
		_ = model.Save(ctx, &cliente)
	}

	_, err = model.Query[models.User]().WhereEq("email", "cliente@empresa.com.br").First(ctx)
	if db.IsNotFound(err) {
		password, err := hash.Make(ctx, "cliente123")
		if err != nil {
			return err
		}
		user := models.User{
			Name:      cliente.Nome,
			Email:     cliente.Email,
			Password:  password,
			Role:      models.RoleCliente,
			Ativo:     true,
			ClienteID: &cliente.ID,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	totalChaves, err := model.Query[models.Chave]().WhereEq("cliente_id", cliente.ID).Count(ctx)
	if err != nil {
		return err
	}
	if totalChaves == 0 {
		const demoKey = "rj_live_demo_desenvolvimento_local_00000001"
		sum := sha256.Sum256([]byte(demoKey))
		chave := models.Chave{
			ClienteID: cliente.ID,
			Nome:      "Chave Demonstração Local",
			Prefixo:   demoKey[:16],
			Hash:      hex.EncodeToString(sum[:]),
		}
		if err := model.Create(ctx, &chave); err != nil {
			return err
		}
	}

	return nil
}

func seedClienteWebDemo(ctx context.Context) error {
	cliente, err := model.Query[models.Cliente]().WhereEq("email", "web@empresa.com.br").First(ctx)
	if db.IsNotFound(err) {
		cliente = models.Cliente{
			Nome:                   "Cliente Web Demonstração",
			Email:                  "web@empresa.com.br",
			Empresa:                "Advocacia Digital Web",
			Plano:                  models.PlanoPro,
			Perfil:                 models.PerfilWeb,
			ValorMensalCentavos:    49900,
			LimiteMensal:           5000,
			LimitePorMinuto:        120,
			RelatoriosHabilitados:  true,
			LimiteRelatoriosMes:    30,
			RelatorioPeriodicidade: models.PeriodicidadeDiario,
			RelatorioHorario:       "08:00",
			Ativo:                  true,
		}
		if err := model.Create(ctx, &cliente); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else if !cliente.RelatoriosHabilitados && cliente.LimiteRelatoriosMes == 0 && cliente.Plano == models.PlanoPro {
		cliente.RelatoriosHabilitados = true
		cliente.LimiteRelatoriosMes = 30
		cliente.RelatorioPeriodicidade = models.PeriodicidadeDiario
		_ = model.Save(ctx, &cliente)
	}

	_, err = model.Query[models.User]().WhereEq("email", "web@empresa.com.br").First(ctx)
	if db.IsNotFound(err) {
		password, err := hash.Make(ctx, "web123")
		if err != nil {
			return err
		}
		user := models.User{
			Name:      cliente.Nome,
			Email:     cliente.Email,
			Password:  password,
			Role:      models.RoleCliente,
			Ativo:     true,
			ClienteID: &cliente.ID,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	return nil
}
