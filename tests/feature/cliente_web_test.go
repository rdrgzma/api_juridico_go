package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/juridico/apikey"
	"app/models"
	"app/services"
	"app/tests"
)

func createPortalUserComPerfil(
	t *testing.T,
	client *laraveltest.Client,
	email, password string,
	perfil models.PerfilCliente,
	limiteMensal int64,
) (models.Cliente, models.User, string) {
	t.Helper()

	cliente := client.Create(factories.Cliente, func(c *models.Cliente) {
		c.Email = email
		c.Perfil = perfil
		c.LimiteMensal = limiteMensal
		c.Ativo = true
	})

	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User, func(u *models.User) {
		u.Name = cliente.Nome
		u.Email = email
		u.Password = hashed
		u.Role = models.RoleCliente
		u.Ativo = true
		u.ClienteID = &cliente.ID
	})

	plain, prefixo, hashKey, err := apikey.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	chave := models.Chave{
		ClienteID: cliente.ID,
		Nome:      "Chave Perfil Teste",
		Prefixo:   prefixo,
		Hash:      hashKey,
	}
	if err := model.Create(client.Context(), &chave); err != nil {
		t.Fatal(err)
	}

	return cliente, user, plain
}

func TestPerfisAcessoCruzadoWebAPIAmbos(t *testing.T) {
	client := tests.New(t)

	_, userWeb, keyWeb := createPortalUserComPerfil(t, client, "webonly@empresa.com.br", "segredo123", models.PerfilWeb, 100)
	_, userAPI, keyAPI := createPortalUserComPerfil(t, client, "apionly@empresa.com.br", "segredo123", models.PerfilAPI, 100)
	_, userAmbos, keyAmbos := createPortalUserComPerfil(t, client, "ambos@empresa.com.br", "segredo123", models.PerfilAmbos, 100)

	// 1. Cliente Web: acessa toda a Área Web, mas NÃO acessa chaves/documentação nem /v1/*
	asWeb := client.ActingAs(&userWeb)
	asWeb.Get("/portal/web").AssertOK().AssertInertia("Portal/Web/Index")
	asWeb.Get("/portal/web/processos").AssertOK().AssertInertia("Portal/Web/Processos")
	asWeb.Get("/portal/web/oab").AssertOK().AssertInertia("Portal/Web/OAB")
	asWeb.Get("/portal/web/prazos").AssertOK().AssertInertia("Portal/Web/Prazos")
	asWeb.Get("/portal/web/financeiro").AssertOK().AssertInertia("Portal/Web/Financeiro")
	asWeb.Get("/portal/web/webhooks").AssertOK().AssertInertia("Portal/Web/Webhooks")
	asWeb.Get("/portal/chaves").AssertStatus(http.StatusForbidden)
	asWeb.Get("/portal/documentacao").AssertStatus(http.StatusForbidden)

	client.WithHeader("X-API-Key", keyWeb).
		GetJSON("/v1/conta").
		AssertStatus(http.StatusForbidden).
		AssertJSONPath("erro.codigo", "perfil_sem_api")

	// 2. Cliente API: acessa chaves/documentação e /v1/*, mas NÃO acessa /portal/web/*
	asAPI := client.ActingAs(&userAPI)
	asAPI.Get("/portal/chaves").AssertOK().AssertInertia("Portal/Chaves")
	asAPI.Get("/portal/documentacao").AssertOK().AssertInertia("Portal/Documentacao")
	asAPI.Get("/portal/web").AssertStatus(http.StatusForbidden)
	asAPI.PostJSON("/portal/web/prazos/calcular", map[string]any{
		"data_disponibilizacao": "2026-05-04",
		"dias_prazo":            15,
	}).AssertStatus(http.StatusForbidden).
		AssertJSONPath("erro.codigo", "perfil_sem_web")

	client.WithHeader("X-API-Key", keyAPI).
		GetJSON("/v1/conta").
		AssertOK()

	// 3. Cliente Ambos: acessa TUDO (Web + Chaves + API v1)
	asAmbos := client.ActingAs(&userAmbos)
	asAmbos.Get("/portal/web").AssertOK().AssertInertia("Portal/Web/Index")
	asAmbos.Get("/portal/chaves").AssertOK().AssertInertia("Portal/Chaves")
	asAmbos.Get("/portal/documentacao").AssertOK().AssertInertia("Portal/Documentacao")
	client.WithHeader("X-API-Key", keyAmbos).
		GetJSON("/v1/conta").
		AssertOK()
}

func TestLoginClienteWebRedirecionaParaAreaWeb(t *testing.T) {
	client := tests.New(t)
	_, _, _ = createPortalUserComPerfil(t, client, "loginweb@empresa.com.br", "senhaWeb123", models.PerfilWeb, 50)

	client.PostJSON("/login", map[string]any{
		"email":    "loginweb@empresa.com.br",
		"password": "senhaWeb123",
	}).AssertOK().AssertInertia("Portal/Web/Index")
}

