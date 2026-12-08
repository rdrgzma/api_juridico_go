package feature_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/juridico/domain"
	"app/juridico/orquestrador"
	"app/models"
	"app/services"
	"app/tests"
)

func TestResilienciaFilaCNJSnapshotOrdemInversaRetryAfterEMetricas(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svcs := services.From(ctx)
	persist := orquestrador.NovaSQLitePersistencia()

	cnjA := "5002430-32.2026.8.21.0141"
	digA := "50024303220268210141"
	cnjB := "5009988-11.2025.8.21.0001"
	digB := "50099881120258210001"
	cnjC := "5001111-22.2025.8.21.0001"
	digC := "50011112220258210001"

	// 1. Proteção de snapshot contra gravação fora de ordem e resposta parcial
	t1 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 8, 10, 5, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 8, 10, 10, 0, 0, time.UTC)

	procRicoT2 := &domain.Processo{
		Numero:                          cnjA,
		NumeroDigitos:                   digA,
		Tribunal:                        "TJRS",
		DataUltimaMovimentacao:          "2026-08-07",
		DataUltimaMovimentacaoFormatada: "07/08/2026",
		Movimentacoes: []domain.Movimentacao{
			{DataFormatada: "07/08/2026", Descricao: "Conclusos para despacho"},
			{DataFormatada: "06/08/2026", Descricao: "Juntada de petição"},
		},
		Publicacoes: []domain.Publicacao{
			{ID: "pub-1", DataFormatada: "07/08/2026", TipoComunicacao: "Intimação", Texto: "Publicação preservada"},
		},
		Fontes: []string{"datajud", "comunica"},
	}
	if err := persist.SalvarSnapshotComColeta(ctx, procRicoT2, true, t2); err != nil {
		t.Fatal(err)
	}

	// Gravação fora de ordem (T1 < T2) deve ser rejeitada
	procAntigoT1 := &domain.Processo{
		Numero:                 cnjA,
		NumeroDigitos:          digA,
		Tribunal:               "TJRS",
		DataUltimaMovimentacao: "2026-08-01",
		Movimentacoes:          []domain.Movimentacao{{DataFormatada: "01/08/2026", Descricao: "Ato antigo"}},
	}
	_ = persist.SalvarSnapshotComColeta(ctx, procAntigoT1, true, t1)

	snapAfterReverse, atualAfterReverse, _, okSnap := persist.ObterSnapshot(ctx, digA)
	if !okSnap || len(snapAfterReverse.Movimentacoes) != 2 || !atualAfterReverse.UTC().Equal(t2) {
		t.Fatalf("snapshot foi sobrescrito fora de ordem: movs=%d atual=%v", len(snapAfterReverse.Movimentacoes), atualAfterReverse)
	}

	// Resposta parcial (T3 > T2, sem publicações DJEN) deve preservar publicação existente
	procSemPubT3 := &domain.Processo{
		Numero:                 cnjA,
		NumeroDigitos:          digA,
		Tribunal:               "TJRS",
		DataUltimaMovimentacao: "2026-08-08",
		Movimentacoes: []domain.Movimentacao{
			{DataFormatada: "08/08/2026", Descricao: "Despacho proferido"},
			{DataFormatada: "07/08/2026", Descricao: "Conclusos para despacho"},
		},
		Fontes: []string{"datajud"},
	}
	_ = persist.SalvarSnapshotComColeta(ctx, procSemPubT3, true, t3)
	snapPreservado, _, _, _ := persist.ObterSnapshot(ctx, digA)
	if len(snapPreservado.Publicacoes) != 1 {
		t.Fatalf("esperava preservação da publicação DJEN existente na atualização parcial, obteve %d", len(snapPreservado.Publicacoes))
	}

	// 2. HTTP 429 com Retry-After + repetição do mesmo item na fila
	dj429 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "240")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"status":429}`))
	}))
	defer dj429.Close()
	svcs.DataJud.SetBaseURL(dj429.URL)

	ini429 := time.Now()
	_, err429 := svcs.DataJud.ConsultarProcesso(ctx, cnjB)
	if err429 == nil || time.Since(ini429) > 3*time.Second {
		t.Fatalf("esperava falha rápida respeitando Retry-After acima do prazo, dur=%v err=%v", time.Since(ini429), err429)
	}

	// Repetição do mesmo item mantém unicidade e respeita Retry-After (240s)
	_ = persist.EnfileirarRetryComEspera(ctx, digB, cnjB, "TJRS", "429", 240)
	_ = persist.EnfileirarRetryComEspera(ctx, digB, cnjB, "TJRS", "429 repetido", 240)

	type cntRow struct {
		Total int `db:"total"`
	}
	rowsRep, _ := db.Select[cntRow](ctx, `SELECT COUNT(*) AS total FROM fila_sincronizacao_cnj WHERE numero_digitos = ?`, digB)
	if len(rowsRep) == 0 || rowsRep[0].Total != 1 {
		t.Fatalf("esperava exatamente 1 item na fila após repetição, obteve %+v", rowsRep)
	}

	// 3. Lote com falha parcial de item (A encontrado, B ausente com 0 tentativas -> reagendado, C ausente com 2 tentativas -> erro/removido)
	nowPast := time.Now().UTC().Add(-2 * time.Minute)
	_, _ = db.Exec(ctx, `INSERT INTO fila_sincronizacao_cnj (numero_digitos, numero_formatado, tribunal, tentativas, proxima_tentativa_em, ultimo_erro, criado_em, atualizado_em) VALUES (?, ?, 'TJRS', 0, ?, 'timeout', ?, ?)`, digA, cnjA, nowPast, nowPast, nowPast)
	_, _ = db.Exec(ctx, `UPDATE fila_sincronizacao_cnj SET proxima_tentativa_em = ? WHERE numero_digitos = ?`, nowPast, digB)
	_, _ = db.Exec(ctx, `INSERT INTO fila_sincronizacao_cnj (numero_digitos, numero_formatado, tribunal, tentativas, proxima_tentativa_em, ultimo_erro, criado_em, atualizado_em) VALUES (?, ?, 'TJRS', 2, ?, 'ausente', ?, ?)`, digC, cnjC, nowPast, nowPast, nowPast)

	djLote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"total": map[string]any{"value": 1},
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"numeroProcesso": digA,
							"tribunal":       "TJRS",
							"movimentos": []map[string]any{
								{"nome": "Sentença proferida", "dataHora": "2026-12-08T12:00:00.000Z"},
							},
						},
					},
				},
			},
		})
	}))
	defer djLote.Close()
	svcs.DataJud.SetBaseURL(djLote.URL)

	resFila := actions.ProcessarFilaSincronizacaoCNJComMetricas(ctx, 50, "teste")
	if resFila.ItensProcessados != 3 || resFila.ItensConcluidos != 1 || resFila.ItensReagendados != 1 || resFila.ItensComErro != 1 {
		t.Fatalf("métricas inesperadas da fila: %+v", resFila)
	}

	// Confirma que digA e digC saíram da fila, enquanto digB permaneceu reagendado
	rowsFinal, _ := db.Select[cntRow](ctx, `SELECT COUNT(*) AS total FROM fila_sincronizacao_cnj`)
	if len(rowsFinal) == 0 || rowsFinal[0].Total != 1 {
		t.Fatalf("esperava apenas 1 item restante (digB) na fila, obteve %+v", rowsFinal)
	}

	// 4. Exposição no Admin Dashboard (métricas agregadas sem PII)
	admin := createAdminUser(t, client, "admin-fila@juridicosaas.com.br", "segredo123")
	adminPage := client.ActingAs(&admin).
		Get("/admin").
		AssertOK().
		AssertInertia("Admin/Dashboard").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Has("filaCNJMetricas")
		})
	if !strings.Contains(adminPage.Body, `"itens_concluidos":1`) || !strings.Contains(adminPage.Body, `"pendentes_restantes":1`) {
		t.Fatalf("métricas da fila ausentes no Admin Dashboard: %s", adminPage.Body)
	}
}

func TestMNISingleflightPorEscritorioECredencial(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svcs := services.From(ctx)
	svcs.MNI.SetInsecureSkipVerifyForTests(true)

	var soapCalls atomic.Int32
	mniSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		soapCalls.Add(1)
		time.Sleep(120 * time.Millisecond)
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <ns2:consultarProcessoResponse xmlns:ns2="http://www.cnj.jus.br/servico-intercomunicacao-2.2.2/">
      <sucesso>true</sucesso>
      <processo>
        <dadosBasicos numero="50024303220268210141" classeProcessual="7"/>
      </processo>
    </ns2:consultarProcessoResponse>
  </soap:Body>
</soap:Envelope>`))
	}))
	defer mniSrv.Close()

	cliA, _, _ := createPortalUserComPerfil(t, client, "mni-sf-a@escritorio.com.br", "segredo123", models.PerfilAmbos, 50)
	cliA.MNIHabilitado = true
	_ = model.Save(ctx, &cliA)
	credA := models.CredencialTribunal{
		ClienteID:        cliA.ID,
		Tribunal:         "TJRS",
		Sistema:          "eproc",
		ModoAutenticacao: models.ModoMNIAutenticacaoSenha,
		IDConsultante:    "RS00001",
		EndpointWSDL:     mniSrv.URL,
		Ativo:            true,
	}
	if err := model.Create(ctx, &credA); err != nil {
		t.Fatal(err)
	}

	// 5 chamadas simultâneas do mesmo escritório consolidam em 1 chamada SOAP externa
	var wg sync.WaitGroup
	wg.Add(5)
	for i := 0; i < 5; i++ {
		go func() {
			defer wg.Done()
			_, _, _, _ = actions.ConsultarProcessoPriorizandoMNIRastreado(ctx, cliA.ID, "5002430-32.2026.8.21.0141", false, "completo")
		}()
	}
	wg.Wait()

	if soapCalls.Load() != 1 {
		t.Fatalf("esperava consolidação para 1 chamada SOAP MNI no mesmo escritório, obteve %d", soapCalls.Load())
	}

	// Outro escritório com sua própria credencial NÃO compartilha o flight/credencial
	cliB, _, _ := createPortalUserComPerfil(t, client, "mni-sf-b@escritorio.com.br", "segredo123", models.PerfilAmbos, 50)
	cliB.MNIHabilitado = true
	_ = model.Save(ctx, &cliB)
	credB := models.CredencialTribunal{
		ClienteID:        cliB.ID,
		Tribunal:         "TJRS",
		Sistema:          "eproc",
		ModoAutenticacao: models.ModoMNIAutenticacaoSenha,
		IDConsultante:    "RS00002",
		EndpointWSDL:     mniSrv.URL,
		Ativo:            true,
	}
	_ = model.Create(ctx, &credB)

	_, _, _, _ = actions.ConsultarProcessoPriorizandoMNIRastreado(ctx, cliB.ID, "5002430-32.2026.8.21.0141", false, "completo")
	if soapCalls.Load() != 2 {
		t.Fatalf("esperava chamada isolada para o escritório B (total 2), obteve %d", soapCalls.Load())
	}
	_ = context.Background()
}
