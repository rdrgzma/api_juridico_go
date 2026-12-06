package usos

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type filterQuery struct {
	SomenteCobrados string `json:"somente_cobrados"`
}

func Index(r *web.Request) *web.Response {
	q, _ := r.Query[filterQuery]()
	somenteCobrados := q.SomenteCobrados == "1" || q.SomenteCobrados == "true"

	query := model.Query[models.Uso]().
		With("cliente").
		OrderByDesc("id").
		Limit(150)

	if somenteCobrados {
		query = query.WhereEq("cobrado", true)
	}

	usos, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Usos", inertia.Props{
		"usos":            usos,
		"somenteCobrados": somenteCobrados,
	})
}
