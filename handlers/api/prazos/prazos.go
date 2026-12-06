package prazos

import (
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/handlers/api/apierr"
	jurprazos "app/juridico/prazos"
)

type feriadosQuery struct {
	Ano string `json:"ano"`
}

func Store(r *web.Request) *web.Response {
	req, err := r.Bind[jurprazos.CalculoPrazoRequest]()
	if err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida", "Corpo da requisição JSON inválido.")
	}

	resp, err := jurprazos.CalcularPrazoProcessual(req)
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "erro_calculo_prazo", err.Error())
	}

	return web.JSON(resp)
}

func Feriados(r *web.Request) *web.Response {
	ano := date.Now(r).Year()
	if q, err := r.Query[feriadosQuery](); err == nil && q.Ano != "" {
		if v, err := strconv.Atoi(q.Ano); err == nil && v >= 1990 && v <= 2100 {
			ano = v
		}
	}

	return web.JSON(map[string]any{
		"ok":       true,
		"ano":      ano,
		"feriados": jurprazos.ListarFeriadosAno(ano),
	})
}
