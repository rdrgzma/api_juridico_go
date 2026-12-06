package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createPortalUser(t *testing.T, client *laraveltest.Client, email, password string, ativo bool) (models.Cliente, models.User) {
	t.Helper()

	cliente := client.Create(factories.Cliente, func(c *models.Cliente) {
		c.Email = email
		c.Ativo = ativo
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
		u.Ativo = ativo
		u.ClienteID = &cliente.ID
	})

	return cliente, user
}

func TestPortalRedirectsGuestsToLogin(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/portal",
		"/portal/meu-plano",
		"/portal/chaves",
		"/portal/usos",
		"/portal/calculos",
		"/portal/documentacao",
	} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestWebLoginLogoutAndSuspendedClientCheck(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")

	_, activeUser := createPortalUser(t, client, "ativo@escritorio.com", "segredo123", true)
	createPortalUser(t, client, "suspenso@escritorio.com", "segredo123", false)

	// Senha incorreta -> erro de validação em email
	client.Post("/login", url.Values{
		"email":    {activeUser.Email},
		"password": {"senha-errada"},
	}).AssertInvalid("email")

	// Conta suspensa -> bloqueada
	client.Post("/login", url.Values{
		"email":    {"suspenso@escritorio.com"},
		"password": {"segredo123"},
	}).AssertInvalid("email")

	// Login válido -> redireciona ao portal e registra auditoria
	client.Post("/login", url.Values{
		"email":    {activeUser.Email},
		"password": {"segredo123"},
	}).AssertRedirect("/portal")

	client.AssertDatabaseHas("eventos", db.Values{
		"user_email": activeUser.Email,
		"acao":       "login",
	})

	// Usuário autenticado acessa /portal com sucesso
	client.Get("/portal").
		AssertOK().
		AssertInertia("Portal/Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("cliente").Has("stats").Has("consumo14Dias")
		})

	// Logout encerra sessão
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/portal").AssertRedirect("/login")
}

