package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"app/juridico/cache"
	"app/juridico/fontes/comunica"
	"app/juridico/fontes/datajud"
	"app/juridico/network"
)

func TestOrquestradorParaleloDJENLentoECacheConsolidado(t *testing.T) {
	var djCalls atomic.Int32
	djServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		djCalls.Add(1)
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
								{"nome": "Conclusos para Decisão", "dataHora": "2026-12-06T12:00:00.000Z"},
							},
						},
					},
				},
			},
		})
	}))
	defer djServer.Close()

	// DJEN responde rápido com 0 resultados na 2ª rodada, ou lento (>3s) inicialmente sem travar resposta
	comunicaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3200 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer comunicaServer.Close()

	httpDJ := network.NovoClienteHTTP(5*time.Second, "")
	httpCom := network.NovoClienteHTTP(4*time.Second, "")
	djClient := datajud.NovoClienteDataJud(httpDJ, "test-key", 5*time.Second, 1)
	djClient.SetBaseURL(djServer.URL)
	comClient := comunica.NovoClienteComunica(httpCom, nil, 4*time.Second, 50, 1)
	comClient.SetBaseURL(comunicaServer.URL)

	orq := NovoOrquestrador(djClient, comClient, cache.NovoCacheTTL())

	// 1. Primeira consulta não bloqueia nos 3.2s+retries do DJEN: retorna via DataJud dentro do orçamento rápido (~2.5s)
	ini1 := time.Now()
	proc1, avisos1, err := orq.ConsultarProcessoDetalhado(context.Background(), "0000832-35.2018.4.01.3202", true, "completo")
	dur1 := time.Since(ini1)
	if err != nil || proc1 == nil {
		t.Fatalf("esperava processo do DataJud mesmo com DJEN lento, err=%v proc=%v", err, proc1)
	}
	if dur1 >= 3100*time.Millisecond {
		t.Fatalf("consulta demorou %v e bloqueou no DJEN lento", dur1)
	}
	if len(avisos1) == 0 {
		t.Fatalf("esperava aviso informando que o DJEN segue sincronizando em segundo plano")
	}

	// 2. Consulta seguinte aproveita backoff do DJEN + DataJud em cache e responde instantaneamente (<50ms)
	ini2 := time.Now()
	proc2, _, err := orq.ConsultarProcessoDetalhado(context.Background(), "0000832-35.2018.4.01.3202", true, "completo")
	dur2 := time.Since(ini2)
	if err != nil || proc2 == nil {
		t.Fatalf("esperava processo em cache na segunda chamada, err=%v", err)
	}
	if dur2 > 50*time.Millisecond {
		t.Fatalf("esperava cache rápido (<50ms), levou %v", dur2)
	}
	if djCalls.Load() != 1 {
		t.Fatalf("esperava apenas 1 requisição externa ao DataJud graças ao cache, obteve %d", djCalls.Load())
	}
}
