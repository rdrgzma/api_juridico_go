package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/juridico/apikey"
	"app/models"
	"app/services"
	"app/tests"
)

const cnjValido = "0000832-35.2018.4.01.3202"

func createClienteComChave(t *testing.T, client *laraveltest.Client, limiteMensal int64, ativo bool) (models.Cliente, string) {
	t.Helper()

	cliente := client.Create(factories.Cliente, func(c *models.Cliente) {
		c.LimiteMensal = limiteMensal
		c.Ativo = ativo
	})

	plain, prefixo, hash, err := apikey.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}

	chave := models.Chave{
		ClienteID: cliente.ID,
		Nome:      "Chave Teste",
		Prefixo:   prefixo,
		Hash:      hash,
	}
	if err := model.Create(client.Context(), &chave); err != nil {
		t.Fatal(err)
	}

	return cliente, plain
}

func TestPublicHealthAndSwaggerRoutes(t *testing.T) {
	client := tests.New(t)

	// Check de saúde continua público
	client.GetJSON("/saude").
		AssertOK().
		AssertJSONPath("ok", true)

	// Documentação Swagger e OpenAPI não são públicas
	client.Get("/docs").AssertRedirect("/login")
	client.Get("/openapi.json").AssertRedirect("/login")
	client.GetJSON("/openapi.json").AssertStatus(http.StatusUnauthorized)

	// Admin sem cliente vinculado acessa /docs e /openapi.json
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
		u.Ativo = true
		u.ClienteID = nil
	})
	asAdmin := client.ActingAs(&admin)
	asAdmin.Get("/openapi.json").
		AssertOK().
		AssertSee("openapi").
		AssertSee("https://juridicosaas.fabricadanet.com.br").
		AssertDontSee("api.seudominio.com.br")
	asAdmin.Get("/docs").
		AssertOK().
		AssertSee("SwaggerUIBundle")

	// Cliente exclusivo Web NÃO acessa documentação da API
	_, userWeb, _ := createPortalUserComPerfil(t, client, "docs-web@empresa.com.br", "segredo123", models.PerfilWeb, 100)
	asWeb := client.ActingAs(&userWeb)
	asWeb.Get("/openapi.json").AssertStatus(http.StatusForbidden)
	asWeb.Get("/docs").AssertStatus(http.StatusForbidden)

	// Cliente API acessa /docs e /openapi.json
	_, userAPI, _ := createPortalUserComPerfil(t, client, "docs-api@empresa.com.br", "segredo123", models.PerfilAPI, 100)
	asAPI := client.ActingAs(&userAPI)
	asAPI.Get("/openapi.json").
		AssertOK().
		AssertSee("openapi")
	asAPI.Get("/docs").
		AssertOK().
		AssertSee("SwaggerUIBundle")

	// Cliente Web+API (ambos) acessa /docs e /openapi.json
	_, userAmbos, _ := createPortalUserComPerfil(t, client, "docs-ambos@empresa.com.br", "segredo123", models.PerfilAmbos, 100)
	asAmbos := client.ActingAs(&userAmbos)
	asAmbos.Get("/openapi.json").
		AssertOK().
		AssertSee("openapi")
	asAmbos.Get("/docs").
		AssertOK().
		AssertSee("SwaggerUIBundle")

	// Cliente API suspenso não acessa documentação
	clienteSuspenso, userSuspenso, _ := createPortalUserComPerfil(t, client, "docs-suspenso@empresa.com.br", "segredo123", models.PerfilAPI, 100)
	if _, err := db.Exec(client.Context(), "UPDATE clientes SET ativo = ? WHERE id = ?", false, clienteSuspenso.ID); err != nil {
		t.Fatal(err)
	}
	asSuspenso := client.ActingAs(&userSuspenso)
	asSuspenso.Get("/openapi.json").AssertStatus(http.StatusForbidden)
	asSuspenso.Get("/docs").AssertStatus(http.StatusForbidden)
}

func TestAPIAuthenticationBoundaries(t *testing.T) {
	client := tests.New(t)

	// Sem chave -> 401
	client.GetJSON("/v1/conta").
		AssertStatus(http.StatusUnauthorized).
		AssertJSONPath("ok", false).
		AssertJSONPath("erro.codigo", "nao_autorizado")

	// Cliente suspenso -> 403
	_, chaveSuspensa := createClienteComChave(t, client, 100, false)
	client.WithHeader("X-API-Key", chaveSuspensa).
		GetJSON("/v1/conta").
		AssertStatus(http.StatusForbidden).
		AssertJSONPath("erro.codigo", "conta_suspensa")

	// Chave revogada -> 401
	cliente, chaveRevogada := createClienteComChave(t, client, 100, true)
	now := time.Now().UTC()
	_, err := db.Exec(client.Context(), "UPDATE chaves SET revogada_em = ? WHERE cliente_id = ?", now, cliente.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.WithHeader("X-API-Key", chaveRevogada).
		GetJSON("/v1/conta").
		AssertStatus(http.StatusUnauthorized)

	// Chave válida via Bearer -> 200
	_, chaveValida := createClienteComChave(t, client, 500, true)
	client.WithToken(chaveValida).
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("limite_mensal", 500).
		AssertJSONPath("usado_no_mes", 0).
		AssertJSONPath("restante", 500)
}

func TestInternalAPIKeyFromEnvHasUnlimitedQuota(t *testing.T) {
	const internalKey = "rj_internal_super_secret_key_for_testing_123456"
	client := tests.New(t, laraveltest.Env(map[string]string{
		"API_CHAVES": "painel:" + internalKey,
	}))

	client.WithHeader("X-API-Key", internalKey).
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("cliente", "painel").
		AssertJSONPath("plano", "interno")
}

func TestCNJDecodeEndpoint(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 10, true)

	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/cnj/"+cnjValido).
		AssertOK().
		AssertHeader("X-Cota-Usada", "0").
		AssertJSONPath("ok", true).
		AssertJSONPath("valido", true).
		AssertJSONPath("tribunal", "TRF1").
		AssertJSONPath("ano", 2018)

	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/cnj/0000000-00.2024.8.26.0100").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("valido", false)
}

