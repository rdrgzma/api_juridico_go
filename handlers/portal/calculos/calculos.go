package calculos

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	calculos, err := model.Query[models.CalculoSalvo]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Calculos", inertia.Props{
		"cliente":  cliente,
		"calculos": calculos,
	})
}

func Refresh(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("calculo")
	if err != nil {
		return web.Fail(err)
	}

	original, err := model.Query[models.CalculoSalvo]().
		WhereEq("id", id).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	atualizado, err := actions.AtualizarCalculoParaHoje(r, &original)
	if err != nil {
		r.Session().Flash("erro", "Não foi possível atualizar o cálculo: "+err.Error())
		return web.RedirectRoute("portal.calculos.index")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"calculo_atualizado",
		fmt.Sprintf("calculo:%s", atualizado.UUID),
		fmt.Sprintf("Cálculo %s atualizado para hoje (%s)", original.UUID[:8], atualizado.DataAtualizacao),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Novo laudo atualizado gerado (%s)!", atualizado.UUID[:8]))
	return web.RedirectRoute("portal.calculos.index")
}
