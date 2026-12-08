package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"app/juridico/cache"
	"app/juridico/fontes/comunica"
	"app/juridico/fontes/datajud"
	"app/juridico/network"
)

func TestMedicaoChamadasDuplicadasSimultaneas(t *testing.T) {
	var djCalls atomic.Int32
	var djenCalls atomic.Int32

	djSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		djCalls.Add(1)
		time.Sleep(120 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"total": map[string]any{"value": 1},
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"numeroProcesso": "50024303220268210141",
							"tribunal":       "TJRS",
							"movimentos": []map[string]any{
								{"nome": "Conclusos para despacho", "dataHora": "2026-08-07T10:00:00.000Z"},
							},
						},
					},
				},
			},
		})
	}))
	defer djSrv.Close()

	djenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		djenCalls.Add(1)
		time.Sleep(100 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer djenSrv.Close()

	httpCli := network.NovoClienteHTTP(4*time.Second, "")
	djCli := datajud.NovoClienteDataJud(httpCli, "test-key", 4*time.Second, 1)
	djCli.SetBaseURL(djSrv.URL)
	comCli := comunica.NovoClienteComunica(httpCli, nil, 4*time.Second, 50, 1)
	comCli.SetBaseURL(djenSrv.URL)

	orq := NovoOrquestrador(djCli, comCli, cache.NovoCacheTTL())

	const concorrencia = 8
	var wg sync.WaitGroup
	wg.Add(concorrencia)
	for i := 0; i < concorrencia; i++ {
		go func() {
			defer wg.Done()
			_, _, _, _ = orq.ConsultarProcessoDetalhadoRastreado(context.Background(), "5002430-32.2026.8.21.0141", true, "completo")
		}()
	}
	wg.Wait()

	t.Logf("MEDICAO_CONCORRENTE (concorrencia=%d): DataJud=%d chamadas, DJEN=%d chamadas", concorrencia, djCalls.Load(), djenCalls.Load())
	if djCalls.Load() != 1 || djenCalls.Load() != 1 {
		t.Fatalf("esperava 1 chamada DataJud e 1 DJEN via singleflight, obteve DJ=%d DJEN=%d", djCalls.Load(), djenCalls.Load())
	}
}
