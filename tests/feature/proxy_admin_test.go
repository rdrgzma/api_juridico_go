package feature_test

import (
	"strings"
	"testing"

	"app/juridico/network"
	"app/services"
	"app/tests"
)

func TestAdminProxyDataImpulseConfigEReconfiguracaoTempoReal(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-proxy@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	// 1. Acessa /admin/proxy
	asAdmin.Get("/admin/proxy").
		AssertOK().
		AssertInertia("Admin/Proxy")

	// 2. Salva DataImpulse modo rotativo (porta 823, país br)
	asAdmin.PutJSON("/admin/proxy", map[string]any{
		"provedor":       "dataimpulse",
		"ativo":          true,
		"modo":           "rotativo",
		"host":           "gw.dataimpulse.com",
		"porta_rotativa": 823,
		"login":          "meu_login_di",
		"senha":          "s3nh@#especial",
		"pais":           "br",
		"paralelo":       2,
	}).AssertOK()

	svcs := services.From(client.Context())
	lista := svcs.ProxyPool.ObterLista()
	if len(lista) != 1 {
		t.Fatalf("esperava 1 endpoint rotativo no pool, obteve %d (%v)", len(lista), lista)
	}
	if !strings.Contains(lista[0], "meu_login_di__cr.br") || !strings.Contains(lista[0], "@gw.dataimpulse.com:823") {
		t.Fatalf("URL DataImpulse inesperada: %s", lista[0])
	}

	// 3. Atualiza para modo sticky com 4 portas sem reenviar senha (deve manter senha anterior!)
	asAdmin.PutJSON("/admin/proxy", map[string]any{
		"provedor":          "dataimpulse",
		"ativo":             true,
		"modo":              "sticky",
		"host":              "gw.dataimpulse.com",
		"porta_inicial":     10000,
		"quantidade_portas": 4,
		"login":             "meu_login_di",
		"senha":             "",
		"pais":              "br",
		"paralelo":          2,
	}).AssertOK()

	listaSticky := svcs.ProxyPool.ObterLista()
	if len(listaSticky) != 4 {
		t.Fatalf("esperava 4 portas sticky no pool, obteve %d", len(listaSticky))
	}
	if !strings.HasSuffix(listaSticky[0], ":10000") || !strings.HasSuffix(listaSticky[3], ":10003") {
		t.Fatalf("faixa de portas sticky inesperada: %v", listaSticky)
	}

	// 4. Helper MontarLoginDataImpulse preserva __ existente
	if got := network.MontarLoginDataImpulse("abc__cr.us", "br", ""); got != "abc__cr.us" {
		t.Fatalf("esperava preservar __ manual, obteve %s", got)
	}
}
