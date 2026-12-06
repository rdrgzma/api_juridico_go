package admins

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreAdmin struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *StoreAdmin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(6), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	admins, err := model.Query[models.User]().
		WhereEq("role", models.RoleAdmin).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Admins", inertia.Props{
		"admins": admins,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreAdmin]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	admin := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
		Role:     models.RoleAdmin,
		Ativo:    true,
	}
	if err := model.Create(r, &admin); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"admin_criado",
		fmt.Sprintf("user:%d", admin.ID),
		fmt.Sprintf("Novo administrador '%s' (%s) cadastrado", admin.Name, admin.Email),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Administrador %s criado com sucesso.", admin.Name))
	return web.RedirectRoute("admin.admins.index")
}

type UpdateAdmin struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *UpdateAdmin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("admin")
	if err != nil {
		return web.Fail(err)
	}

	target, err := model.Query[models.User]().
		WhereEq("id", id).
		WhereEq("role", models.RoleAdmin).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateAdmin]()
	if err != nil {
		return web.Fail(err)
	}

	if _, existsErr := model.Query[models.User]().
		WhereEq("email", form.Email).
		WhereNe("id", target.ID).
		First(r); existsErr == nil {
		r.Session().Flash("erro", "Já existe outro usuário cadastrado com este e-mail.")
		return web.RedirectRoute("admin.admins.index")
	}

	target.Name = strings.TrimSpace(form.Name)
	target.Email = strings.TrimSpace(form.Email)

	if pwd := strings.TrimSpace(form.Password); pwd != "" {
		if len(pwd) < 6 {
			r.Session().Flash("erro", "A nova senha deve ter pelo menos 6 caracteres.")
			return web.RedirectRoute("admin.admins.index")
		}
		hashed, err := hash.Make(r, pwd)
		if err != nil {
			return web.Fail(err)
		}
		target.Password = hashed
	}

	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"admin_atualizado",
		fmt.Sprintf("user:%d", target.ID),
		fmt.Sprintf("Colaborador/Admin '%s' (%s) atualizado", target.Name, target.Email),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Colaborador %s atualizado com sucesso.", target.Name))
	return web.RedirectRoute("admin.admins.index")
}

func Toggle(r *web.Request) *web.Response {
	id, err := r.PathInt("admin")
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current != nil && current.ID == id {
		r.Session().Flash("erro", "Você não pode desativar sua própria conta de administrador.")
		return web.RedirectRoute("admin.admins.index")
	}

	target, err := model.Query[models.User]().
		WhereEq("id", id).
		WhereEq("role", models.RoleAdmin).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	target.Ativo = !target.Ativo
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		current,
		"admin_status_alterado",
		fmt.Sprintf("user:%d", target.ID),
		fmt.Sprintf("Administrador %s alterado para ativo=%v", target.Email, target.Ativo),
		r.IP(),
	)

	r.Session().Flash("toast", "Status do administrador atualizado.")
	return web.RedirectRoute("admin.admins.index")
}
