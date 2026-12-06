package perfil

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePerfilInput struct {
	Name               string `json:"name"`
	Whatsapp           string `json:"whatsapp"`
	EnderecoEscritorio string `json:"endereco_escritorio"`
	AvatarURL          string `json:"avatar_url"`
	NovaSenha          string `json:"nova_senha"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	return inertia.Render("Portal/Perfil", inertia.Props{
		"perfil": map[string]any{
			"id":                  user.ID,
			"name":                user.Name,
			"email":               user.Email,
			"avatar_url":          user.AvatarURL,
			"whatsapp":            user.Whatsapp,
			"endereco_escritorio": user.EnderecoEscritorio,
			"role":                user.Role,
		},
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	var name, whatsapp, endereco, avatarURL, novaSenha string
	contentType := r.Request.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		if err := r.Request.ParseMultipartForm(5 << 20); err != nil {
			r.Session().Flash("erro", "Arquivo muito grande (máximo 5 MB).")
			return web.RedirectRoute("portal.perfil.show")
		}
		name = r.Request.FormValue("name")
		whatsapp = r.Request.FormValue("whatsapp")
		endereco = r.Request.FormValue("endereco_escritorio")
		avatarURL = r.Request.FormValue("avatar_url")
		novaSenha = r.Request.FormValue("nova_senha")

		if file, header, err := r.Request.FormFile("avatar_file"); err == nil {
			defer file.Close()
			if header.Size > 2<<20 {
				r.Session().Flash("erro", "O avatar deve ter no máximo 2 MB.")
				return web.RedirectRoute("portal.perfil.show")
			}
			ext := strings.ToLower(filepath.Ext(header.Filename))
			switch ext {
			case ".png", ".jpg", ".jpeg", ".webp":
			default:
				r.Session().Flash("erro", "Formato de avatar inválido. Use PNG, JPG ou WEBP.")
				return web.RedirectRoute("portal.perfil.show")
			}
			uploadDir := filepath.Join("public", "uploads", "avatars")
			if err := os.MkdirAll(uploadDir, 0o755); err != nil {
				return web.Fail(err)
			}
			filename := fmt.Sprintf("user_%d_%d%s", user.ID, time.Now().UnixNano(), ext)
			dstPath := filepath.Join(uploadDir, filename)
			dst, err := os.Create(dstPath)
			if err != nil {
				return web.Fail(err)
			}
			_, copyErr := io.Copy(dst, file)
			closeErr := dst.Close()
			if copyErr != nil {
				return web.Fail(copyErr)
			}
			if closeErr != nil {
				return web.Fail(closeErr)
			}
			avatarURL = "/uploads/avatars/" + filename
		}
	} else {
		var input UpdatePerfilInput
		_ = r.BindInto(&input)
		name = input.Name
		whatsapp = input.Whatsapp
		endereco = input.EnderecoEscritorio
		avatarURL = input.AvatarURL
		novaSenha = input.NovaSenha
	}

	name = strings.TrimSpace(name)
	if name == "" {
		r.Session().Flash("erro", "O nome é obrigatório.")
		return web.RedirectRoute("portal.perfil.show")
	}

	novaSenha = strings.TrimSpace(novaSenha)
	if novaSenha != "" {
		if len(novaSenha) < 6 {
			r.Session().Flash("erro", "A nova senha deve ter pelo menos 6 caracteres.")
			return web.RedirectRoute("portal.perfil.show")
		}
		hashed, err := hash.Make(r, novaSenha)
		if err != nil {
			return web.Fail(err)
		}
		user.Password = hashed
	}

	// Somente o administrador pode alterar o e-mail do usuário; mantemos user.Email intocado aqui.
	user.Name = name
	user.Whatsapp = strings.TrimSpace(whatsapp)
	user.EnderecoEscritorio = strings.TrimSpace(endereco)
	user.AvatarURL = strings.TrimSpace(avatarURL)

	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Perfil atualizado com sucesso.")
	return web.RedirectRoute("portal.perfil.show")
}
