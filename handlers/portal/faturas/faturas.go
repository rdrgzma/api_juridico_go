package faturas

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return fail
	}

	faturas, err := model.Query[models.Fatura]().
		WhereEq("cliente_id", cli.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var totalPago, totalAberto int64
	for _, f := range faturas {
		switch f.Status {
		case "pago":
			totalPago += f.ValorCentavos
		case "pendente", "vencida":
			totalAberto += f.ValorCentavos
		}
	}

	return inertia.Render("Portal/Faturas", inertia.Props{
		"faturas": faturas,
		"resumo": map[string]any{
			"plano":                 cli.Plano,
			"valor_mensal_centavos": cli.ValorMensalCentavos,
			"billing_status":        cli.BillingStatus,
			"total_pago_centavos":   totalPago,
			"total_aberto_centavos": totalAberto,
		},
	})
}
