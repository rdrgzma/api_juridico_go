package bootstrap

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	appmw "app/middleware"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/buildinfo"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/v1",
			Bare:      routes.Bare,
			Channels:  routes.Channels,
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Replace(middleware.HandleCORS{
				Paths:          []string{"v1/*", "api/*", "saude", "openapi.json"},
				ExposedHeaders: []string{"X-Request-ID", "X-API-Version", "X-Cota-Limite", "X-Cota-Usada", "X-Cota-Restante", "Retry-After"},
				MaxAge:         24 * time.Hour,
			})

			proxySync := &appmw.ProxySync{}
			m.API.Append(proxySync)
			m.API.Append(appmw.APIEnvelope{})

			m.Web.Append(proxySync)
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	var portalCliente map[string]any
	if user != nil {
		if user.ClienteID != nil {
			if cli, err := model.Find[models.Cliente](r, *user.ClienteID); err == nil {
				portalCliente = map[string]any{
					"id":                         cli.ID,
					"nome":                       cli.Nome,
					"plano":                      cli.Plano,
					"perfil":                     cli.PerfilNormalizado(),
					"permite_api":                cli.PermiteAPI() || user.IsAdmin(),
					"permite_web":                cli.PermiteWeb() || user.IsAdmin(),
					"permite_relatorios":         cli.RelatoriosHabilitados || user.IsAdmin(),
					"permite_equipe_whitelabel":  cli.EquipeWhitelabelHabilitado || user.IsAdmin(),
					"permite_agenda":              cli.AgendaHabilitada || user.IsAdmin(),
					"agenda_multi_colaboradores":  cli.AgendaMultiplosColaboradores || user.IsAdmin(),
					"permite_cadastros_juridicos": cli.CadastrosJuridicosHabilitado || user.IsAdmin(),
					"permite_ged":                 cli.GedHabilitado || user.IsAdmin(),
					"permite_faturamento_cliente": cli.FaturamentoClienteHabilitado || user.IsAdmin(),
					"permite_calculadora":         cli.CalculadoraHabilitada || user.IsAdmin(),
					"permite_mni":                 cli.MNIHabilitado || user.IsAdmin(),
					"permite_alertas":             cli.AlertasHabilitados || user.IsAdmin(),
					"permite_acompanhamento":      cli.AcompanhamentoHabilitado || user.IsAdmin(),
				}
			}
		} else if user.IsAdmin() {
			portalCliente = map[string]any{
				"id":                        0,
				"nome":                      user.Name,
				"plano":                     "admin",
				"perfil":                    models.PerfilAmbos,
				"permite_api":               true,
				"permite_web":               true,
				"permite_relatorios":        true,
				"permite_equipe_whitelabel":  true,
				"permite_agenda":              true,
				"agenda_multi_colaboradores":  true,
				"permite_cadastros_juridicos": true,
				"permite_ged":                 true,
				"permite_faturamento_cliente": true,
				"permite_calculadora":         true,
				"permite_mni":                 true,
				"permite_alertas":             true,
				"permite_acompanhamento":      true,
			}
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"flash": map[string]any{
			"toast":        r.Session().Get("toast"),
			"erro":         r.Session().Get("erro"),
			"novaChave":    r.Session().Get("novaChave"),
			"novoTokenCRM": r.Session().Get("novoTokenCRM"),
		},
		"auth": map[string]any{
			"user": user,
		},
		"portalCliente": portalCliente,
		"appBuild":      buildinfo.Current(),
	}, nil
}
