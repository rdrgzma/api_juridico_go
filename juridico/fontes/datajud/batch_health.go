package datajud

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"app/juridico/cnj"
	"app/juridico/domain"
	"app/juridico/network"
)

const MaxLoteDataJud = 50

type StatusSaudeTribunal struct {
	Tribunal          string `json:"tribunal"`
	Estado            string `json:"estado"` // "normal", "lento", "sobrecarregado"
	UltimoStatusHTTP  int    `json:"ultimo_status_http"`
	LatenciaMediaMs   int64  `json:"latencia_media_ms"`
	Falhas429Recentes int    `json:"falhas_429_recentes"`
	TimeoutsRecentes  int    `json:"timeouts_recentes"`
	AtualizadoEm      string `json:"atualizado_em"`
}

type estatisticaTribunal struct {
	ultimoStatus   int
	latenciaEWMA   int64
	falhas429      int
	timeouts       int
	ultimo429Em    time.Time
	ultimoEventoEm time.Time
}

func (c *ClienteDataJud) registrarEventoTribunal(tribunal string, statusCode int, dur time.Duration, teveErroRede bool) {
	trib := strings.ToUpper(strings.TrimSpace(tribunal))
	if trib == "" {
		return
	}
	now := time.Now().UTC()
	ms := dur.Milliseconds()

	c.muSaude.Lock()
	defer c.muSaude.Unlock()

	st, ok := c.saudeTribunais[trib]
	if !ok {
		st = &estatisticaTribunal{latenciaEWMA: ms}
		c.saudeTribunais[trib] = st
	} else {
		st.latenciaEWMA = (st.latenciaEWMA*7 + ms*3) / 10
	}

	// Decai contadores após 3 minutos sem falhas novas
	if !st.ultimoEventoEm.IsZero() && now.Sub(st.ultimoEventoEm) > 3*time.Minute {
		st.falhas429 = 0
		st.timeouts = 0
	}

	st.ultimoStatus = statusCode
	st.ultimoEventoEm = now

	if statusCode == http.StatusTooManyRequests {
		st.falhas429++
		st.ultimo429Em = now
	} else if teveErroRede || statusCode >= 500 || statusCode == 0 {
		st.timeouts++
	} else if statusCode == http.StatusOK {
		if st.falhas429 > 0 {
			st.falhas429--
		}
		if st.timeouts > 0 {
			st.timeouts--
		}
	}
}

func (c *ClienteDataJud) StatusTribunal(tribunal string) StatusSaudeTribunal {
	trib := strings.ToUpper(strings.TrimSpace(tribunal))
	c.muSaude.RLock()
	defer c.muSaude.RUnlock()

	st, ok := c.saudeTribunais[trib]
	if !ok || time.Since(st.ultimoEventoEm) > 5*time.Minute {
		return StatusSaudeTribunal{
			Tribunal: trib,
			Estado:   "normal",
		}
	}
	return formatarStatusSaude(trib, st)
}

func (c *ClienteDataJud) ListarStatusTribunais() []StatusSaudeTribunal {
	c.muSaude.RLock()
	defer c.muSaude.RUnlock()

	out := make([]StatusSaudeTribunal, 0, len(c.saudeTribunais))
	for trib, st := range c.saudeTribunais {
		if time.Since(st.ultimoEventoEm) > 15*time.Minute {
			continue
		}
		out = append(out, formatarStatusSaude(trib, st))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Tribunal < out[j].Tribunal
	})
	return out
}

func formatarStatusSaude(trib string, st *estatisticaTribunal) StatusSaudeTribunal {
	estado := "normal"
	if st.falhas429 >= 2 && time.Since(st.ultimo429Em) < 3*time.Minute {
		estado = "sobrecarregado"
	} else if st.timeouts >= 2 || st.latenciaEWMA > 4500 {
		estado = "lento"
	}
	return StatusSaudeTribunal{
		Tribunal:          trib,
		Estado:            estado,
		UltimoStatusHTTP:  st.ultimoStatus,
		LatenciaMediaMs:   st.latenciaEWMA,
		Falhas429Recentes: st.falhas429,
		TimeoutsRecentes:  st.timeouts,
		AtualizadoEm:      st.ultimoEventoEm.Format(time.RFC3339),
	}
}

// ConsultarProcessosLote agrupa processos por índice de tribunal (ex: api_publica_tjrs)
// e executa uma única query `terms` para até 50 processos por requisição, reduzindo em
// até 98% a disputa por vagas na fila do Elasticsearch do CNJ em relatórios e carteiras.
func (c *ClienteDataJud) ConsultarProcessosLote(ctx context.Context, numeros []string) (map[string]*domain.Processo, map[string]error) {
	encontrados, _, errosTribunal := c.ConsultarProcessosLoteDetalhado(ctx, numeros)
	return encontrados, errosTribunal
}

