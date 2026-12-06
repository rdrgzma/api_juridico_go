package eventos

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	eventos, err := model.Query[models.Evento]().
		OrderByDesc("id").
		Limit(150).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Eventos", inertia.Props{
		"eventos": eventos,
	})
}
