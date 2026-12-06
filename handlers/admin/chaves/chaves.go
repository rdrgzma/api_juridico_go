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
	"app/juridico/apikey"
	"app/models"
)

type StoreChave struct {
	ClienteID int64  `json:"cliente_id"`
	Nome      string `json:"nome"`
}

func (f *StoreChave) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClienteID, rule.Required, rule.Min(1)),
		rule.Field(&f.Nome, rule.Required, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	chaves, err := model.Query[models.Chave]().
		With("cliente").
		OrderByDesc("id").
		Limit(150).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	clientes, err := model.Query[models.Cliente]().
		OrderBy("nome").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Chaves", inertia.Props{
		"chaves":   chaves,
		"clientes": clientes,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreChave]()
	if err != nil {
		return web.Fail(err)
	}

	cliente, err := model.Find[models.Cliente](r, form.ClienteID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("cliente_id", "Cliente não encontrado.")
		}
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
		"admin_chave_criada",
		fmt.Sprintf("chave:%d", chave.ID),
		fmt.Sprintf("Chave '%s' (%s...) emitida para cliente '%s'", chave.Nome, chave.Prefixo, cliente.Nome),
		r.IP(),
	)

	r.Session().Flash("novaChave", plain)
	r.Session().Flash("toast", fmt.Sprintf("Chave emitida para %s! Copie agora — exibida apenas uma vez.", cliente.Nome))

	return web.RedirectRoute("admin.chaves.index")
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("chave")
	if err != nil {
		return web.Fail(err)
	}

	chave, err := model.Find[models.Chave](r, id)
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
			"admin_chave_revogada",
			fmt.Sprintf("chave:%d", chave.ID),
			fmt.Sprintf("Chave '%s' (%s...) revogada pelo admin", chave.Nome, chave.Prefixo),
			r.IP(),
		)
	}

	r.Session().Flash("toast", "Chave revogada com sucesso.")
	return web.RedirectRoute("admin.chaves.index")
}