func (c *ClienteDataJud) ConsultarProcessosLoteDetalhado(ctx context.Context, numeros []string) (map[string]*domain.Processo, map[string]error, map[string]error) {
	encontrados := make(map[string]*domain.Processo)
	errosItem := make(map[string]error)
	errosTribunal := make(map[string]error)
	if len(numeros) == 0 {
		return encontrados, errosItem, errosTribunal
	}

	porIndice := make(map[string][]*cnj.ProcessoCNJ)
	seen := make(map[string]bool, len(numeros))
	for _, num := range numeros {
		parsed := cnj.Parse(num)
		if !parsed.Valido || parsed.IndiceDatajud == "" {
			continue
		}
		if seen[parsed.Digitos] {
			continue
		}
		seen[parsed.Digitos] = true
		porIndice[parsed.IndiceDatajud] = append(porIndice[parsed.IndiceDatajud], parsed)
	}

	for indice, lista := range porIndice {
		for inicio := 0; inicio < len(lista); inicio += MaxLoteDataJud {
			fim := inicio + MaxLoteDataJud
			if fim > len(lista) {
				fim = len(lista)
			}
			lote := lista[inicio:fim]
			resLote, err := c.consultarChunkIndice(ctx, indice, lote)
			if err != nil {
				errosTribunal[lote[0].Tribunal] = err
				for _, item := range lote {
					errosItem[item.Digitos] = err
				}
				continue
			}
			for dig, proc := range resLote {
				encontrados[dig] = proc
			}
		}
	}

	return encontrados, errosItem, errosTribunal
}

func (c *ClienteDataJud) consultarChunkIndice(ctx context.Context, indice string, lote []*cnj.ProcessoCNJ) (map[string]*domain.Processo, error) {
	if len(lote) == 0 {
		return nil, nil
	}

	mapaCNJ := make(map[string]*cnj.ProcessoCNJ, len(lote))
	termos := make([]string, 0, len(lote))
	for _, item := range lote {
		mapaCNJ[item.Digitos] = item
		termos = append(termos, item.Digitos)
	}

	payload := map[string]any{
		"size":             len(termos),
		"track_total_hits": false,
		"_source":          datajudSourceFields,
		"query": map[string]any{
			"bool": map[string]any{
				"filter": []map[string]any{
					{
						"terms": map[string]any{
							"numeroProcesso": termos,
						},
					},
				},
			},
		},
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("%s/%s/_search?request_cache=true", c.baseURL, indice)
	headers := make(http.Header)
	headers.Set("Authorization", fmt.Sprintf("ApiKey %s", c.apiKey))

	baseTimeout := c.timeout
	if baseTimeout <= 0 || baseTimeout > 20*time.Second {
		baseTimeout = 20 * time.Second
	}

	tribunalRef := lote[0].Tribunal
	var ultimaResp *network.RespostaHTTP
	maxTentativas := c.tentativas
	espera := 300 * time.Millisecond

	for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		timeoutTentativa := baseTimeout
		if deadline, ok := ctx.Deadline(); ok {
			if rem := time.Until(deadline); rem > 0 && rem < timeoutTentativa {
				timeoutTentativa = rem
			}
		}

		iniReq := time.Now()
		ctxReq, cancel := context.WithTimeout(ctx, timeoutTentativa)
		resp, err := c.httpCliente.PostJSON(ctxReq, endpoint, payloadBytes, headers)
		cancel()
		c.registrarEventoTribunal(tribunalRef, statusFromResp(resp), time.Since(iniReq), err != nil)

		if err == nil && resp != nil {
			if resp.StatusCode == http.StatusOK {
				return c.parseRespostaLote(resp.Body, mapaCNJ)
			}
			if resp.StatusCode == http.StatusNotFound {
				return map[string]*domain.Processo{}, nil
			}
			if resp.StatusCode == http.StatusTooManyRequests && c.tentativas > 1 && maxTentativas < 5 {
				maxTentativas = 5
			}
			ultimaResp = resp
		}

		if tentativa < maxTentativas {
			pausa := espera
			if ultimaResp != nil && ultimaResp.StatusCode == http.StatusTooManyRequests {
				pausa = time.Duration(400+(tentativa-1)*350) * time.Millisecond
			}
			if ultimaResp != nil && ultimaResp.RetryAfter() > 0 {
				pausa = time.Duration(ultimaResp.RetryAfter()) * time.Second
			}
			if deadline, ok := ctx.Deadline(); ok && pausa >= time.Until(deadline) {
				break
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(pausa):
			}
			if espera < 2*time.Second {
				espera *= 2
			}
		}
	}

	if ultimaResp != nil && ultimaResp.StatusCode == http.StatusTooManyRequests {
		return nil, domain.NovoErroComRetry(http.StatusServiceUnavailable, "fonte_sobrecarregada",
			fmt.Sprintf("DataJud/CNJ (%s) com fila lotada no lote (HTTP 429).", tribunalRef),
			ultimaResp.RetryAfter())
	}
	return nil, domain.NovoErroAPI(http.StatusServiceUnavailable, "fonte_indisponivel",
		fmt.Sprintf("DataJud/CNJ (%s) indisponível na consulta em lote.", tribunalRef))
}

func (c *ClienteDataJud) parseRespostaLote(body []byte, mapaCNJ map[string]*cnj.ProcessoCNJ) (map[string]*domain.Processo, error) {
	var respES struct {
		Hits struct {
			Hits []struct {
				Source map[string]any `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(body, &respES); err != nil {
		return nil, err
	}

	out := make(map[string]*domain.Processo, len(respES.Hits.Hits))
	for _, hit := range respES.Hits.Hits {
		rawNum, _ := hit.Source["numeroProcesso"].(string)
		dig := cnj.ApenasDigitos(rawNum)
		procCNJ, ok := mapaCNJ[dig]
		if !ok {
			parsed := cnj.Parse(dig)
			if !parsed.Valido {
				continue
			}
			procCNJ = parsed
		}
		out[procCNJ.Digitos] = c.montarProcessoDeSource(hit.Source, procCNJ)
	}
	return out, nil
}

func statusFromResp(r *network.RespostaHTTP) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}
