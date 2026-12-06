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

func createAdminUser(t *testing.T, client *laraveltest.Client, email, password string) models.User {
	t.Helper()

	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}

	return client.Create(factories.User.State(factories.Admin), func(u *models.User) {
		u.Email = email
		u.Password = hashed
	})
}

func TestAdminAuthorizationBoundaries(t *testing.T) {
	client := tests.New(t)

	// Visitante -> redireciona para /login
	client.Get("/admin").AssertRedirect("/login")
	client.Get("/admin/clientes").AssertRedirect("/login")

	// Cliente autenticado não-admin -> 403 Forbidden
	_, clienteUser := createPortalUser(t, client, "nao-admin@escritorio.com", "senha123", true)
	for _, path := range []string{
		"/admin",
		"/admin/clientes",
		"/admin/chaves",
		"/admin/leads",
		"/admin/usos",
		"/admin/eventos",
		"/admin/admins",
	} {
		client.ActingAs(&clienteUser).Get(path).AssertStatus(http.StatusForbidden)
	}
}

func TestAdminLoginDashboardAndClientesCRUD(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-teste@empresa.com.br", "admin123")

	// Login de admin redireciona para /admin
	client.Post("/login", url.Values{
		"email":    {admin.Email},
		"password": {"admin123"},
	}).AssertRedirect("/admin").AssertInertia("Admin/Dashboard").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Has("stats").Has("topClientes").Has("consumo14Dias").Has("eventosRecentes")
	})

	// Criar cliente com senha de portal
	client.Post("/admin/clientes", url.Values{
		"nome":                  {"Escritório Alfa"},
		"email":                 {"alfa@escritorio.com"},
		"empresa":               {"Alfa Advogados"},
		"plano":                 {"pro"},
		"valor_mensal_centavos": {"49900"},
		"limite_mensal":         {"5000"},
		"limite_por_minuto":     {"120"},
		"ativo":                 {"true"},
		"senha_portal":          {"portal123"},
	}).AssertRedirect("/admin/clientes").AssertInertia("Admin/Clientes")

	cliente, err := model.Query[models.Cliente]().WhereEq("email", "alfa@escritorio.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Novo cliente consegue fazer login no portal em outro navegador
	client.NewBrowser().Post("/login", url.Values{
		"email":    {"alfa@escritorio.com"},
		"password": {"portal123"},
	}).AssertRedirect("/portal")

	// Atualizar cliente
	client.Put(fmt.Sprintf("/admin/clientes/%d", cliente.ID), url.Values{
		"nome":                  {"Escritório Alfa Premium"},
		"email":                 {"alfa@escritorio.com"},
		"empresa":               {"Alfa Advogados S/S"},
		"plano":                 {"enterprise"},
		"valor_mensal_centavos": {"99900"},
		"limite_mensal":         {"20000"},
		"limite_por_minuto":     {"300"},
		"ativo":                 {"true"},
	}).AssertRedirect("/admin/clientes")

	client.AssertDatabaseHas("clientes", db.Values{
		"id":    cliente.ID,
		"plano": "enterprise",
	})

	// Emitir e revogar chave globalmente via admin
	chavePage := client.Post("/admin/chaves", url.Values{
		"cliente_id": {fmt.Sprintf("%d", cliente.ID)},
		"nome":       {"Chave Admin"},
	}).AssertRedirect("/admin/chaves").AssertInertia("Admin/Chaves")

	novaChave := chavePage.Prop[string]("flash.novaChave")
	if !strings.HasPrefix(novaChave, "rj_live_") {
		t.Fatalf("esperava chave rj_live_, obteve %q", novaChave)
	}

	client.WithHeader("X-API-Key", novaChave).GetJSON("/v1/conta").AssertOK()

	chave, err := model.Query[models.Chave]().WhereEq("cliente_id", cliente.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Delete(fmt.Sprintf("/admin/chaves/%d", chave.ID)).AssertRedirect("/admin/chaves")
	client.WithHeader("X-API-Key", novaChave).GetJSON("/v1/conta").AssertStatus(http.StatusUnauthorized)

	// Excluir cliente
	client.Delete(fmt.Sprintf("/admin/clientes/%d", cliente.ID)).AssertRedirect("/admin/clientes")
	client.AssertDatabaseMissing("clientes", db.Values{"id": cliente.ID})
}

func TestAdminCRMLeadsAndOneClickConvertToCliente(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "crm@empresa.com.br", "admin123")

	// Visitante emite laudo público (Lead Magnet)
	client.NewBrowser().PostJSON("/calculadora/emitir-laudo", map[string]any{
		"nome":     "Dr. Carlos Mendes",
		"email":    "carlos.lead@adv.br",
		"whatsapp": "(31) 99999-8888",
		"oab":      "OAB/MG 98765",
		"dados_calculo": map[string]any{
			"numero_processo":  cnjValido,
			"data_atualizacao": "2026-01-15",
			"indexador_codigo": "TJMG",
			"juros_mora": map[string]any{
				"tipo":                "TAXA_LEGAL",
				"percentual_mensal":   "1.0",
				"modo":                "SIMPLES",
				"aplicar_prorata_die": true,
			},
			"parcelas": []map[string]any{
				{
					"numero_item":     1,
					"descricao":       "Condenação Principal",
					"tipo":            "DEBITO",
					"data_vencimento": "2024-03-10",
					"valor_original":  "15000.00",
				},
			},
		},
	}).AssertOK()

	calc, err := model.Query[models.CalculoSalvo]().WhereEq("lead_email", "carlos.lead@adv.br").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	asAdmin := client.ActingAs(&admin)

	// Admin visualiza funil CRM e atualiza status para qualificado
	asAdmin.Get("/admin/leads").AssertOK().AssertInertia("Admin/Leads")
	asAdmin.Get("/admin/calculos-salvos").AssertOK().AssertInertia("Admin/Leads")

	asAdmin.Put(fmt.Sprintf("/admin/leads/%d", calc.ID), url.Values{
		"status_lead":     {"qualificado"},
		"observacoes_crm": {"Interessado no plano Pro"},
	}).AssertRedirect("/admin/leads")

	client.AssertDatabaseHas("calculos_salvos", db.Values{
		"id":          calc.ID,
		"status_lead": "qualificado",
	})

	// Conversão em 1 Clique -> cria Cliente, User de Portal, Chave API e vincula o laudo
	convPage := asAdmin.Post(fmt.Sprintf("/admin/leads/%d/converter", calc.ID), nil).
		AssertRedirect("/admin/leads").
		AssertInertia("Admin/Leads")

	chaveOnboarding := convPage.Prop[string]("flash.novaChave")
	if !strings.HasPrefix(chaveOnboarding, "rj_live_") {
		t.Fatalf("esperava chave rj_live_ de onboarding, obteve %q", chaveOnboarding)
	}

	client.AssertDatabaseHas("clientes", db.Values{"email": "carlos.lead@adv.br", "ativo": true})
	client.AssertDatabaseHas("users", db.Values{"email": "carlos.lead@adv.br", "role": "cliente"})
	client.AssertDatabaseHas("calculos_salvos", db.Values{"id": calc.ID, "status_lead": "convertido"})

	// Chave de onboarding já autentica imediatamente na API
	client.WithHeader("X-API-Key", chaveOnboarding).
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("cliente", "Dr. Carlos Mendes")
}

func TestAdminUsersUsosEEventos(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "master@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	asAdmin.Get("/admin/usos").AssertOK().AssertInertia("Admin/Usos")
	asAdmin.Get("/admin/eventos").AssertOK().AssertInertia("Admin/Eventos")
	asAdmin.Get("/admin/admins").AssertOK().AssertInertia("Admin/Admins")

	// Criar segundo admin
	asAdmin.Post("/admin/admins", url.Values{
		"name":     {"Operador Dois"},
		"email":    {"operador2@empresa.com.br"},
		"password": {"segredo123"},
	}).AssertRedirect("/admin/admins")

	op2, err := model.Query[models.User]().WhereEq("email", "operador2@empresa.com.br").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Alternar status do segundo admin
	asAdmin.Patch(fmt.Sprintf("/admin/admins/%d", op2.ID), nil).AssertRedirect("/admin/admins")
	client.AssertDatabaseHas("users", db.Values{"id": op2.ID, "ativo": false})

	// Não pode desativar a si mesmo
	asAdmin.Patch(fmt.Sprintf("/admin/admins/%d", admin.ID), nil).AssertRedirect("/admin/admins")
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "ativo": true})
}
