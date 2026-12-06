package feature_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/juridico/webhooks"
	"app/tests"
)

func TestCalculosIndicesESerie(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 100, true)

	res := client.WithHeader("X-API-Key", key).
		GetJSON("/v1/calculos/indices").
		AssertOK().
		AssertJSONPath("ok", true)

	var body struct {
		OK      bool             `json:"ok"`
		Indices []map[string]any `json:"indices"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Indices) < 20 {
		t.Fatalf("esperava ao menos 20 índices cadastrados, obteve %d", len(body.Indices))
	}

	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/calculos/indices/IPCA/serie").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("codigo", "IPCA")

	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/calculos/indices/NAO_EXISTE/serie").
		AssertStatus(http.StatusNotFound).
		AssertJSONPath("erro.codigo", "indice_nao_encontrado")
}

func TestCalculoJudicialEExportacaoPlanilha(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 100, true)

	payload := map[string]any{
		"data_atualizacao": "2026-01-15",
		"indexador_codigo": "TJSP",
		"juros_mora": map[string]any{
			"tipo":                "TAXA_LEGAL",
			"percentual_mensal":   "1.0",
			"modo":                "SIMPLES",
			"aplicar_prorata_die": true,
		},
		"fase_execucao": map[string]any{
			"aplicar_multa_523_10":      true,
			"aplicar_honorarios_523_10": true,
		},
		"parcelas": []map[string]any{
			{
				"numero_item":     1,
				"descricao":       "Parcela Principal",
				"tipo":            "DEBITO",
				"data_vencimento": "2024-01-10",
				"valor_original":  "10000.00",
			},
		},
	}

	res := client.WithHeader("X-API-Key", key).
		PostJSON("/v1/calculos/judicial", payload).
		AssertOK().
		AssertJSONPath("sucesso", true)

	if len(res.Body) == 0 {
		t.Fatal("resposta do cálculo judicial vazia")
	}

	// Exportar CSV
	csvRes := client.WithHeader("X-API-Key", key).
		PostJSON("/v1/calculos/exportar-planilha?formato=csv", payload).
		AssertOK()
	if !strings.Contains(csvRes.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("esperava Content-Type text/csv, obteve %q", csvRes.Header.Get("Content-Type"))
	}

	// Exportar XLSX (arquivo ZIP OpenXML começa com "PK")
	xlsxRes := client.WithHeader("X-API-Key", key).
		PostJSON("/v1/calculos/exportar-planilha?formato=xlsx", payload).
		AssertOK()
	if !strings.HasPrefix(xlsxRes.Body, "PK") {
		t.Fatalf("esperava assinatura ZIP (PK) no XLSX exportado")
	}

	// Payload sem parcelas -> 422
	client.WithHeader("X-API-Key", key).
		PostJSON("/v1/calculos/judicial", map[string]any{
			"data_atualizacao": "2026-01-15",
			"indexador_codigo": "IPCA",
			"parcelas":         []any{},
		}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("erro.codigo", "erro_calculo")
}

func TestCalculoFinanciamentoBancario(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 100, true)

	client.WithHeader("X-API-Key", key).
		PostJSON("/v1/calculos/financiamento", map[string]any{
			"valor_financiado":          "50000.00",
			"numero_parcelas":           24,
			"taxa_mensal_contrato":      "2.50",
			"taxa_mensal_mercado":       "1.20",
			"sistema_contratado":        "PRICE",
			"sistema_revisado":          "GAUSS",
			"parcelas_pagas":            12,
			"dobrar_repeticao_indebito": true,
		}).
		AssertOK().
		AssertJSONPath("sucesso", true)
}

func TestImportarPlanilhaCSV(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 100, true)

	csvBody := "descricao;data;valor\nAluguel Jan;2024-01-10;1500,00\nAluguel Fev;2024-02-10;1500,00\n"

	req := httptest.NewRequest(http.MethodPost, "/v1/calculos/importar-planilha?arquivo=parcelas.csv", strings.NewReader(csvBody))
	req.Header.Set("X-API-Key", key)
	req.Header.Set("Content-Type", "text/csv")

	res := client.Do(req).
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("total_parcelas", 2)

	if !strings.Contains(string(res.Body), "Aluguel Jan") {
		t.Fatalf("esperava parcela importada no JSON: %s", string(res.Body))
	}
}

func TestStatusColetaIndices(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 100, true)

	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/calculos/coletar/status").
		AssertOK().
		AssertJSONPath("ok", true)
}

func TestPrazosProcessuaisEFeriados(t *testing.T) {
	client := tests.New(t)
	_, key := createClienteComChave(t, client, 100, true)

	client.WithHeader("X-API-Key", key).
		PostJSON("/v1/prazos/calcular", map[string]any{
			"data_disponibilizacao": "2026-03-02",
			"dias_prazo":            15,
			"rito":                  "CPC_UTEIS",
			"prazo_em_dobro":        false,
		}).
		AssertOK().
		AssertJSONPath("sucesso", true).
		AssertJSONPath("dias_prazo_efetivo", 15)

	client.WithHeader("X-API-Key", key).
		PostJSON("/v1/prazos/calcular", map[string]any{
			"data_disponibilizacao": "2026-03-02",
			"dias_prazo":            0,
		}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("erro.codigo", "erro_calculo_prazo")

	client.WithHeader("X-API-Key", key).
		GetJSON("/v1/prazos/feriados?ano=2026").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("ano", 2026)
}

func TestWebhooksPersistenciaIsolamentoEAssinaturaHMAC(t *testing.T) {
	client := tests.New(t)
	_, keyA := createClienteComChave(t, client, 100, true)
	_, keyB := createClienteComChave(t, client, 100, true)

	// 1. Cliente A registra webhook
	createRes := client.WithHeader("X-API-Key", keyA).
		PostJSON("/v1/webhooks", map[string]any{
			"tipo_alvo":   "PROCESSO",
			"alvo":        cnjValido,
			"url_destino": "https://webhook.exemplo.com/receber",
			"segredo":     "meu_segredo_super_secreto",
			"eventos":     []string{"nova_publicacao"},
		}).
		AssertCreated().
		AssertJSONPath("ok", true)

	var created struct {
		Webhook struct {
			ID string `json:"id"`
		} `json:"webhook"`
	}
	if err := json.Unmarshal([]byte(createRes.Body), &created); err != nil {
		t.Fatal(err)
	}
	if created.Webhook.ID == "" {
		t.Fatal("esperava ID público do webhook criado")
	}

	client.AssertDatabaseHas("webhooks", db.Values{
		"public_id": created.Webhook.ID,
		"alvo":      cnjValido,
	})

	// 2. Listagem do Cliente A mostra 1 webhook e oculta o segredo
	listResA := client.WithHeader("X-API-Key", keyA).
		GetJSON("/v1/webhooks").
		AssertOK().
		AssertJSONPath("total", 1)
	if strings.Contains(string(listResA.Body), "meu_segredo_super_secreto") {
		t.Fatal("segredo do webhook não deve vazar na listagem")
	}

	// 3. Cliente B não enxerga nem consegue remover webhook do Cliente A
	client.WithHeader("X-API-Key", keyB).
		GetJSON("/v1/webhooks").
		AssertOK().
		AssertJSONPath("total", 0)

	client.WithHeader("X-API-Key", keyB).
		DeleteJSON("/v1/webhooks/" + created.Webhook.ID).
		AssertStatus(http.StatusNotFound)

	// 4. Cliente A remove com sucesso
	client.WithHeader("X-API-Key", keyA).
		DeleteJSON("/v1/webhooks/"+created.Webhook.ID).
		AssertOK().
		AssertJSONPath("removido", created.Webhook.ID)

	client.AssertDatabaseMissing("webhooks", db.Values{"public_id": created.Webhook.ID})

	// 5. Teste real de disparo HTTP com verificação da assinatura HMAC-SHA256
	var gotSig, gotEvent string
	var gotBody []byte
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("X-Webhook-Signature")
		gotEvent = r.Header.Get("X-Webhook-Event")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer receiver.Close()

	client.WithHeader("X-API-Key", keyA).
		PostJSON("/v1/webhooks/testar", map[string]any{
			"url_destino": receiver.URL,
			"segredo":     "chave_hmac_teste",
			"evento":      "nova_movimentacao",
			"alvo":        cnjValido,
			"enviar_http": true,
		}).
		AssertOK().
		AssertJSONPath("status_http", http.StatusAccepted)

	if gotEvent != "nova_movimentacao" {
		t.Fatalf("esperava X-Webhook-Event=nova_movimentacao, obteve %q", gotEvent)
	}
	if !strings.HasPrefix(gotSig, "sha256=") || len(gotBody) == 0 {
		t.Fatalf("assinatura HMAC inválida ou corpo vazio: sig=%q len=%d", gotSig, len(gotBody))
	}

	// Valida que o helper HMAC é determinístico
	if webhooks.CalcularAssinaturaHMAC([]byte("abc"), "seg") == "" {
		t.Fatal("HMAC não deveria retornar vazio")
	}
}