func TestPortalChavesSelfServiceEIsolamentoTenant(t *testing.T) {
	client := tests.New(t)

	clienteA, userA := createPortalUser(t, client, "a@escritorio.com", "senha123", true)
	_, userB := createPortalUser(t, client, "b@escritorio.com", "senha123", true)

	// Cliente A gera nova chave no portal (webtest segue o redirect automaticamente e entrega o flash uma única vez)
	asA := client.ActingAs(&userA)
	page := asA.Post("/portal/chaves", url.Values{"nome": {"Integração ERP"}}).
		AssertRedirect("/portal/chaves").
		AssertInertia("Portal/Chaves")

	novaChave := page.Prop[string]("flash.novaChave")
	if !strings.HasPrefix(novaChave, "rj_live_") {
		t.Fatalf("esperava chave flash iniciando com rj_live_, obteve %q", novaChave)
	}

	// Em uma recarga subsequente, a chave plana não é mais exibida
	asA.Get("/portal/chaves").AssertOK().AssertProp("flash.novaChave", nil)

	// A chave recém-emitida deve autenticar imediatamente na API v1
	client.WithHeader("X-API-Key", novaChave).
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("cliente", clienteA.Nome)

	chaveA, err := model.Query[models.Chave]().WhereEq("cliente_id", clienteA.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Cliente B tenta revogar chave do Cliente A -> 404 (isolamento estrito)
	client.ActingAs(&userB).
		Delete(fmt.Sprintf("/portal/chaves/%d", chaveA.ID)).
		AssertStatus(http.StatusNotFound)

	// Chave de A continua ativa
	client.WithHeader("X-API-Key", novaChave).GetJSON("/v1/conta").AssertOK()

	// Cliente A revoga sua própria chave
	client.ActingAs(&userA).
		Delete(fmt.Sprintf("/portal/chaves/%d", chaveA.ID)).
		AssertRedirect("/portal/chaves")

	// Chave revogada agora retorna 401 na API
	client.WithHeader("X-API-Key", novaChave).
		GetJSON("/v1/conta").
		AssertStatus(http.StatusUnauthorized)
}

func TestPortalCalculosUsosEDocumentacao(t *testing.T) {
	client := tests.New(t)

	clienteA, userA := createPortalUser(t, client, "calc-a@escritorio.com", "senha123", true)
	clienteB, userB := createPortalUser(t, client, "calc-b@escritorio.com", "senha123", true)
	clienteA.Perfil = models.PerfilAmbos
	clienteA.CalculadoraHabilitada = true
	clienteB.Perfil = models.PerfilAmbos
	clienteB.CalculadoraHabilitada = true
	_ = model.Save(client.Context(), &clienteA)
	_ = model.Save(client.Context(), &clienteB)

	// Cliente A autenticado emite um laudo na calculadora -> vincula automaticamente cliente_id
	client.ActingAs(&userA).PostJSON("/calculadora/emitir-laudo", map[string]any{
		"nome":     userA.Name,
		"email":    userA.Email,
		"whatsapp": "(11) 99999-1111",
		"dados_calculo": map[string]any{
			"numero_processo":  cnjValido,
			"data_atualizacao": "2026-01-15",
			"indexador_codigo": "TJSP",
			"juros_mora": map[string]any{
				"tipo":                "TAXA_LEGAL",
				"percentual_mensal":   "1.0",
				"modo":                "SIMPLES",
				"aplicar_prorata_die": true,
			},
			"parcelas": []map[string]any{
				{
					"numero_item":     1,
					"descricao":       "Parcela Portal",
					"tipo":            "DEBITO",
					"data_vencimento": "2024-01-15",
					"valor_original":  "2500.00",
				},
			},
		},
	}).AssertOK()

	calcA, err := model.Query[models.CalculoSalvo]().WhereEq("cliente_id", clienteA.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Cliente A vê o cálculo no portal e aciona "Atualizar para Hoje" (1-Click)
	client.ActingAs(&userA).Get("/portal/calculos").AssertOK().AssertInertia("Portal/Calculos")

	client.ActingAs(&userA).
		Post(fmt.Sprintf("/portal/calculos/%d/atualizar", calcA.ID), nil).
		AssertRedirect("/portal/calculos")

	totalCalcA, err := model.Query[models.CalculoSalvo]().WhereEq("cliente_id", clienteA.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if totalCalcA != 2 {
		t.Fatalf("esperava 2 cálculos após 1-Click Update, obteve %d", totalCalcA)
	}

	// Cliente B tenta atualizar cálculo do Cliente A -> 404
	client.ActingAs(&userB).
		Post(fmt.Sprintf("/portal/calculos/%d/atualizar", calcA.ID), nil).
		AssertStatus(http.StatusNotFound)

	// Páginas de uso e documentação renderizam corretamente
	client.ActingAs(&userA).Get("/portal/usos").AssertOK().AssertInertia("Portal/Usos")
	client.ActingAs(&userA).Get("/portal/usos?somente_cobrados=1").AssertOK().AssertInertia("Portal/Usos")
	client.ActingAs(&userA).Get("/portal/documentacao").AssertOK().AssertInertia("Portal/Documentacao")
}

func TestControleAcessoWebVsAPIEAdminLiberado(t *testing.T) {
	client := tests.New(t)

	cliAPI, userAPI := createPortalUser(t, client, "somente-api@escritorio.com", "senha123", true)
	cliAPI.Perfil = models.PerfilAPI
	cliAPI.RelatoriosHabilitados = false
	_ = model.Save(client.Context(), &cliAPI)

	// Cliente Somente API acessa área API normalmente, mas recebe 403 na Área Web e módulos extras não liberados
	client.ActingAs(&userAPI).Get("/portal/chaves").AssertOK()
	client.ActingAs(&userAPI).Get("/portal/usos").AssertOK()
	client.ActingAs(&userAPI).Get("/portal/documentacao").AssertOK()
	client.ActingAs(&userAPI).Get("/portal/web").AssertStatus(http.StatusForbidden)
	client.ActingAs(&userAPI).Get("/portal/calculadora").AssertStatus(http.StatusForbidden)
	client.ActingAs(&userAPI).Get("/portal/calculos").AssertStatus(http.StatusForbidden)
	client.ActingAs(&userAPI).Get("/portal/relatorios").AssertStatus(http.StatusForbidden)
	client.ActingAs(&userAPI).Get("/portal/agenda").AssertStatus(http.StatusForbidden)

	// Quando o Admin libera explicitamente Relatórios ou Calculadora para o cliente API, as rotas passam a funcionar
	cliAPI.RelatoriosHabilitados = true
	cliAPI.CalculadoraHabilitada = true
	_ = model.Save(client.Context(), &cliAPI)
	client.ActingAs(&userAPI).Get("/portal/relatorios").AssertOK().AssertInertia("Portal/Relatorios")
	client.ActingAs(&userAPI).Get("/portal/calculadora").AssertOK().AssertInertia("Public/Calculadora")
	client.ActingAs(&userAPI).Get("/portal/calculos").AssertOK().AssertInertia("Portal/Calculos")
	// Área Web continua bloqueada pois o perfil é Somente API
	client.ActingAs(&userAPI).Get("/portal/web").AssertStatus(http.StatusForbidden)
}
