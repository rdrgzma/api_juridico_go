package webarea

import (
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	jurprazos "app/juridico/prazos"
)

type feriadosQuery struct {
	Ano string `json:"ano"`
}

func PrazosPage(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	anoAtual := date.Now(r).Year()

	return inertia.Render("Portal/Web/Prazos", inertia.Props{
		"cliente":  cliente,
		"anoAtual": anoAtual,
		"feriados": jurprazos.ListarFeriadosAno(anoAtual),
	})
}

func CalcularPrazo(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	req, err := r.Bind[jurprazos.CalculoPrazoRequest]()
	if err != nil {
		return erroJSON(http.StatusBadRequest, "requisicao_invalida", "Dados inválidos para cálculo de prazo.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:prazos.calcular", "/portal/web/prazos/calcular", false, func() *web.Response {
		resp, err := jurprazos.CalcularPrazoProcessual(req)
		if err != nil {
			return erroJSON(http.StatusUnprocessableEntity, "erro_calculo_prazo", err.Error())
		}

		return web.JSON(resp)
	})
}

func ListarFeriados(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	ano := date.Now(r).Year()
	if q, err := r.Query[feriadosQuery](); err == nil && q.Ano != "" {
		if v, err := strconv.Atoi(q.Ano); err == nil && v >= 1990 && v <= 2100 {
			ano = v
		}
	}

	return portalctx.ExecutarComCota(r, cliente, "web:prazos.feriados", "/portal/web/prazos/feriados", false, func() *web.Response {
		return web.JSON(map[string]any{
			"ok":       true,
			"ano":      ano,
			"feriados": jurprazos.ListarFeriadosAno(ano),
		})
	})
}
