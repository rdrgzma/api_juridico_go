package saude

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"

	"go.laravel.com/config"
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

type openAPIServer struct {
	URL         string `json:"url"`
	Description string `json:"description"`
}

func buildOpenAPIServers(r *web.Request) []openAPIServer {
	servers := make([]openAPIServer, 0, 3)
	seen := map[string]struct{}{}
	add := func(rawURL, desc string) {
		u := strings.TrimRight(strings.TrimSpace(rawURL), "/")
		if u == "" {
			return
		}
		if _, exists := seen[u]; exists {
			return
		}
		seen[u] = struct{}{}
		servers = append(servers, openAPIServer{URL: u, Description: desc})
	}

	// 1. Origem ativa da requisição (evita erro de CORS no "Try it out" do Swagger)
	if root := r.Root(); root != "" {
		add(root, "Servidor Atual")
	}

	// 2. APP_URL configurado no ambiente (quando diferente do host da requisição)
	if cfg := config.From(r); cfg != nil && cfg.App.URL != "" {
		add(cfg.App.URL, "Servidor Configurado (APP_URL)")
	}

	// 3. Fallbacks oficiais de produção e desenvolvimento
	add("https://juridicosaas.fabricadanet.com.br", "Servidor de Produção (HTTPS)")
	add("http://localhost:8000", "Servidor Local de Desenvolvimento")

	return servers
}

func OpenAPI(r *web.Request) *web.Response {
	if deny := authorizeAPIDocs(r); deny != nil {
		return deny
	}

	var spec map[string]any
	if err := json.Unmarshal(openAPIJSON, &spec); err == nil {
		spec["servers"] = buildOpenAPIServers(r)
		if info, ok := spec["info"].(map[string]any); ok {
			if v := buildinfo.Current().Versao; v != "" {
				info["version"] = v
			}
		}
		if payload, err := json.MarshalIndent(spec, "", "  "); err == nil {
			return web.Text(string(payload)).
				WithHeader("Content-Type", "application/json; charset=utf-8")
		}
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
