package chaves

import (
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/juridico/apikey"
	"app/models"
)

type StoreChave struct {
	Nome string `json:"nome"`
}

func (f *StoreChave) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nome, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	chaves, err := model.Query[models.Chave]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Chaves", inertia.Props{
		"cliente": cliente,
		"chaves":  chaves,
	})
}

func Store(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	form, err := r.Validate[StoreChave]()
	if err != nil {
		return web.Fail(err)
	}

	plain, prefixo, hash, err := apikey.GenerateKey()
	if err != nil {
		return web.Fail(err)
	}

	chave := models.Chave{
		ClienteID: cliente.ID,
		Nome:      form.Nome,
		Prefixo:   prefixo,
		Hash:      hash,
	}
	if err := model.Create(r, &chave); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"chave_criada",
		fmt.Sprintf("chave:%d", chave.ID),
		fmt.Sprintf("Nova chave '%s' (%s...) emitida no portal", chave.Nome, chave.Prefixo),
		r.IP(),
	)

	r.Session().Flash("novaChave", plain)
	r.Session().Flash("toast", "Nova chave de API gerada! Copie-a agora — ela não será exibida novamente.")

	return web.RedirectRoute("portal.chaves.index")
}

func Destroy(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	chaveID, err := r.PathInt("chave")
	if err != nil {
		return web.Fail(err)
	}

	chave, err := model.Query[models.Chave]().
		WhereEq("id", chaveID).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if chave.RevogadaEm == nil {
		now := date.Now(r).UTC()
		chave.RevogadaEm = &now
		if err := model.Save(r, &chave); err != nil {
			return web.Fail(err)
		}

		actions.RegistrarEvento(
			r,
			models.CurrentUser(r),
			"chave_revogada",
			fmt.Sprintf("chave:%d", chave.ID),
			fmt.Sprintf("Chave '%s' (%s...) revogada pelo cliente", chave.Nome, chave.Prefixo),
			r.IP(),
		)
	}

	r.Session().Flash("toast", "Chave revogada com sucesso.")
	return web.RedirectRoute("portal.chaves.index")
}
