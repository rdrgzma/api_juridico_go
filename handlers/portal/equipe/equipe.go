package equipe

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
	"app/handlers/portal/portalctx"
	"app/models"
)

type StoreMembroInput struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *StoreMembroInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150)),
		rule.Field(&f.Password, rule.Required, rule.Min(6), rule.Max(100)),
	)
}

type WhiteLabelInput struct {
	WhitelabelNome      string `json:"whitelabel_nome"`
	WhitelabelCabecalho string `json:"whitelabel_cabecalho"`
	WhitelabelLogoURL   string `json:"whitelabel_logo_url"`
}

func resolveClienteEquipe(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}
	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}
	if !cliente.EquipeWhitelabelHabilitado {
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return cliente, nil
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveClienteEquipe(r)
	if fail != nil {
		return fail
	}

	membros, err := model.Query[models.User]().
		WhereEq("cliente_id", cliente.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	whitelabel, _ := db.SelectOne[struct {
		Nome      string `db:"whitelabel_nome"`
		Cabecalho string `db:"whitelabel_cabecalho"`
		LogoURL   string `db:"whitelabel_logo_url"`
	}](r, "SELECT whitelabel_nome, whitelabel_cabecalho, whitelabel_logo_url FROM clientes WHERE id = ?", cliente.ID)

	return inertia.Render("Portal/Equipe", inertia.Props{
		"cliente": cliente,
		"membros": membros,
		"whitelabel": map[string]string{
			"nome":      whitelabel.Nome,
			"cabecalho": whitelabel.Cabecalho,
			"logo_url":  whitelabel.LogoURL,
		},
	})
}

func Store(r *web.Request) *web.Response {
	cliente, fail := resolveClienteEquipe(r)
	if fail != nil {
		return fail
	}

	form, err := r.Validate[StoreMembroInput]()
	if err != nil {
		return web.Fail(err)
	}

	_, existsErr := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if existsErr == nil {
		r.Session().Flash("erro", "Já existe um usuário cadastrado com este e-mail.")
		return web.RedirectRoute("portal.equipe.index")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	u := models.User{
		Name:      strings.TrimSpace(form.Name),
		Email:     form.Email,
		Password:  hashed,
		Role:      models.RoleCliente,
		Ativo:     true,
		ClienteID: &cliente.ID,
	}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(r, models.CurrentUser(r), "equipe_membro_criado", u.Email,
		fmt.Sprintf("Sub-conta '%s' adicionada ao escritório", u.Email), r.IP())

	r.Session().Flash("toast", fmt.Sprintf("Membro %s adicionado à equipe do escritório.", u.Name))
	return web.RedirectRoute("portal.equipe.index")
}

func Toggle(r *web.Request) *web.Response {
	cliente, fail := resolveClienteEquipe(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("membro")
	if err != nil {
		return web.Fail(err)
	}

	membro, err := model.Query[models.User]().WhereEq("id", id).WhereEq("cliente_id", cliente.ID).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	atual := models.CurrentUser(r)
	if atual != nil && atual.ID == membro.ID {
		r.Session().Flash("erro", "Você não pode desativar o próprio usuário logado.")
		return web.RedirectRoute("portal.equipe.index")
	}

	membro.Ativo = !membro.Ativo
	if err := model.Save(r, &membro); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Status do membro atualizado.")
	return web.RedirectRoute("portal.equipe.index")
}

func SaveWhiteLabel(r *web.Request) *web.Response {
	cliente, fail := resolveClienteEquipe(r)
	if fail != nil {
		return fail
	}

	var input WhiteLabelInput
	_ = r.BindInto(&input)

	_, err := db.Exec(r, `
		UPDATE clientes
		SET whitelabel_nome = ?, whitelabel_cabecalho = ?, whitelabel_logo_url = ?
		WHERE id = ?
	`, strings.TrimSpace(input.WhitelabelNome), strings.TrimSpace(input.WhitelabelCabecalho), strings.TrimSpace(input.WhitelabelLogoURL), cliente.ID)
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Identidade White-Label do escritório salva para Laudos A4 e Relatórios PDF.")
	return web.RedirectRoute("portal.equipe.index")
}
