package feature_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestResilienciaCNJLoteTermsCacheL2EFilaRetry(t *testing.T) {
	const (
		cnjTJMG1 = "5010754-07.2024.8.13.0625"
		digTJMG1 = "50107540720248130625"
		cnjTJMG2 = "1000254-02.2025.8.13.0079"
		digTJMG2 = "10002540220258130079"
	)

	var (
		modo429    atomic.Bool
		fase2Movs  atomic.Bool
		callsDJ    atomic.Int32
		viuTerms   atomic.Bool
	)

	djServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callsDJ.Add(1)
		bodyBytes, _ := io.ReadAll(r.Body)
		bodyStr := string(bodyBytes)
		if strings.Contains(bodyStr, `"terms"`) {
			viuTerms.Store(true)
		}

		w.Header().Set("Content-Type", "application/json")
		if modo429.Load() {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"type":"es_rejected_execution_exception"},"status":429}`))
			return
		}

		movs1 := []map[string]any{
			{"nome": "Distribuído por sorteio", "dataHora": "2024-06-01T10:00:00.000Z"},
		}
		if fase2Movs.Load() {
			movs1 = append([]map[string]any{
				{"nome": "Conclusos para Sentença", "dataHora": "2026-12-07T11:00:00.000Z"},
			}, movs1...)
		}

		var hits []map[string]any
		if strings.Contains(bodyStr, digTJMG1) {
			hits = append(hits, map[string]any{
				"_source": map[string]any{
					"numeroProcesso": digTJMG1,
					"tribunal":       "TJMG",
					"classe":         map[string]any{"nome": "Procedimento Comum Cível"},
					"orgaoJulgador":  map[string]any{"nome": "1ª Vara Cível"},
					"movimentos":     movs1,
				},
			})
		}
		if strings.Contains(bodyStr, digTJMG2) {
			hits = append(hits, map[string]any{
				"_source": map[string]any{
					"numeroProcesso": digTJMG2,
					"tribunal":       "TJMG",
					"classe":         map[string]any{"nome": "Execução de Título Extrajudicial"},
					"orgaoJulgador":  map[string]any{"nome": "2ª Vara Cível"},
					"movimentos": []map[string]any{
						{"nome": "Citação expedida", "dataHora": "2025-02-15T09:00:00.000Z"},
					},
				},
			})
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{"hits": hits},
		})
	}))
	defer djServer.Close()

	djenVazio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer djenVazio.Close()

	client := tests.New(t)
	ctx := client.Context()
	svcs := services.From(ctx)
	svcs.DataJud.SetBaseURL(djServer.URL)
	svcs.Comunica.SetBaseURL(djenVazio.URL)

	// 1. Consulta em Lote: 2 processos do mesmo tribunal (TJMG) devem disparar APENAS 1 chamada HTTP com `terms`
	callsDJ.Store(0)
	obtidos := svcs.Orquestrador.PreAquecerProcessosLote(ctx, []string{cnjTJMG1, cnjTJMG2})
	if len(obtidos) != 2 {
		t.Fatalf("esperava 2 processos pré-aquecidos no lote, obteve %d", len(obtidos))
	}
	if callsDJ.Load() != 1 || !viuTerms.Load() {
		t.Fatalf("esperava exatamente 1 requisição `terms` em lote ao DataJud, calls=%d viuTerms=%v", callsDJ.Load(), viuTerms.Load())
	}

	// 2. Stale-While-Revalidate (Cache L2 SQLite): limpa cache L1 em memória e simula queda/429 no CNJ
	svcs.Orquestrador.InvalidarCacheProcesso(cnjTJMG1)
	modo429.Store(true)

	cliente, key := createClienteComChave(t, client, 50, true)
	procCarteira := models.ProcessoJuridico{
		ClienteID: cliente.ID,
		NumeroCNJ: cnjTJMG1,
		Tribunal:  "TJMG",
		Titulo:    "Processo Carteira Teste",
	}
	if err := model.Create(ctx, &procCarteira); err != nil {
		t.Fatal(err)
	}
	_ = client.Create(factories.User, func(u *models.User) {
		u.ClienteID = &cliente.ID
	})

	// Mesmo com DataJud em 429 e DJEN vazio, a API entrega 200 OK a partir do Cache Persistente L2 SQLite!
	resp := client.WithHeader("X-API-Key", key).
		GetJSON("/v1/processos/" + cnjTJMG1).
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("processo.numero", cnjTJMG1)
	resp.AssertSee("último histórico salvo localmente")

	// Confirma que o processo entrou automaticamente na fila_sincronizacao_cnj
	type countRow struct {
		Total int `db:"total"`
	}
	rows, err := db.Select[countRow](ctx, `SELECT COUNT(*) AS total FROM fila_sincronizacao_cnj WHERE numero_digitos = ?`, digTJMG1)
	if err != nil || len(rows) == 0 || rows[0].Total != 1 {
		t.Fatalf("esperava processo enfileirado em fila_sincronizacao_cnj, rows=%+v err=%v", rows, err)
	}

	// 3. Quando o CNJ normaliza, o worker da fila revalida em lote, limpa a fila e sincroniza novas movimentações na Carteira
	modo429.Store(false)
	fase2Movs.Store(true)
	_, err = db.Exec(ctx, `UPDATE fila_sincronizacao_cnj SET proxima_tentativa_em = ? WHERE numero_digitos = ?`, time.Now().UTC().Add(-time.Minute), digTJMG1)
	if err != nil {
		t.Fatal(err)
	}

	verif, sinc, reag := actions.ProcessarFilaSincronizacaoCNJ(ctx, 50)
	if verif != 1 || sinc != 1 || reag != 0 {
		t.Fatalf("esperava fila processada com sucesso (1/1/0), obteve verif=%d sinc=%d reag=%d", verif, sinc, reag)
	}

	rowsAfter, _ := db.Select[countRow](ctx, `SELECT COUNT(*) AS total FROM fila_sincronizacao_cnj WHERE numero_digitos = ?`, digTJMG1)
	if len(rowsAfter) > 0 && rowsAfter[0].Total != 0 {
		t.Fatalf("esperava item removido da fila após sincronização, restaram %d", rowsAfter[0].Total)
	}

	movRows, _ := db.Select[countRow](ctx, `SELECT COUNT(*) AS total FROM processo_movimentacoes WHERE processo_juridico_id = ?`, procCarteira.ID)
	if len(movRows) == 0 || movRows[0].Total < 2 {
		t.Fatalf("esperava carteira atualizada com as 2 movimentações pelo worker em segundo plano, obteve %+v", movRows)
	}
}
