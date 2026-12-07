package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/juridico/apikey"
	"app/models"
	"app/services"
	"app/tests"
)

func TestAdminGerenciaPlanosETransferenciaEmLoteEIndividual(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-planos@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	// 1. Acessa /admin/planos (auto-semeia basico, pro, enterprise)
	asAdmin.Get("/admin/planos").
		AssertOK().
		AssertInertia("Admin/Planos")

	// 2. Cria novo plano customizado
	asAdmin.PostJSON("/admin/planos", map[string]any{
		"nome":                  "Escritório Web",
		"slug":                  "escritorio_web",
		"descricao":             "Plano dedicado para clientes Web",
		"perfil_padrao":         "web",
		"valor_mensal_centavos": 29900,
		"limite_mensal":         3000,
		"limite_por_minuto":     90,
		"ordem":                 4,
		"ativo":                 true,
	}).AssertOK()

	novoPlano, err := model.Query[models.PlanoConfig]().WhereEq("slug", "escritorio_web").First(client.Context())
	if err != nil {
		t.Fatalf("plano customizado não encontrado: %v", err)
	}
	if novoPlano.PerfilPadrao != models.PerfilWeb || novoPlano.LimiteMensal != 3000 {
		t.Fatalf("dados inesperados no plano criado: %+v", novoPlano)
	}

	// 3. Cria cliente no plano básico e transfere individualmente para escritorio_web
	cli, _ := createClienteComChave(t, client, 1000, true)

	asAdmin.PostJSON(fmt.Sprintf("/admin/clientes/%d/transferir-plano", cli.ID), map[string]any{
		"plano_slug":          "escritorio_web",
		"sincronizar_limites": true,
		"sincronizar_perfil":  true,
	}).AssertOK()

	cliAtualizado, err := model.Find[models.Cliente](client.Context(), cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cliAtualizado.Plano != "escritorio_web" || cliAtualizado.Perfil != models.PerfilWeb || cliAtualizado.LimiteMensal != 3000 {
		t.Fatalf("transferência individual falhou: %+v", cliAtualizado)
	}

	// 4. Tenta excluir plano com cliente vinculado -> deve permanecer no banco
	asAdmin.Delete(fmt.Sprintf("/admin/planos/%d", novoPlano.ID)).AssertOK()
	if _, err := model.Find[models.PlanoConfig](client.Context(), novoPlano.ID); err != nil {
		t.Fatalf("plano com clientes vinculados não deveria ter sido excluído: %v", err)
	}

	// 5. Transfere todos os clientes de escritorio_web em lote para pro
	planoPro, err := model.Query[models.PlanoConfig]().WhereEq("slug", "pro").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	asAdmin.PostJSON(fmt.Sprintf("/admin/planos/%d/transferir", novoPlano.ID), map[string]any{
		"destino_plano_id":    planoPro.ID,
		"sincronizar_limites": true,
		"sincronizar_perfil":  true,
	}).AssertOK()

	cliDepoisLote, err := model.Find[models.Cliente](client.Context(), cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cliDepoisLote.Plano != models.PlanoPro || cliDepoisLote.LimiteMensal != 5000 || cliDepoisLote.Perfil != models.PerfilAmbos {
		t.Fatalf("transferência em lote falhou: %+v", cliDepoisLote)
	}

	// 6. Agora vazio, o plano customizado pode ser excluído
	asAdmin.Delete(fmt.Sprintf("/admin/planos/%d", novoPlano.ID)).AssertOK()
	_, err = model.Find[models.PlanoConfig](client.Context(), novoPlano.ID)
	if !db.IsNotFound(err) {
		t.Fatalf("esperava plano excluído, obteve err=%v", err)
	}
}

func TestAdminCRMCadastroManualEdicaoExportacaoEExclusao(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-crm@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	// 1. Cadastra lead manual no CRM
	asAdmin.PostJSON("/admin/leads", map[string]any{
		"nome":            "Dr. Carlos Mendes",
		"email":           "carlos.mendes@adv.br",
		"whatsapp":        "11988887777",
		"oab":             "OAB/SP 445566",
		"origem":          "whatsapp",
		"status_lead":     "novo",
		"tags":            "vip,web",
		"observacoes_crm": "Interessado no plano Web",
	}).AssertOK()

	lead, err := model.Query[models.CalculoSalvo]().WhereEq("lead_email", "carlos.mendes@adv.br").First(client.Context())
	if err != nil {
		t.Fatalf("lead manual não encontrado: %v", err)
	}
	if lead.Origem != "whatsapp" || lead.StatusLead != models.StatusLeadNovo {
		t.Fatalf("lead com campos inesperados: origem=%q status=%q", lead.Origem, lead.StatusLead)
	}

	// 2. Edita status e observações
	asAdmin.PutJSON(fmt.Sprintf("/admin/leads/%d", lead.ID), map[string]any{
		"status_lead":     "qualificado",
		"observacoes_crm": "Reunião agendada para amanhã",
	}).AssertOK()

	// 3. Exporta CSV
	csvRes := asAdmin.Get("/admin/leads/exportar?status=qualificado").AssertOK()
	if !strings.Contains(csvRes.Body, "carlos.mendes@adv.br") {
		t.Fatalf("CSV exportado não contém o lead qualificado: %s", csvRes.Body)
	}

	// 4. Converte escolhendo plano pro e perfil web
	asAdmin.PostJSON(fmt.Sprintf("/admin/leads/%d/converter", lead.ID), map[string]any{
		"plano":  "pro",
		"perfil": "web",
	}).AssertOK()

	cli, err := model.Query[models.Cliente]().WhereEq("email", "carlos.mendes@adv.br").First(client.Context())
	if err != nil {
		t.Fatalf("cliente convertido não encontrado: %v", err)
	}
	if cli.Plano != models.PlanoPro || cli.Perfil != models.PerfilWeb {
		t.Fatalf("conversão não aplicou plano/perfil: plano=%s perfil=%s", cli.Plano, cli.Perfil)
	}

	// 5. Exclui o registro do CRM
	asAdmin.Delete(fmt.Sprintf("/admin/leads/%d", lead.ID)).AssertOK()
	_, err = model.Find[models.CalculoSalvo](client.Context(), lead.ID)
	if !db.IsNotFound(err) {
		t.Fatalf("esperava lead excluído, obteve err=%v", err)
	}
}

func TestAPIAutomacoesCRMAutenticacaoELeadsLifecycle(t *testing.T) {
	client := tests.New(t)

	// 1. Sem token -> 401
	client.GetJSON("/v1/crm/leads").
		AssertStatus(http.StatusUnauthorized)

	// 2. Chave de cliente comum (rj_live_*) NÃO pode acessar /v1/crm/* -> 403
	_, clientKey := createClienteComChave(t, client, 100, true)
	client.WithHeader("X-API-Key", clientKey).
		GetJSON("/v1/crm/leads").
		AssertStatus(http.StatusForbidden).
		AssertJSONPath("erro.codigo", "token_crm_invalido")

	// 3. Gera token dedicado rj_crm_*
	crmToken, tokenRecord, err := actions.GerarTokenCRM(client.Context(), "n8n Produção")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(crmToken, "rj_crm_") {
		t.Fatalf("prefixo de token CRM inválido: %s", crmToken)
	}

	// 4. POST /v1/crm/leads cria lead
	createdRes := client.WithHeader("X-CRM-Token", crmToken).
		PostJSON("/v1/crm/leads", map[string]any{
			"nome":             "Dra. Fernanda Lima",
			"email":            "fernanda@limaadv.com.br",
			"whatsapp":         "21999990000",
			"oab":              "OAB/RJ 98765",
			"origem":           "automacao",
			"tags":             "n8n,meta-ads",
			"observacoes_crm":  "Entrou pelo formulário do site",
			"deduplicar_email": true,
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("ok", true).
		AssertJSONPath("criado", true)

	_ = createdRes

	lead, err := model.Query[models.CalculoSalvo]().WhereEq("lead_email", "fernanda@limaadv.com.br").First(client.Context())
	if err != nil {
		t.Fatalf("lead da API CRM não salvo: %v", err)
	}

	// 5. POST /v1/crm/leads com deduplicar_email=true atualiza sem duplicar (200 OK, criado=false)
	client.WithHeader("X-CRM-Token", crmToken).
		PostJSON("/v1/crm/leads", map[string]any{
			"nome":             "Dra. Fernanda Lima",
			"email":            "fernanda@limaadv.com.br",
			"observacoes_crm":  "Respondeu no WhatsApp",
			"deduplicar_email": true,
		}).
		AssertOK().
		AssertJSONPath("criado", false)

	// 6. GET /v1/crm/leads e GET /v1/crm/planos
	client.WithHeader("X-CRM-Token", crmToken).
		GetJSON("/v1/crm/leads?origem=automacao").
		AssertOK().
		AssertJSONPath("total", 1)

	client.WithHeader("X-CRM-Token", crmToken).
		GetJSON("/v1/crm/planos").
		AssertOK().
		AssertJSONPath("ok", true)

	// 7. PATCH /v1/crm/leads/{id}
	client.WithHeader("X-CRM-Token", crmToken).
		PatchJSON(fmt.Sprintf("/v1/crm/leads/%d", lead.ID), map[string]any{
			"status_lead": "qualificado",
			"tags":        "n8n,quente",
		}).
		AssertOK().
		AssertJSONPath("lead.status_lead", "qualificado")

	// 8. POST /v1/crm/leads/{id}/converter
	client.WithHeader("X-CRM-Token", crmToken).
		PostJSON(fmt.Sprintf("/v1/crm/leads/%d/converter", lead.ID), map[string]any{
			"plano":  "pro",
			"perfil": "ambos",
		}).
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("cliente.plano", "pro").
		AssertJSONPath("cliente.perfil", "ambos").
		AssertJSONPath("cliente.calculadora_habilitada", true).
		AssertJSONPath("cliente.cadastros_juridicos_habilitado", true)

	// 9. DELETE /v1/crm/leads/{id}
	client.WithHeader("X-CRM-Token", crmToken).
		DeleteJSON(fmt.Sprintf("/v1/crm/leads/%d", lead.ID)).
		AssertOK().
		AssertJSONPath("ok", true)

	// 10. Admin revoga token -> próxima chamada falha com 403
	admin := createAdminUser(t, client, "admin-revoga-crm@empresa.com.br", "admin123")
	client.ActingAs(&admin).
		Delete(fmt.Sprintf("/admin/leads/tokens/%d", tokenRecord.ID)).
		AssertOK()

	client.WithHeader("X-CRM-Token", crmToken).
		GetJSON("/v1/crm/leads").
		AssertStatus(http.StatusForbidden)
}

func TestSincronizacaoPerfilLimitesRecursosDePlanosERateLimitDinamico(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-sync-planos@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	if err := actions.EnsureDefaultPlanos(client.Context()); err != nil {
		t.Fatal(err)
	}
	planoPro, err := model.Query[models.PlanoConfig]().WhereEq("slug", "pro").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// 1. Cliente criado no plano pro com perfil 'api' e flags antigas desabilitadas
	cli, userCli, apiKey := createPortalUserComPerfil(t, client, "drift-pro@escritorio.com.br", "segredo123", models.PerfilAPI, 100)
	cli.Plano = "pro"
	cli.LimitePorMinuto = 1
	cli.CalculadoraHabilitada = false
	cli.CadastrosJuridicosHabilitado = false
	if err := model.Save(client.Context(), &cli); err != nil {
		t.Fatal(err)
	}

	// Antes da sincronização, cliente com perfil 'api' e sem flags recebe 403 no Portal Web e Calculadora
	client.ActingAs(&userCli).Get("/portal/web").AssertStatus(http.StatusForbidden)
	client.ActingAs(&userCli).Get("/portal/calculadora").AssertStatus(http.StatusForbidden)

	// Rate limit inicial (1 req/min): 1ª passa, 2ª é bloqueada
	svcs := services.From(client.Context())
	id1 := &apikey.Identidade{ClienteID: cli.ID, NomeCliente: cli.Nome, LimitePorMinuto: 1}
	if !svcs.APIKeys.VerificarLimiteTaxa(id1) {
		t.Fatal("1ª requisição dentro do limite de 1 req/min deveria passar")
	}
	if svcs.APIKeys.VerificarLimiteTaxa(id1) {
		t.Fatal("2ª requisição excedendo 1 req/min deveria ser bloqueada")
	}

	// 2. Admin edita o plano Pro e aplica valores, limites, recursos E perfil_padrao='ambos' aos clientes do plano
	asAdmin.PutJSON(fmt.Sprintf("/admin/planos/%d", planoPro.ID), map[string]any{
		"nome":                           "Pro Atualizado",
		"perfil_padrao":                  "ambos",
		"valor_mensal_centavos":          49900,
		"limite_mensal":                  5000,
		"limite_por_minuto":              120,
		"inclui_relatorios":              true,
		"limite_relatorios_mes":          0,
		"periodicidade_relatorio_padrao": "diario",
		"inclui_equipe_whitelabel":       true,
		"inclui_agenda":                  true,
		"inclui_cadastros_juridicos":     true,
		"inclui_ged":                     true,
		"inclui_faturamento_cliente":     true,
		"inclui_calculadora":             true,
		"inclui_mni":                     true,
		"inclui_alertas":                 true,
		"ordem":                          2,
		"ativo":                          true,
		"aplicar_aos_clientes":           true,
		"aplicar_perfil_aos_clientes":    true,
	}).AssertOK()

	cliSync, err := model.Find[models.Cliente](client.Context(), cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cliSync.Perfil != models.PerfilAmbos || cliSync.LimitePorMinuto != 120 || !cliSync.CalculadoraHabilitada || !cliSync.GedHabilitado || !cliSync.MNIHabilitado || !cliSync.AlertasHabilitados {
		t.Fatalf("cliente não sincronizou com plano Pro: %+v", cliSync)
	}

	// Agora cliente acessa Web, Calculadora e API normalmente; novo rate limit (120/min) passa na hora
	client.ActingAs(&userCli).Get("/portal/web").AssertOK()
	client.ActingAs(&userCli).Get("/portal/calculadora").AssertOK()
	client.ActingAs(&userCli).Get("/portal/credenciais-tribunais").AssertOK()
	client.ActingAs(&userCli).Get("/portal/alertas").AssertOK()
	id2 := &apikey.Identidade{ClienteID: cliSync.ID, NomeCliente: cliSync.Nome, LimitePorMinuto: cliSync.LimitePorMinuto}
	if !svcs.APIKeys.VerificarLimiteTaxa(id2) {
		t.Fatal("após aumentar limite_por_minuto para 120, nova verificação deveria passar imediatamente")
	}

	// Com limite_relatorios_mes == 0 e relatorios_habilitados == true, geração deve respeitar cota 0 e retornar 402
	client.WithHeader("X-API-Key", apiKey).
		PostJSON("/v1/relatorios/processos", map[string]any{
			"numeros": []string{cnjValido},
		}).
		AssertStatus(http.StatusPaymentRequired).
		AssertJSONPath("erro.codigo", "limite_relatorios_atingido")

	// 3. Se admin desativar o cliente via PUT /admin/clientes/{id}, o user vinculado também é desativado
	asAdmin.PutJSON(fmt.Sprintf("/admin/clientes/%d", cli.ID), map[string]any{
		"nome":              cliSync.Nome,
		"email":             cliSync.Email,
		"plano":             "pro",
		"perfil":            "ambos",
		"limite_mensal":     5000,
		"limite_por_minuto": 120,
		"ativo":             false,
	}).AssertOK()

	userAtualizado, err := model.Find[models.User](client.Context(), userCli.ID)
	if err != nil || userAtualizado.Ativo {
		t.Fatalf("esperava users.ativo=false após desativar cliente, obteve ativo=%v err=%v", userAtualizado.Ativo, err)
	}
}
