package webarea

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/juridico/apikey"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	svc := services.From(r)
	usadoMes, err := svc.APIKeys.ObterConsumoMes(r, cliente.ID)
	if err != nil {
		return web.Fail(err)
	}

	webhooksAtivos, err := model.Query[models.Webhook]().
		WhereEq("cliente_id", cliente.ID).
		WhereEq("ativo", true).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalCalculos, err := model.Query[models.CalculoSalvo]().
		WhereEq("cliente_id", cliente.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	ultimosUsos, err := model.Query[models.Uso]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var ultimaColeta string
	if svc.Coletor != nil {
		_, ultima, _ := svc.Coletor.UltimoRelatorio()
		if !ultima.IsZero() {
			ultimaColeta = ultima.Format(time.RFC3339)
		}
	}

	now := date.Now(r).UTC()
	restante := max(int64(0), cliente.LimiteMensal-usadoMes)

	return inertia.Render("Portal/Web/Index", inertia.Props{
		"cliente": cliente,
		"cota": map[string]any{
			"usado_mes":     usadoMes,
			"limite_mensal": cliente.LimiteMensal,
			"restante":      restante,
			"reinicia_em":   apikey.InicioDoProximoMesBrasil(now).Format("02/01/2006"),
		},
		"resumo": map[string]any{
			"webhooks_ativos": webhooksAtivos,
			"total_calculos":  totalCalculos,
			"total_indices":   len(svc.CalcEngine.Repositorio().ListarIndices()),
			"ultima_coleta":   ultimaColeta,
		},
		"ultimosUsos": ultimosUsos,
	})
}

func cotaProps(r *web.Request, cliente models.Cliente) (map[string]any, error) {
	usadoMes, err := services.From(r).APIKeys.ObterConsumoMes(r, cliente.ID)
	if err != nil {
		return nil, err
	}
	now := date.Now(r).UTC()
	return map[string]any{
		"usado_mes":     usadoMes,
		"limite_mensal": cliente.LimiteMensal,
		"restante":      max(int64(0), cliente.LimiteMensal-usadoMes),
		"reinicia_em":   apikey.InicioDoProximoMesBrasil(now).Format("02/01/2006"),
	}, nil
}
