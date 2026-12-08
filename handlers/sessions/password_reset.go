package sessions

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type forgotPasswordInput struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *forgotPasswordInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type resetPasswordInput struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *resetPasswordInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(6), rule.Max(100)),
	)
}

func ForgotForm(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{})
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[forgotPasswordInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, userErr := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if userErr == nil && user.Ativo {
		raw := make([]byte, 24)
		_, _ = rand.Read(raw)
		plainToken := hex.EncodeToString(raw)
		sum := sha256.Sum256([]byte(plainToken))
		tokenHash := hex.EncodeToString(sum[:])

		now := date.Now(r).UTC()
		_, _ = db.Exec(r, "DELETE FROM password_reset_tokens WHERE email = ?", user.Email)
		_, _ = db.Exec(r, "INSERT INTO password_reset_tokens (email, token, created_at) VALUES (?, ?, ?)", user.Email, tokenHash, now)

		resetURL := fmt.Sprintf("%s/reset-password?token=%s&email=%s", r.Root(), plainToken, user.Email)
		_ = actions.EnviarEmailSistema(r, mail.Message{
			To:      []mail.Address{{Email: user.Email, Name: user.Name}},
			Subject: "Redefinição de Senha — Robô Jurídico",
			Text:    fmt.Sprintf("Olá %s,\n\nAcesse o link abaixo para redefinir sua senha (válido por 60 minutos):\n%s\n", user.Name, resetURL),
		})

		actions.RegistrarEvento(r, &user, "senha_reset_solicitado", user.Email, "Link de redefinição de senha enviado", r.IP())
	}

	r.Session().Flash("toast", "Se o e-mail estiver cadastrado e ativo, enviamos as instruções de redefinição.")
	return web.RedirectRoute("password.forgot")
}

func ResetForm(r *web.Request) *web.Response {
	token := strings.TrimSpace(r.PathValue("token"))
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": token,
		"email": strings.TrimSpace(r.URL.Query().Get("email")),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[resetPasswordInput]()
	if err != nil {
		return web.Fail(err)
	}

	sum := sha256.Sum256([]byte(strings.TrimSpace(form.Token)))
	tokenHash := hex.EncodeToString(sum[:])

	type resetRow struct {
		Email     string    `db:"email"`
		Token     string    `db:"token"`
		CreatedAt time.Time `db:"created_at"`
	}
	row, err := db.SelectOne[resetRow](r, "SELECT email, token, created_at FROM password_reset_tokens WHERE email = ? AND token = ?", form.Email, tokenHash)
	if err != nil {
		return web.Invalid("token", "Token de redefinição inválido ou expirado.")
	}
	if date.Now(r).UTC().Sub(row.CreatedAt.UTC()) > 60*time.Minute {
		return web.Invalid("token", "Este link de redefinição expirou. Solicite um novo.")
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		return web.Invalid("email", "Usuário não encontrado.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user.Password = hashed
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	_, _ = db.Exec(r, "DELETE FROM password_reset_tokens WHERE email = ?", form.Email)
	actions.RegistrarEvento(r, &user, "senha_redefinida", user.Email, "Senha redefinida com sucesso via token", r.IP())

	r.Session().Flash("toast", "Senha redefinida com sucesso! Já pode entrar com sua nova senha.")
	return web.RedirectRoute("login")
}
