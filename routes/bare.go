package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/api/saude"
)

func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/saude", saude.Show).Name("api.saude")
}
