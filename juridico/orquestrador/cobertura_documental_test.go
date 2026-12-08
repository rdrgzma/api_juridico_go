package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"app/juridico/cache"
	"app/juridico/domain"
	"app/juridico/fontes/comunica"
	"app/juridico/fontes/datajud"
	"app/juridico/network"
)

func TestCoberturaDocumentalVinculoExplicitoENaoPorProximidadeDeData(t *testing.T) {
	cnjTJRS := "5002430-32.2026.8.21.0141"

	// DataJud retorna 2 decisões:
	// 1) Despacho proferido em 06/08/2026 sem referência explícita a publicação
	// 2) Decisão interlocutória em 07/08/2026 com referência explícita ao ID DJEN 8802
	djSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"total": map[string]any{"value": 1},
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"numeroProcesso": "50024303220268210141",
							"tribunal":       "TJRS",
							"grau":           "G1",
							"classe":         map[string]any{"nome": "Procedimento Comum Cível"},
							"orgaoJulgador":  map[string]any{"nome": "1ª Vara Cível"},
							"movimentos": []map[string]any{
								{
									"nome":     "Decisão interlocutória",
									"dataHora": "2026-08-07T10:00:00.000Z",
									"complementosTabelados": []map[string]any{
										{"nome": "Referência DJEN 8802"},
									},
								},
								{
									"nome":     "Despacho proferido",
									"dataHora": "2026-08-06T14:00:00.000Z",
								},
							},
						},
					},
				},
			},
		})
	}))
	defer djSrv.Close()

	// DJEN retorna 2 publicações em datas próximas (<72h):
	// - 8801 em 06/08/2026 (próxima em data ao despacho DataJud, mas sem vínculo confirmado)
	// - 8802 em 07/08/2026 (referenciada explicitamente na decisão de 07/08/2026)
	djenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"count": 2,
			"items": []map[string]any{
				{
					"id":                    8801,
					"data_disponibilizacao": "2026-08-06",
					"tipoComunicacao":       "Intimação",
					"nomeOrgao":             "1ª Vara Cível",
					"numero_processo":       "50024303220268210141",
					"texto":                 "Intimação independente em data próxima.",
					"hash":                  "hash8801",
				},
				{
					"id":                    8802,
					"data_disponibilizacao": "2026-08-07",
					"tipoComunicacao":       "Decisão",
					"nomeOrgao":             "1ª Vara Cível",
					"numero_processo":       "50024303220268210141",
					"texto":                 "Teor da decisão 8802.",
					"hash":                  "hash8802",
				},
			},
		})
	}))
	defer djenSrv.Close()

	httpCli := network.NovoClienteHTTP(4*time.Second, "")
	djCli := datajud.NovoClienteDataJud(httpCli, "test-key", 4*time.Second, 1)
	djCli.SetBaseURL(djSrv.URL)
	comCli := comunica.NovoClienteComunica(httpCli, nil, 4*time.Second, 50, 1)
	comCli.SetBaseURL(djenSrv.URL)

	orq := NovoOrquestrador(djCli, comCli, cache.NovoCacheTTL())
	proc, _, _, err := orq.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTJRS, true, "completo")
	if err != nil || proc == nil {
		t.Fatalf("esperava processo consolidado, err=%v", err)
	}

	var despachoDataJud, decisaoConfirmada, pubIndependente *domain.Movimentacao
	for i := range proc.Movimentacoes {
		m := &proc.Movimentacoes[i]
		if m.Fonte == string(domain.FonteDataJud) && m.Descricao == "Despacho proferido" {
			despachoDataJud = m
		}
		if m.Fonte == string(domain.FonteDataJud) && m.Descricao == "Decisão interlocutória" {
			decisaoConfirmada = m
		}
		if m.Fonte == string(domain.FonteComunica) && m.IDExterno == "comunica-8801" {
			pubIndependente = m
		}
	}

	if despachoDataJud == nil || despachoDataJud.LinkPeca != "" {
		t.Fatalf("despacho sem vínculo explícito não deveria herdar LinkPeca por proximidade de 72h: %+v", despachoDataJud)
	}
	if decisaoConfirmada == nil || decisaoConfirmada.LinkPeca == "" {
		t.Fatalf("decisão com referência explícita (8802) deveria confirmar LinkPeca: %+v", decisaoConfirmada)
	}
	if pubIndependente == nil || pubIndependente.LinkPeca == "" {
		t.Fatalf("publicação DJEN 8801 deveria ser preservada como item independente: %+v", pubIndependente)
	}
}
