package usos

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/models"
)

type filterQuery struct {
	SomenteCobrados string `json:"somente_cobrados"`
}

func Index(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return fail
	}

	q, _ := r.Query[filterQuery]()
	somenteCobrados := q.SomenteCobrados == "1" || q.SomenteCobrados == "true"

	query := model.Query[models.Uso]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Limit(100)

	if somenteCobrados {
		query = query.WhereEq("cobrado", true)
	}

	usos, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Usos", inertia.Props{
		"cliente":         cliente,
		"usos":            usos,
		"somenteCobrados": somenteCobrados,
	})
}
