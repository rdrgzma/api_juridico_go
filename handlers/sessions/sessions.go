package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Muitas tentativas de login. Aguarde um minuto e tente novamente."))
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)
		return web.Invalid("email", "E-mail ou senha inválidos.")
	}

	if !user.Ativo {
		return web.Invalid("email", "Esta conta está suspensa. Entre em contato com o suporte.")
	}

	var clientePerfil models.PerfilCliente
	if user.Role == models.RoleCliente && user.ClienteID != nil {
		cliente, err := model.Find[models.Cliente](r, *user.ClienteID)
		if err != nil || !cliente.Ativo {
			return web.Invalid("email", "A conta da sua empresa está suspensa. Entre em contato com o suporte.")
		}
		clientePerfil = cliente.PerfilNormalizado()
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	now := date.Now(r).UTC()
	user.UltimoLogin = &now
	_ = model.Save(r, user)

	actions.RegistrarEvento(r, user, "login", user.Email, "Acesso autenticado via web", r.IP())

	if user.IsAdmin() {
		return auth.RedirectIntendedRoute("admin.dashboard")
	}

	if clientePerfil == models.PerfilWeb {
		return auth.RedirectIntendedRoute("portal.web.index")
	}

	return auth.RedirectIntendedRoute("portal.dashboard")
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	actions.RegistrarEvento(r, user, "logout", "", "Sessão encerrada", r.IP())

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
