package orquestrador

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"app/juridico/cache"
	"app/juridico/domain"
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

func TestOrquestradorDataJud429RetryEMensagemHonestaSemDJEN(t *testing.T) {
	const cnjTJRS = "50024303220268210141"

	// 1. DataJud devolve 429 nas 2 primeiras tentativas e 200 na 3ª -> deve recuperar automaticamente
	var tentativas atomic.Int32
	djRecupera := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := tentativas.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if n <= 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"type":"es_rejected_execution_exception"},"status":429}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"numeroProcesso": cnjTJRS,
							"tribunal":       "TJRS",
							"classe":         map[string]any{"nome": "Procedimento Comum Cível"},
							"orgaoJulgador":  map[string]any{"nome": "1ª Vara Cível da Comarca de Viamão"},
							"movimentos": []map[string]any{
								{"nome": "Distribuído por sorteio", "dataHora": "2026-03-10T14:00:00.000Z"},
							},
						},
					},
				},
			},
		})
	}))
	defer djRecupera.Close()

	djenVazio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer djenVazio.Close()

	httpCli := network.NovoClienteHTTP(4*time.Second, "")
	djClient := datajud.NovoClienteDataJud(httpCli, "test-key", 4*time.Second, 2)
	djClient.SetBaseURL(djRecupera.URL)
	comClient := comunica.NovoClienteComunica(httpCli, nil, 4*time.Second, 50, 1)
	comClient.SetBaseURL(djenVazio.URL)

	orq := NovoOrquestrador(djClient, comClient, cache.NovoCacheTTL())
	proc, avisos, err := orq.ConsultarProcessoDetalhado(context.Background(), cnjTJRS, true, "completo")
	if err != nil || proc == nil {
		t.Fatalf("esperava recuperação automática após 429 transitório no TJRS, err=%v proc=%v", err, proc)
	}
	if len(avisos) != 0 {
		t.Fatalf("não esperava avisos após recuperação, obteve %v", avisos)
	}

	// 2. DataJud com fila 100% saturada (429 persistente) e DJEN com 0 itens -> aviso honesto citando TJRS e HTTP 429 (sem dizer 'consolidados via DJEN')
	djLotado := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"type":"es_rejected_execution_exception"},"status":429}`))
	}))
	defer djLotado.Close()

	djClientLotado := datajud.NovoClienteDataJud(httpCli, "test-key", 3*time.Second, 1)
	djClientLotado.SetBaseURL(djLotado.URL)
	orqLotado := NovoOrquestrador(djClientLotado, comClient, cache.NovoCacheTTL())

	proc2, avisos2, err2 := orqLotado.ConsultarProcessoDetalhado(context.Background(), cnjTJRS, true, "completo")
	if err2 != nil || proc2 != nil {
		t.Fatalf("esperava proc=nil sem erro fatal quando ambas as fontes não trouxeram dados, err=%v proc=%v", err2, proc2)
	}
	if len(avisos2) == 0 {
		t.Fatalf("esperava aviso explicando sobrecarga do TJRS no CNJ")
	}
	joined := strings.Join(avisos2, " ")
	if strings.Contains(joined, "dados consolidados via DJEN") {
		t.Fatalf("mensagem enganosa 'dados consolidados via DJEN' emitida sem publicações no DJEN: %s", joined)
	}
	if !strings.Contains(joined, "TJRS") || !strings.Contains(joined, "429") {
		t.Fatalf("esperava menção explícita ao TJRS e HTTP 429 no aviso, obteve: %s", joined)
	}
}

type mockPersistenciaRastro struct {
	snap       *domain.Processo
	atualEm    time.Time
	temDJ      bool
	enfileirar bool
	retries    int
}

func (m *mockPersistenciaRastro) SalvarSnapshot(_ context.Context, _ *domain.Processo, _ bool) {}
func (m *mockPersistenciaRastro) ObterSnapshot(_ context.Context, _ string) (*domain.Processo, time.Time, bool, bool) {
	if m.snap == nil {
		return nil, time.Time{}, false, false
	}
	cp := *m.snap
	return &cp, m.atualEm, m.temDJ, true
}
func (m *mockPersistenciaRastro) EnfileirarRetry(_ context.Context, _, _, _, _ string) bool {
	if m.enfileirar {
		m.retries++
		return true
	}
	return false
}
func (m *mockPersistenciaRastro) RemoverRetry(_ context.Context, _ string) {}

func findFonteRastro(r *domain.RastreabilidadeConsulta, nome string) (domain.RastreabilidadeFonte, bool) {
	if r == nil {
		return domain.RastreabilidadeFonte{}, false
	}
	for _, f := range r.Fontes {
		if f.Fonte == nome {
			return f, true
		}
	}
	return domain.RastreabilidadeFonte{}, false
}

func TestRastreabilidadeConsultaCacheL1L2MistoEDJEN(t *testing.T) {
	cnjTeste := "5002430-32.2026.8.21.0141"
	djOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
								{"nome": "Conclusos para decisão", "dataHora": "2026-08-07T10:00:00.000Z"},
							},
						},
					},
				},
			},
		})
	}))
	defer djOK.Close()

	djenVazio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer djenVazio.Close()

	httpCli := network.NovoClienteHTTP(4*time.Second, "")
	djClient := datajud.NovoClienteDataJud(httpCli, "test-key", 4*time.Second, 1)
	djClient.SetBaseURL(djOK.URL)
	comVazio := comunica.NovoClienteComunica(httpCli, nil, 4*time.Second, 50, 1)
	comVazio.SetBaseURL(djenVazio.URL)

	orq := NovoOrquestrador(djClient, comVazio, cache.NovoCacheTTL())

	// 1. Consulta nova: DataJud ao vivo + DJEN vazio (sem_registros)
	proc1, _, r1, err := orq.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTeste, true, "completo")
	if err != nil || proc1 == nil || r1 == nil {
		t.Fatalf("esperava consulta nova rastreada com sucesso, err=%v proc=%v r1=%v", err, proc1, r1)
	}
	if r1.ColetadoEm == "" {
		t.Fatalf("esperava ColetadoEm preenchido na consulta nova")
	}
	fDJ1, _ := findFonteRastro(r1, "datajud")
	fDJEN1, _ := findFonteRastro(r1, "djen")
	if fDJ1.Estado != domain.EstadoFonteComDados || fDJ1.Origem != domain.OrigemTempoReal {
		t.Fatalf("esperava DataJud com_dados/tempo_real, obteve %+v", fDJ1)
	}
	if fDJEN1.Estado != domain.EstadoFonteSemRegistros || fDJEN1.Origem != domain.OrigemTempoReal {
		t.Fatalf("esperava DJEN sem_registros/tempo_real, obteve %+v", fDJEN1)
	}
	if r1.AtualizacaoAgendada {
		t.Fatalf("não esperava atualizacao_agendada em consulta bem-sucedida")
	}

	// 2. Cache em memória (L1): segunda chamada preserva exatamente o ColetadoEm original
	time.Sleep(15 * time.Millisecond)
	_, _, r2, err := orq.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTeste, true, "completo")
	if err != nil || r2 == nil {
		t.Fatalf("esperava leitura do cache em memória, err=%v", err)
	}
	if r2.ColetadoEm != r1.ColetadoEm {
		t.Fatalf("esperava ColetadoEm preservado no L1: got %s want %s", r2.ColetadoEm, r1.ColetadoEm)
	}
	fDJ2, _ := findFonteRastro(r2, "datajud")
	if fDJ2.Origem != domain.OrigemCacheMemoria {
		t.Fatalf("esperava origem cache_memoria no L1, obteve %+v", fDJ2)
	}

	// 3. DJEN indisponível (HTTP 500) deve se distinguir de DJEN sem registros
	djenErro := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer djenErro.Close()
	comErro := comunica.NovoClienteComunica(httpCli, nil, 2*time.Second, 50, 1)
	comErro.SetBaseURL(djenErro.URL)

	orqDJENErro := NovoOrquestrador(djClient, comErro, cache.NovoCacheTTL())
	_, avisosErr, rErr, err := orqDJENErro.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTeste, true, "completo")
	if err != nil || rErr == nil {
		t.Fatalf("esperava resposta via DataJud mesmo com DJEN 500, err=%v", err)
	}
	fDJENErr, _ := findFonteRastro(rErr, "djen")
	if fDJENErr.Estado != domain.EstadoFonteIndisponivel {
		t.Fatalf("esperava DJEN indisponivel quando retorna 500, obteve %+v", fDJENErr)
	}
	if len(avisosErr) == 0 {
		t.Fatalf("esperava aviso preservado quando DJEN falha")
	}

	// 4. DataJud indisponível/timeout + snapshot SQLite L2 + DJEN com dados (resposta mista)
	djFalha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer djFalha.Close()
	djenComPub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"count": 1,
			"items": []map[string]any{
				{
					"id":                    991,
					"data_disponibilizacao": "2026-12-08",
					"tipoComunicacao":       "Intimação",
					"nomeOrgao":             "1ª Vara Cível",
					"numero_processo":       "50024303220268210141",
					"nomeClasse":            "Procedimento Comum Cível",
					"texto":                 "Intimação sintética de teste.",
				},
			},
		})
	}))
	defer djenComPub.Close()

	djClientFalha := datajud.NovoClienteDataJud(httpCli, "test-key", 2*time.Second, 1)
	djClientFalha.SetBaseURL(djFalha.URL)
	comComPub := comunica.NovoClienteComunica(httpCli, nil, 3*time.Second, 50, 1)
	comComPub.SetBaseURL(djenComPub.URL)

	coletaOriginalL2 := time.Date(2026, 11, 15, 14, 30, 0, 0, time.UTC)
	persistOK := &mockPersistenciaRastro{
		snap: &domain.Processo{
			Numero:                          cnjTeste,
			NumeroDigitos:                   "50024303220268210141",
			Tribunal:                        "TJRS",
			DataUltimaMovimentacaoFormatada: "07/08/2026",
			Fontes:                          []string{"datajud"},
		},
		atualEm:    coletaOriginalL2,
		temDJ:      true,
		enfileirar: true,
	}

	orqMisto := NovoOrquestrador(djClientFalha, comComPub, cache.NovoCacheTTL())
	orqMisto.SetPersistencia(persistOK)

	_, avisosMisto1, rMisto1, err := orqMisto.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTeste, true, "completo")
	if err != nil || rMisto1 == nil {
		t.Fatalf("esperava fallback misto L2+DJEN, err=%v", err)
	}
	if rMisto1.ColetadoEm != "2026-11-15T14:30:00Z" {
		t.Fatalf("esperava ColetadoEm do snapshot L2 preservado, obteve %q", rMisto1.ColetadoEm)
	}
	if !rMisto1.AtualizacaoAgendada || persistOK.retries != 1 {
		t.Fatalf("esperava AtualizacaoAgendada=true após enfileiramento confirmado")
	}
	fDJMisto, _ := findFonteRastro(rMisto1, "datajud")
	fDJENMisto, _ := findFonteRastro(rMisto1, "djen")
	if fDJMisto.Origem != domain.OrigemCacheSQLite || fDJENMisto.Origem != domain.OrigemTempoReal || fDJENMisto.Estado != domain.EstadoFonteComDados {
		t.Fatalf("esperava resposta mista DataJud(cache_sqlite) + DJEN(tempo_real), obteve DJ=%+v DJEN=%+v", fDJMisto, fDJENMisto)
	}
	if !strings.Contains(strings.ToLower(rMisto1.ResumoObtencao), "sqlite") || !strings.Contains(strings.ToLower(rMisto1.ResumoObtencao), "djen") {
		t.Fatalf("resumo não preserva distinção mista: %q", rMisto1.ResumoObtencao)
	}
	if len(avisosMisto1) == 0 {
		t.Fatalf("esperava aviso de fallback L2 preservado")
	}

	// Segunda abertura do mesmo snapshot L2 preserva exatamente a mesma data de coleta
	orqMisto2 := NovoOrquestrador(djClientFalha, comComPub, cache.NovoCacheTTL())
	orqMisto2.SetPersistencia(persistOK)
	_, _, rMisto2, err := orqMisto2.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTeste, true, "completo")
	if err != nil || rMisto2 == nil || rMisto2.ColetadoEm != rMisto1.ColetadoEm {
		t.Fatalf("esperava mesma data de coleta ao reabrir snapshot L2, got=%v want=%s", rMisto2, rMisto1.ColetadoEm)
	}

	// 5. Registro legado sem timestamp + falha no enfileiramento -> ColetadoEm vazio e AtualizacaoAgendada=false
	persistLegado := &mockPersistenciaRastro{
		snap:       persistOK.snap,
		atualEm:    time.Time{},
		temDJ:      true,
		enfileirar: false,
	}
	orqLegado := NovoOrquestrador(djClientFalha, comVazio, cache.NovoCacheTTL())
	orqLegado.SetPersistencia(persistLegado)
	_, _, rLegado, err := orqLegado.ConsultarProcessoDetalhadoRastreado(context.Background(), cnjTeste, true, "completo")
	if err != nil || rLegado == nil {
		t.Fatalf("esperava retorno L2 legado, err=%v", err)
	}
	if rLegado.ColetadoEm != "" {
		t.Fatalf("esperava ColetadoEm vazio para registro legado sem data, obteve %q", rLegado.ColetadoEm)
	}
	if rLegado.AtualizacaoAgendada {
		t.Fatalf("esperava AtualizacaoAgendada=false quando enfileiramento não foi confirmado")
	}
}
