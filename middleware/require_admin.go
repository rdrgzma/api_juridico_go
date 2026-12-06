package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.AccessAdmin()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