func TestProcessosAndQuotaEnforcement(t *testing.T) {
	djServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"tribunal":        "TRF1",
							"grau":            "G1",
							"classe":          map[string]any{"nome": "Procedimento Comum Cível"},
							"assuntos":        []map[string]any{{"nome": "Indenização por Dano Moral"}},
							"orgaoJulgador":   map[string]any{"nome": "1ª Vara Federal da Comarca de Manaus"},
							"valorCausa":      15000.50,
							"dataAjuizamento": "20180510103000",
							"partes": []map[string]any{
								{"nome": "JOAO DA SILVA", "polo": "ATIVO"},
								{"nome": "UNIAO FEDERAL", "polo": "PASSIVO"},
							},
							"movimentos": []map[string]any{
								{
									"codigo":   26,
									"nome":     "Distribuição",
									"dataHora": "2018-05-10T10:30:00.000Z",
								},
							},
						},
					},
				},
			},
		})
	}))
	defer djServer.Close()

	comunicaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"count": 1,
			"items": []map[string]any{
				{
					"id":                    12345,
					"data_disponibilizacao": "2024-06-15",
					"tipoComunicacao":       "Intimação",
					"tipoDocumento":         "Despacho",
					"nomeOrgao":             "1ª Vara Federal",
					"numero_processo":       cnjValido,
					"nomeClasse":            "Procedimento Comum Cível",
					"texto":                 "Intime-se a parte autora para manifestação.",
					"hash":                  "abc123certidao",
				},
			},
		})
	}))
	defer comunicaServer.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.DataJud.SetBaseURL(djServer.URL)
	svcs.Comunica.SetBaseURL(comunicaServer.URL)

	// Limite mensal de apenas 1 consulta cobrável
	_, key := createClienteComChave(t, client, 1, true)

	// 1. Checagem /existe não consome cota
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/processos/"+cnjValido+"/existe").
		AssertOK().
		AssertHeader("X-Cota-Usada", "0").
		AssertJSONPath("existe", true)

	// 2. Número inválido em rota cobrável retorna 422 e NÃO debita cota
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/processos/12345").
		AssertStatus(http.StatusUnprocessableEntity).
		AssertHeader("X-Cota-Usada", "0").
		AssertJSONPath("erro.codigo", "numero_invalido")

	// 3. Primeira consulta válida consome 1/1 da cota
	client.WithHeader("X-API-Key", key).
		PostJSON("/v1/processos/consultar", map[string]any{
			"numero_processo": cnjValido,
			"modo":            "completo",
		}).
		AssertOK().
		AssertHeader("X-Cota-Limite", "1").
		AssertHeader("X-Cota-Usada", "1").
		AssertHeader("X-Cota-Restante", "0").
		AssertJSONPath("ok", true).
		AssertJSONPath("processo.tribunal", "TRF1").
		AssertJSONPath("processo.numero", cnjValido)

	// 4. Segunda consulta cobrável estoura a cota -> 402
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/processos/"+cnjValido).
		AssertStatus(http.StatusPaymentRequired).
		AssertHeader("X-Cota-Restante", "0").
		AssertJSONPath("erro.codigo", "cota_esgotada")

	// 5. /v1/conta confirma consumo = 1, restante = 0
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("usado_no_mes", 1).
		AssertJSONPath("restante", 0)
}

func TestOABEndpoints(t *testing.T) {
	comunicaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"count": 1,
			"items": []map[string]any{
				{
					"id":                    999,
					"data_disponibilizacao": "2026-12-01",
					"tipoComunicacao":       "Intimação",
					"nomeOrgao":             "2ª Vara Cível",
					"numero_processo":       cnjValido,
					"nomeClasse":            "Ação de Cobrança",
					"texto":                 "Fica intimado o advogado.",
					"hash":                  "hashoab999",
				},
			},
		})
	}))
	defer comunicaServer.Close()

	client := tests.New(t)
	services.From(client.Context()).Comunica.SetBaseURL(comunicaServer.URL)
	_, key := createClienteComChave(t, client, 10, true)

	// UF inválida -> 422
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/oab/XX/12345/processos").
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("erro.codigo", "uf_invalida")

	// Processos por OAB -> 200
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/oab/SP/123456/processos?dias=30").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("oab", "OAB/SP 123456").
		AssertJSONPath("total", 1)

	// Publicações por OAB -> 200
	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/oab/SP/123456/publicacoes?dias=7&paginas=1").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("total", 1)
}

func TestDatabaseSeederIsIdempotent(t *testing.T) {
	client := tests.New(t)

	client.Seed("database")
	client.Seed("database")

	client.AssertDatabaseHas("users", db.Values{"email": "admin@empresa.com.br", "role": "admin"})
	client.AssertDatabaseHas("users", db.Values{"email": "cliente@empresa.com.br", "role": "cliente"})
	client.AssertDatabaseHas("clientes", db.Values{"email": "cliente@empresa.com.br", "plano": "pro"})

	// A chave demo do seeder deve autenticar no /v1/conta
	client.WithHeader("X-API-Key", "rj_live_demo_desenvolvimento_local_00000001").
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("plano", "pro").
		AssertJSONPath("limite_mensal", 5000)
}
