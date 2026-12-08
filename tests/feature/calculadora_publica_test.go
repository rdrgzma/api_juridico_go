package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/qrcode"
	"app/tests"
)

func TestCalculadoraPublicaCalcularEImportar(t *testing.T) {
	client := tests.New(t)

	client.Get("/calculadora").
		AssertOK().
		AssertInertia("Public/Calculadora")

	payload := map[string]any{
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
				"descricao":       "Dano Material",
				"tipo":            "DEBITO",
				"data_vencimento": "2024-02-10",
				"valor_original":  "5000.00",
			},
		},
	}

	client.PostJSON("/calculadora/calcular", payload).
		AssertOK().
		AssertJSONPath("sucesso", true)

	client.PostJSON("/calculadora/importar-planilha", map[string]any{
		"texto": "descricao;data;valor\nAluguel 01;2024-01-10;1200,00\nAluguel 02;2024-02-10;1200,00\n",
	}).
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("total_parcelas", 2)

	client.PostJSON("/calculadora/importar-planilha", map[string]any{}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("ok", false)
}

func TestAutoFillCNJNaCalculadoraPublica(t *testing.T) {
	djServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"tribunal":        "TRF1",
							"grau":            "G1",
							"classe":          map[string]any{"nome": "Ação Ordinária"},
							"valorCausa":      42000.00,
							"dataAjuizamento": "20230510100000",
							"partes": []map[string]any{
								{"nome": "EMPRESA ALFA LTDA", "polo": "ATIVO"},
								{"nome": "UNIAO FEDERAL", "polo": "PASSIVO"},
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

	client.PostJSON("/calculadora/identificar-processo", map[string]any{
		"numero_processo": cnjValido,
	}).
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("tribunal", "TRF1").
		AssertJSONPath("indexador_sugerido", "JF_GERAL").
		AssertJSONPath("valor_sugerido", 42000)

	client.PostJSON("/calculadora/identificar-processo", map[string]any{
		"numero_processo": "0000000-00.2024.8.26.0100",
	}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("ok", false)
}

func TestEmitirImprimirExportarEValidarLaudoCertificado(t *testing.T) {
	client := tests.New(t)

	dadosCalculo := map[string]any{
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
				"descricao":       "Indenização Principal",
				"tipo":            "DEBITO",
				"data_vencimento": "2024-01-15",
				"valor_original":  "10000.00",
			},
		},
	}

	// Lead incompleto -> 422
	client.PostJSON("/calculadora/emitir-laudo", map[string]any{
		"nome":          "",
		"email":         "invalido",
		"whatsapp":      "",
		"dados_calculo": dadosCalculo,
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Emissão válida
	res := client.PostJSON("/calculadora/emitir-laudo", map[string]any{
		"nome":          "Dra. Ana Paula",
		"email":         "ana@escritorio.adv.br",
		"whatsapp":      "(11) 98888-7777",
		"oab":           "OAB/SP 123456",
		"dados_calculo": dadosCalculo,
	}).
		AssertOK().
		AssertJSONPath("ok", true)

	var emitido struct {
		OK           bool   `json:"ok"`
		UUID         string `json:"uuid"`
		Hash         string `json:"hash"`
		URLLaudo     string `json:"url_laudo"`
		URLValidacao string `json:"url_validacao"`
	}
	if err := json.Unmarshal([]byte(res.Body), &emitido); err != nil {
		t.Fatal(err)
	}
	if emitido.UUID == "" || len(emitido.Hash) != 64 {
		t.Fatalf("esperava uuid e hash SHA-256 de 64 chars, obteve uuid=%q hash=%q", emitido.UUID, emitido.Hash)
	}
	if emitido.URLLaudo != "/laudo/"+emitido.UUID+"/imprimir" || emitido.URLValidacao != "/validar/"+emitido.UUID {
		t.Fatalf("esperava rotas relativas para evitar mixed-content, obteve url_laudo=%q url_validacao=%q", emitido.URLLaudo, emitido.URLValidacao)
	}

	client.AssertDatabaseHas("calculos_salvos", db.Values{
		"uuid":           emitido.UUID,
		"hash_validacao": emitido.Hash,
		"lead_email":     "ana@escritorio.adv.br",
		"status_lead":    "novo",
	})

	// Página de impressão A4 com QR Code SVG nativo
	client.Get("/laudo/" + emitido.UUID + "/imprimir").
		AssertOK().
		AssertInertia("Public/LaudoImprimir").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("qrCodeDataUri").Has("resultado")
		})

	// Exportar Laudo salvo em XLSX e CSV
	xlsxRes := client.Get("/laudo/" + emitido.UUID + "/exportar?formato=xlsx").AssertOK()
	if !strings.HasPrefix(xlsxRes.Body, "PK") {
		t.Fatal("esperava arquivo XLSX válido na exportação do laudo")
	}
	csvRes := client.Get("/laudo/" + emitido.UUID + "/exportar?formato=csv").AssertOK()
	if !strings.Contains(csvRes.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("esperava text/csv na exportação do laudo, obteve %q", csvRes.Header.Get("Content-Type"))
	}

	// Página pública de validação -> íntegro
	client.Get("/validar/"+emitido.UUID).
		AssertOK().
		AssertInertia("Public/ValidarLaudo").
		AssertProp("valido", true).
		AssertProp("hashValidacao", emitido.Hash)

	// 1-Click Update (AtualizarCalculoParaHoje)
	salvo, err := model.Query[models.CalculoSalvo]().WhereEq("uuid", emitido.UUID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	atualizado, err := actions.AtualizarCalculoParaHoje(client.Context(), &salvo)
	if err != nil {
		t.Fatal(err)
	}
	if atualizado.UUID == salvo.UUID {
		t.Fatal("esperava novo UUID ao atualizar cálculo para hoje")
	}

	// Simula violação de integridade no hash -> valido=false
	_, err = db.Exec(client.Context(), "UPDATE calculos_salvos SET hash_validacao = ? WHERE uuid = ?", strings.Repeat("0", 64), emitido.UUID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/validar/"+emitido.UUID).
		AssertOK().
		AssertInertia("Public/ValidarLaudo").
		AssertProp("valido", false)

	// UUID inexistente -> 404 na impressão, valido=false na validação
	client.Get("/laudo/nao-existe-uuid/imprimir").AssertStatus(http.StatusNotFound)
	client.Get("/validar/nao-existe-uuid").
		AssertOK().
		AssertInertia("Public/ValidarLaudo").
		AssertProp("valido", false)

	// Verifica gerador QR Code SVG Data URI
	uri := qrcode.RenderDataURI("https://exemplo.com/validar/123", 160)
	if !strings.HasPrefix(uri, "data:image/svg+xml;base64,") {
		t.Fatalf("esperava Data URI SVG base64, obteve %q", uri[:30])
	}
}