func TestAdminGerenciaPerfilDoCliente(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-perfil@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	// Cria cliente com perfil Web
	asAdmin.PostJSON("/admin/clientes", map[string]any{
		"nome":                  "Escritório Perfil Web",
		"email":                 "escritorioweb@empresa.com.br",
		"empresa":               "Web Jur",
		"plano":                 "pro",
		"perfil":                "web",
		"valor_mensal_centavos": 49900,
		"limite_mensal":         2000,
		"limite_por_minuto":     100,
		"ativo":                 true,
		"senha_portal":          "senha1234",
	}).AssertOK()

	cli, err := model.Query[models.Cliente]().WhereEq("email", "escritorioweb@empresa.com.br").First(client.Context())
	if err != nil {
		t.Fatalf("cliente criado não encontrado: %v", err)
	}
	if cli.Perfil != models.PerfilWeb {
		t.Fatalf("esperava perfil web, obteve %q", cli.Perfil)
	}

	// Filtro por perfil no Admin
	asAdmin.Get("/admin/clientes?perfil=web").
		AssertOK().
		AssertInertia("Admin/Clientes")

	// Altera perfil para Ambos via PUT
	asAdmin.PutJSON(fmt.Sprintf("/admin/clientes/%d", cli.ID), map[string]any{
		"nome":                  cli.Nome,
		"email":                 cli.Email,
		"empresa":               cli.Empresa,
		"plano":                 "pro",
		"perfil":                "ambos",
		"valor_mensal_centavos": 59900,
		"limite_mensal":         3000,
		"limite_por_minuto":     120,
		"ativo":                 true,
	}).AssertOK()

	atualizado, err := model.Find[models.Cliente](client.Context(), cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	if atualizado.Perfil != models.PerfilAmbos {
		t.Fatalf("esperava perfil ambos após edição, obteve %q", atualizado.Perfil)
	}
}

func TestAreaWebRecursosECotaMensalUnificada(t *testing.T) {
	djServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"total": map[string]any{"value": 1},
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"numeroProcesso":  "00008323520184013202",
							"tribunal":        "TRF1",
							"grau":            "G1",
							"classe":          map[string]any{"nome": "Procedimento Comum"},
							"orgaoJulgador":   map[string]any{"nome": "1ª Vara Federal"},
							"dataAjuizamento": "2018-05-10T10:00:00.000Z",
							"movimentos": []map[string]any{
								{"nome": "Distribuição", "dataHora": "2018-05-10T10:00:00.000Z"},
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
			"count": 0,
			"items": []any{},
		})
	}))
	defer comunicaServer.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.DataJud.SetBaseURL(djServer.URL)
	svcs.Comunica.SetBaseURL(comunicaServer.URL)

	// Cliente Web com limite mensal de apenas 1 consulta cobrável
	cli, userWeb, _ := createPortalUserComPerfil(t, client, "cotaweb@empresa.com.br", "segredo123", models.PerfilWeb, 1)
	asWeb := client.ActingAs(&userWeb)

	// 1. Recursos gratuitos: validar CNJ, prazo processual, financiamento, série de índice e webhooks
	asWeb.PostJSON("/portal/web/processos/validar-cnj", map[string]any{
		"numero": cnjValido,
	}).AssertOK().
		AssertHeader("X-Cota-Usada", "0").
		AssertJSONPath("valido", true).
		AssertJSONPath("tribunal", "TRF1")

	asWeb.PostJSON("/portal/web/prazos/calcular", map[string]any{
		"data_disponibilizacao": "2026-05-04",
		"dias_prazo":            15,
		"rito":                  "CPC_UTEIS",
	}).AssertOK().
		AssertHeader("X-Cota-Usada", "0").
		AssertJSONPath("sucesso", true)

	asWeb.PostJSON("/portal/web/financeiro/financiamento", map[string]any{
		"sistema_amortizacao":    "GAUSS",
		"valor_financiado":       "50000.00",
		"numero_parcelas":        24,
		"taxa_contratada_mensal": "2.85",
		"taxa_mercado_mensal":    "1.45",
		"restituicao_em_dobro":   true,
	}).AssertOK().
		AssertJSONPath("sucesso", true).
		AssertJSONPath("sistema_amortizacao", "GAUSS")

	asWeb.GetJSON("/portal/web/financeiro/indices/IPCA").
		AssertOK().
		AssertJSONPath("ok", true)

	asWeb.PostJSON("/portal/web/webhooks", map[string]any{
		"tipo_alvo":   "PROCESSO",
		"alvo":        cnjValido,
		"url_destino": "https://exemplo.com.br/webhook",
		"segredo":     "minha-chave",
		"eventos":     []string{"nova_publicacao"},
	}).AssertOK()

	asWeb.PostJSON("/portal/web/webhooks/testar", map[string]any{
		"alvo":        cnjValido,
		"segredo":     "minha-chave",
		"enviar_http": false,
	}).AssertOK().
		AssertJSONPath("ok", true)

	// 2. Primeira consulta cobrável na Área Web consome 1/1 da cota mensal
	asWeb.PostJSON("/portal/web/processos/consultar", map[string]any{
		"numero":      cnjValido,
		"modo":        "completo",
		"publicacoes": true,
	}).AssertOK().
		AssertHeader("X-Cota-Limite", "1").
		AssertHeader("X-Cota-Usada", "1").
		AssertHeader("X-Cota-Restante", "0").
		AssertJSONPath("processo.tribunal", "TRF1").
		AssertJSONPath("rastreabilidade.atualizacao_agendada", false)

	// 3. Segunda consulta cobrável estoura a cota -> 402
	asWeb.PostJSON("/portal/web/processos/consultar", map[string]any{
		"numero": cnjValido,
		"modo":   "rapido",
	}).AssertStatus(http.StatusPaymentRequired).
		AssertHeader("X-Cota-Restante", "0").
		AssertJSONPath("erro.codigo", "cota_esgotada")

	// 4. Confirma que o registro em `usos` foi gravado sem chave_id e com cobrado=true
	usado, err := svcs.APIKeys.ObterConsumoMes(client.Context(), cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	if usado != 1 {
		t.Fatalf("esperava consumo mensal = 1, obteve %d", usado)
	}
}
