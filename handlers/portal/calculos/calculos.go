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
	"app/services"
)

func resolveCalculadoraAccess(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}
	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}
	if !cliente.CalculadoraHabilitada {
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return cliente, nil
}

func Calculadora(r *web.Request) *web.Response {
	cliente, fail := resolveCalculadoraAccess(r)
	if fail != nil {
		return fail
	}

	indices := services.From(r).CalcEngine.Repositorio().ListarIndices()
	user := models.CurrentUser(r)

	prefill := map[string]string{
		"nome":     cliente.Nome,
		"email":    cliente.Email,
		"whatsapp": "",
	}
	if user != nil {
		if user.Name != "" {
			prefill["nome"] = user.Name
		}
		if user.Email != "" {
			prefill["email"] = user.Email
		}
		if user.Whatsapp != "" {
			prefill["whatsapp"] = user.Whatsapp
		}
	}

	return inertia.Render("Public/Calculadora", inertia.Props{
		"indices":     indices,
		"hoje":        actions.AgoraAdmin(r).Format("2006-01-02"),
		"inPortal":    true,
		"prefillLead": prefill,
	})
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveCalculadoraAccess(r)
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
	cliente, fail := resolveCalculadoraAccess(r)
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
