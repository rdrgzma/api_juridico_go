package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services"
	"app/tests"
)

func TestAdminGerenciaFluxosKanbanEAPIAutomacaoUsaEtapaCustomizada(t *testing.T) {
	client := tests.New(t)
	admin := createAdminUser(t, client, "admin-kanban@empresa.com.br", "admin123")
	asAdmin := client.ActingAs(&admin)

	// 1. Acessa /admin/leads (carrega etapas padrão)
	asAdmin.Get("/admin/leads").
		AssertOK().
		AssertInertia("Admin/Leads")

	// 2. Cria nova etapa customizada no Kanban
	asAdmin.PostJSON("/admin/leads/etapas", map[string]any{
		"nome":  "Proposta Enviada",
		"slug":  "proposta_enviada",
		"cor":   "purple",
		"ordem": 3,
	}).AssertOK()

	etapa, err := model.Query[models.CRMEtapa]().WhereEq("slug", "proposta_enviada").First(client.Context())
	if err != nil {
		t.Fatalf("etapa customizada não encontrada: %v", err)
	}

	// 3. API de automação CRM lista a nova etapa e cria lead direto nela
	token, _, err := actions.GerarTokenCRM(client.Context(), "Kanban n8n")
	if err != nil {
		t.Fatal(err)
	}

	client.WithHeader("X-CRM-Token", token).
		GetJSON("/v1/crm/etapas").
		AssertOK().
		AssertSee("proposta_enviada")

	client.WithHeader("X-CRM-Token", token).
		PostJSON("/v1/crm/leads", map[string]any{
			"nome":        "Lead Kanban Custom",
			"email":       "kanban@escritorio.com.br",
			"status_lead": "proposta_enviada",
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("lead.status_lead", "proposta_enviada")

	// 4. Admin renomeia etapa
	asAdmin.PutJSON(fmt.Sprintf("/admin/leads/etapas/%d", etapa.ID), map[string]any{
		"nome":  "Proposta Comercial",
		"cor":   "indigo",
		"ordem": 3,
	}).AssertOK()

	etapaEditada, err := model.Find[models.CRMEtapa](client.Context(), etapa.ID)
	if err != nil || etapaEditada.Nome != "Proposta Comercial" {
		t.Fatalf("etapa não foi renomeada: %+v err=%v", etapaEditada, err)
	}

	// 5. Admin remove etapa -> lead deve ser movido automaticamente para outra etapa ativa
	asAdmin.Delete(fmt.Sprintf("/admin/leads/etapas/%d", etapa.ID)).AssertOK()

	leadMovido, err := model.Query[models.CalculoSalvo]().WhereEq("lead_email", "kanban@escritorio.com.br").First(client.Context())
	if err != nil {
		t.Fatalf("lead desapareceu após remover etapa: %v", err)
	}
	if leadMovido.StatusLead == "proposta_enviada" {
		t.Fatalf("esperava lead migrado para outra etapa ativa, ainda está em %q", leadMovido.StatusLead)
	}
}

func TestRelatoriosProcessosPlanosCotaPDFJSONEAgendador(t *testing.T) {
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
							"classe":          map[string]any{"nome": "Procedimento Comum Cível"},
							"orgaoJulgador":   map[string]any{"nome": "1ª Vara Federal"},
							"dataAjuizamento": "2018-05-10T10:00:00.000Z",
							"movimentos": []map[string]any{
								{"nome": "Juntada de Petição", "dataHora": "2026-12-01T10:00:00.000Z"},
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
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer comunicaServer.Close()

	client := tests.New(t)
	svcs := services.From(client.Context())
	svcs.DataJud.SetBaseURL(djServer.URL)
	svcs.Comunica.SetBaseURL(comunicaServer.URL)

	admin := createAdminUser(t, client, "admin-rel@empresa.com.br", "admin123")
	cli, userCli, apiKey := createPortalUserComPerfil(t, client, "cli-rel@empresa.com.br", "segredo123", models.PerfilAmbos, 500)

	// 1. Inicialmente relatórios estão desabilitados (plano básico) -> 403
	client.WithHeader("X-API-Key", apiKey).
		PostJSON("/v1/relatorios/processos", map[string]any{
			"numeros": []string{cnjValido},
		}).
		AssertStatus(http.StatusForbidden).
		AssertJSONPath("erro.codigo", "relatorios_nao_habilitados")

	// 2. Admin habilita relatórios no plano básico (limite 2/mês) e aplica aos clientes
	if err := actions.EnsureDefaultPlanos(client.Context()); err != nil {
		t.Fatal(err)
	}
	planoBasico, err := model.Query[models.PlanoConfig]().WhereEq("slug", "basico").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PutJSON(fmt.Sprintf("/admin/planos/%d", planoBasico.ID), map[string]any{
		"nome":                           "Básico com Relatórios",
		"perfil_padrao":                  "ambos",
		"valor_mensal_centavos":          24900,
		"limite_mensal":                  1000,
		"limite_por_minuto":              60,
		"inclui_relatorios":              true,
		"limite_relatorios_mes":          2,
		"periodicidade_relatorio_padrao": "diario",
		"ordem":                          1,
		"ativo":                          true,
		"aplicar_aos_clientes":           true,
	}).AssertOK()

	// 3. Cliente configura periodicidade diária e processos monitorados pelo Portal
	asCli := client.ActingAs(&userCli)
	asCli.Get("/portal/relatorios").
		AssertOK().
		AssertInertia("Portal/Relatorios")

	asCli.PutJSON("/portal/relatorios/configuracao", map[string]any{
		"periodicidade":   "diario",
		"horario":         "07:30",
		"processos_texto": cnjValido,
	}).AssertOK()

	// 4. API gera o 1º relatório (JSON) e exporta PDF
	genRes := client.WithHeader("X-API-Key", apiKey).
		PostJSON("/v1/relatorios/processos", map[string]any{
			"titulo":  "Relatório Executivo API",
			"numeros": []string{cnjValido},
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("ok", true).
		AssertJSONPath("cota.usados_mes", 1).
		AssertJSONPath("relatorio.total_encontrados", 1)

	var genBody struct {
		UUID string `json:"uuid"`
	}
	if err := json.Unmarshal([]byte(genRes.Body), &genBody); err != nil || genBody.UUID == "" {
		t.Fatalf("falha ao decodificar uuid do relatório: %s", genRes.Body)
	}

	// PDF via API e via Portal
	pdfAPI := client.WithHeader("X-API-Key", apiKey).
		Get("/v1/relatorios/" + genBody.UUID + "/pdf").
		AssertOK()
	if !strings.HasPrefix(pdfAPI.Body, "%PDF-1.4") {
		t.Fatalf("PDF via API não possui cabeçalho %%PDF-1.4")
	}

	pdfPortal := asCli.Get("/portal/relatorios/" + genBody.UUID + "/pdf").AssertOK()
	if !strings.HasPrefix(pdfPortal.Body, "%PDF-1.4") {
		t.Fatalf("PDF via Portal não possui cabeçalho %%PDF-1.4")
	}

	asCli.GetJSON("/portal/relatorios/" + genBody.UUID + "/json").
		AssertOK().
		AssertJSONPath("ok", true)

	// 5. Agendador automático: limpa ultimo_gerado_em para simular virada do dia e executa -> gera o 2º relatório
	cliAtual, err := model.Find[models.Cliente](client.Context(), cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	cliAtual.RelatorioUltimoGeradoEm = nil
	if err := model.Save(client.Context(), &cliAtual); err != nil {
		t.Fatal(err)
	}

	gerados, _, errs := actions.ExecutarRelatoriosAgendados(client.Context())
	if gerados != 1 || len(errs) > 0 {
		t.Fatalf("esperava 1 relatório agendado gerado, obteve gerados=%d errs=%v", gerados, errs)
	}

	// 6. 3º relatório no mesmo mês excede limite (2/2) -> 402
	client.WithHeader("X-API-Key", apiKey).
		PostJSON("/v1/relatorios/processos", map[string]any{
			"numeros": []string{cnjValido},
		}).
		AssertStatus(http.StatusPaymentRequired).
		AssertJSONPath("erro.codigo", "limite_relatorios_atingido")
}
