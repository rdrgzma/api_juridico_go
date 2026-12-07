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
	"app/support/buildinfo"
	"app/tests"
)

func TestVinculoCalculoProcessoRelatorioESincronizacaoViaConsulta(t *testing.T) {
	djMovsCount := 1
	djServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		movs := []map[string]any{
			{"nome": "Juntada de Petição Inicial", "dataHora": "2026-12-01T10:00:00.000Z"},
		}
		if djMovsCount >= 2 {
			movs = append(movs, map[string]any{
				"nome":     "Conclusos para Despacho",
				"dataHora": "2026-12-05T14:30:00.000Z",
			})
		}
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
							"movimentos":      movs,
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

	cli, userCli, apiKey := createPortalUserComPerfil(t, client, "adv-calc-proc@escritorio.com.br", "segredo123", models.PerfilAmbos, 500)
	cli.CadastrosJuridicosHabilitado = true
	cli.CalculadoraHabilitada = true
	cli.RelatoriosHabilitados = true
	cli.LimiteRelatoriosMes = 10
	if err := model.Save(client.Context(), &cli); err != nil {
		t.Fatal(err)
	}

	proc := models.ProcessoJuridico{
		ClienteID: cli.ID,
		NumeroCNJ: cnjValido,
		Tribunal:  "TRF1",
		Titulo:    "Ação de Cobrança",
		Fase:      "conhecimento",
	}
	if err := model.Create(client.Context(), &proc); err != nil {
		t.Fatal(err)
	}

	// 1. Consulta padrão na API (POST /v1/processos/consultar) deve atualizar automaticamente as movimentações da carteira
	client.WithHeader("X-API-Key", apiKey).
		PostJSON("/v1/processos/consultar", map[string]any{
			"numero":      cnjValido,
			"publicacoes": false,
			"modo":        "completo",
		}).
		AssertOK().
		AssertJSONPath("ok", true)

	movs1, err := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		Get(client.Context())
	if err != nil || len(movs1) != 1 {
		t.Fatalf("esperava 1 movimentação sincronizada via consulta API, obteve %d (err=%v)", len(movs1), err)
	}

	// 2. Consulta rápida (modo=rapido -> DataJud direto) no processo após nova movimentação no DataJud
	djMovsCount = 2
	asCli := client.ActingAs(&userCli)
	asCli.PostJSON(fmt.Sprintf("/portal/processos/%d/sincronizar?modo=rapido", proc.ID), map[string]any{}).
		AssertOK().
		AssertInertia("Portal/ProcessoDetalhe")

	movs2, err := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		Get(client.Context())
	if err != nil || len(movs2) != 2 {
		t.Fatalf("esperava 2 movimentações após consulta rápida DataJud, obteve %d (err=%v)", len(movs2), err)
	}

	// 3. Emissão de laudo/cálculo vinculado ao processo cria CalculoSalvo atrelado e registra movimentação 'calculo'
	emitRes := asCli.PostJSON("/calculadora/emitir-laudo", map[string]any{
		"nome":                 "Dr. Carlos Souza",
		"email":                "carlos@escritorio.com.br",
		"whatsapp":             "11999998888",
		"processo_juridico_id": proc.ID,
		"dados_calculo": map[string]any{
			"numero_processo":  cnjValido,
			"data_atualizacao": "2026-01-15",
			"indexador_codigo": "TJSP",
			"juros_mora": map[string]any{
				"tipo":              "TAXA_LEGAL",
				"percentual_mensal": "1.0",
				"modo":              "SIMPLES",
			},
			"parcelas": []map[string]any{
				{
					"numero_item":     1,
					"descricao":       "Principal Condenação",
					"tipo":            "DEBITO",
					"data_vencimento": "2024-01-10",
					"valor_original":  "10000.00",
				},
			},
		},
	}).AssertOK().AssertJSONPath("ok", true)

	var emitBody struct {
		OK   bool   `json:"ok"`
		UUID string `json:"uuid"`
	}
	if err := json.Unmarshal([]byte(emitRes.Body), &emitBody); err != nil || emitBody.UUID == "" {
		t.Fatalf("falha ao ler uuid do laudo emitido: %s", emitRes.Body)
	}

	calcRow, err := model.Query[models.CalculoSalvo]().WhereEq("uuid", emitBody.UUID).First(client.Context())
	if err != nil || calcRow.ProcessoJuridicoID == nil || *calcRow.ProcessoJuridicoID != proc.ID {
		t.Fatalf("esperava calculo vinculado ao processo %d, obteve %+v (err=%v)", proc.ID, calcRow.ProcessoJuridicoID, err)
	}

	movsCalc, err := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		WhereEq("tipo", "calculo").
		Get(client.Context())
	if err != nil || len(movsCalc) != 1 {
		t.Fatalf("esperava 1 movimentação de cálculo registrada no processo, obteve %d (err=%v)", len(movsCalc), err)
	}

	// 4. Relatório incluindo cálculos vincula as memórias de cálculo ao snapshot JSON e ao PDF
	incluirPubs := false
	incluirCalcs := true
	relRecord, snap, err := actions.GerarRelatorioProcessos(client.Context(), cli, actions.GerarRelatorioInput{
		Titulo:             "Relatório Completo c/ Cálculos",
		Numeros:            []string{cnjValido},
		Modo:               "completo",
		IncluirPublicacoes: &incluirPubs,
		IncluirCalculos:    &incluirCalcs,
		Origem:             "web",
	})
	if err != nil {
		t.Fatalf("erro ao gerar relatório com cálculos: %v", err)
	}
	if snap.TotalCalculos != 1 || len(snap.Itens) != 1 || len(snap.Itens[0].Calculos) != 1 {
		t.Fatalf("esperava 1 cálculo incluído no relatório, obteve total_calculos=%d item=%+v", snap.TotalCalculos, snap.Itens)
	}

	pdfRes := asCli.Get("/portal/relatorios/" + relRecord.UUID + "/pdf").AssertOK()
	if !strings.HasPrefix(pdfRes.Body, "%PDF-1.4") {
		t.Fatalf("PDF gerado com cálculos não começou com %%PDF-1.4")
	}

	// 5. Detalhe do processo exibe os cálculos vinculados
	asCli.Get(fmt.Sprintf("/portal/processos/%d", proc.ID)).
		AssertOK().
		AssertInertia("Portal/ProcessoDetalhe")
}

func TestSaudeExibeVersaoBuildInfo(t *testing.T) {
	client := tests.New(t)
	ver := buildinfo.Current().Versao

	res := client.GetJSON("/saude").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("versao", ver)
	if got := res.Header.Get("X-API-Version"); got != ver {
		t.Fatalf("esperava header X-API-Version=%q em /saude, obteve %q", ver, got)
	}

	_, _, apiKey := createPortalUserComPerfil(t, client, "check-api-ver@escritorio.com.br", "segredo123", models.PerfilAPI, 100)
	contaRes := client.WithHeader("X-API-Key", apiKey).
		GetJSON("/v1/conta").
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("versao_api", ver)
	if got := contaRes.Header.Get("X-API-Version"); got != ver {
		t.Fatalf("esperava header X-API-Version=%q em /v1/conta, obteve %q", ver, got)
	}
}
