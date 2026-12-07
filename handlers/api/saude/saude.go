package saude

import (
	_ "embed"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/buildinfo"
)

//go:embed openapi.json
var openAPIJSON []byte

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8">
  <title>Documentação Swagger — API Jurídica</title>
  <link rel="stylesheet" type="text/css" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css" />
  <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
  <style>
    html { box-sizing: border-box; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin: 0; background: #fafafa; }
    .swagger-ui .topbar { display: none; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
  <script>
    window.onload = function() {
      window.ui = SwaggerUIBundle({
        url: "/openapi.json",
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        plugins: [
          SwaggerUIBundle.plugins.DownloadUrl
        ],
        layout: "BaseLayout"
      });
    };
  </script>
</body>
</html>`

// authorizeAPIDocs restringe /docs e /openapi.json para administradores ou
// clientes ativos cujo plano/perfil inclua acesso à API (perfis api e ambos).
func authorizeAPIDocs(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	if user.IsAdmin() {
		return nil
	}
	if user.ClienteID == nil {
		return web.Abort(http.StatusForbidden)
	}

	cliente, err := model.Find[models.Cliente](r, *user.ClienteID)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusForbidden)
		}
		return web.Fail(err)
	}
	if !cliente.Ativo || !cliente.PermiteAPI() {
		return web.Abort(http.StatusForbidden)
	}

	return nil
}

func Show(r *web.Request) *web.Response {
	info := buildinfo.Current()
	return web.JSON(map[string]any{
		"ok":         true,
		"versao":     info.Versao,
		"commit":     info.Commit,
		"built_at":   info.BuiltAt,
		"go_version": info.GoVersion,
	}).WithHeader("X-API-Version", info.Versao)
}

func OpenAPI(r *web.Request) *web.Response {
	if deny := authorizeAPIDocs(r); deny != nil {
		return deny
	}

	return web.Text(string(openAPIJSON)).
		WithHeader("Content-Type", "application/json; charset=utf-8")
}

func Docs(r *web.Request) *web.Response {
	if deny := authorizeAPIDocs(r); deny != nil {
		return deny
	}

	return web.HTML(swaggerUIHTML).
		WithHeader("Content-Security-Policy", "default-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; connect-src 'self' http://localhost:* http://127.0.0.1:* https:; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; img-src 'self' data: https://cdn.jsdelivr.net; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net;")
}
