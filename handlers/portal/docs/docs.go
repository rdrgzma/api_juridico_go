package docs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	var prefixoExemplo string
	chave, err := model.Query[models.Chave]().
		WhereEq("cliente_id", cliente.ID).
		WhereNull("revogada_em").
		OrderByDesc("id").
		First(r)
	if err == nil {
		prefixoExemplo = chave.Prefixo + "..."
	}

	return inertia.Render("Portal/Documentacao", inertia.Props{
		"cliente":        cliente,
		"baseUrl":        r.Root(),
		"prefixoExemplo": prefixoExemplo,
	})
}
