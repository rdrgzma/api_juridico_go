package network

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type ProxyPool struct {
	proxies       []string
	paralelo      int
	maxTentativas int
	mu            sync.RWMutex
}

type TesteProxyResultado struct {
	OK        bool   `json:"ok"`
	IP        string `json:"ip,omitempty"`
	Pais      string `json:"pais,omitempty"`
	CodigoPais string `json:"codigo_pais,omitempty"`
	Regiao    string `json:"regiao,omitempty"`
	Cidade    string `json:"cidade,omitempty"`
	ISP       string `json:"isp,omitempty"`
	LatenciaMs int64 `json:"latencia_ms"`
	ViaProxy  bool   `json:"via_proxy"`
	Erro      string `json:"erro,omitempty"`
}

func MontarLoginDataImpulse(loginBase, pais, parametrosExtra string) string {
	login := strings.TrimSpace(loginBase)
	if login == "" {
		return ""
	}
	// Se o usuário já colocou parâmetros manuais (ex: __cr.br), respeita como está
	if strings.Contains(login, "__") {
		return login
	}

	var params []string
	if p := strings.ToLower(strings.TrimSpace(pais)); p != "" {
		params = append(params, "cr."+p)
	}
	if extra := strings.TrimSpace(parametrosExtra); extra != "" {
		for _, item := range strings.Split(extra, ";") {
			item = strings.TrimSpace(item)
			if item != "" {
				params = append(params, item)
			}
		}
	}
	if len(params) == 0 {
		return login
	}
	return login + "__" + strings.Join(params, ";")
}

func BuildProxyURL(host string, porta int, login, senha string) string {
	u := &url.URL{
		Scheme: "http",
		User:   url.UserPassword(login, senha),
		Host:   fmt.Sprintf("%s:%d", strings.TrimSpace(host), porta),
	}
	return u.String()
}

func NovoProxyPool(fixos []string, gwHost, gwLogin, gwSenha string, gwPortaInicial, gwPortas int, paralelo, maxTentativas int) *ProxyPool {
	p := &ProxyPool{}
	p.Reconfigurar(fixos, gwHost, gwLogin, gwSenha, gwPortaInicial, gwPortas, paralelo, maxTentativas)
	return p
}

func (p *ProxyPool) Reconfigurar(fixos []string, gwHost, gwLogin, gwSenha string, gwPortaInicial, gwPortas int, paralelo, maxTentativas int) {
	var pool []string

	if gwHost != "" && gwLogin != "" && gwSenha != "" && gwPortas > 0 {
		for porta := gwPortaInicial; porta < gwPortaInicial+gwPortas; porta++ {
			pool = append(pool, BuildProxyURL(gwHost, porta, gwLogin, gwSenha))
		}
	}

	for _, item := range fixos {
		item = strings.TrimSpace(item)
		if item != "" {
			pool = append(pool, item)
		}
	}

	if paralelo <= 0 {
		paralelo = 2
	}
	if maxTentativas <= 0 {
		maxTentativas = 12
	}

	p.mu.Lock()
	p.proxies = pool
	p.paralelo = paralelo
	p.maxTentativas = maxTentativas
	p.mu.Unlock()
}

func (p *ProxyPool) ReconfigurarLista(urls []string, paralelo, maxTentativas int) {
	p.Reconfigurar(urls, "", "", "", 0, 0, paralelo, maxTentativas)
}

func (p *ProxyPool) TemProxies() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.proxies) > 0
}

func (p *ProxyPool) TotalProxies() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.proxies)
}

func (p *ProxyPool) ObterLista() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	cp := make([]string, len(p.proxies))
	copy(cp, p.proxies)
	return cp
}

// TestarConexao verifica o IP de saída, localização e ISP passando pelo primeiro proxy do pool (ou conexão direta se vazio).
func (p *ProxyPool) TestarConexao(ctx context.Context, cliente *ClienteHTTP, proxyOverride string) TesteProxyResultado {
	proxyURL := strings.TrimSpace(proxyOverride)
	if proxyURL == "" {
		lista := p.ObterLista()
		if len(lista) > 0 {
			proxyURL = lista[0]
		}
	}

	inicio := time.Now()
	headers := http.Header{
		"Accept":     {"application/json"},
		"User-Agent": {"Robo-Juridico-ProxyCheck/2.0"},
	}

	resp, err := cliente.Get(ctx, "https://ipwho.is/", nil, headers, proxyURL)
	latencia := time.Since(inicio).Milliseconds()
	if err != nil {
		return TesteProxyResultado{
			OK:         false,
			LatenciaMs: latencia,
			ViaProxy:   proxyURL != "",
			Erro:       err.Error(),
		}
	}

	if resp.StatusCode != http.StatusOK {
		return TesteProxyResultado{
			OK:         false,
			LatenciaMs: latencia,
			ViaProxy:   proxyURL != "",
			Erro:       fmt.Sprintf("HTTP %d ao consultar serviço de IP", resp.StatusCode),
		}
	}

	var data struct {
		Success     bool   `json:"success"`
		IP          string `json:"ip"`
		Country     string `json:"country"`
		CountryCode string `json:"country_code"`
		Region      string `json:"region"`
		City        string `json:"city"`
		Connection  struct {
			ISP string `json:"isp"`
			Org string `json:"org"`
		} `json:"connection"`
	}
	if err := json.Unmarshal(resp.Body, &data); err != nil {
		return TesteProxyResultado{
			OK:         false,
			LatenciaMs: latencia,
			ViaProxy:   proxyURL != "",
			Erro:       "Resposta inesperada ao identificar IP de saída.",
		}
	}

	isp := data.Connection.ISP
	if isp == "" {
		isp = data.Connection.Org
	}

	return TesteProxyResultado{
		OK:         true,
		IP:         data.IP,
		Pais:       data.Country,
		CodigoPais: data.CountryCode,
		Regiao:     data.Region,
		Cidade:     data.City,
		ISP:        isp,
		LatenciaMs: latencia,
		ViaProxy:   proxyURL != "",
	}
}

// ExecutarComCorrida executa chamadas em paralelo através dos proxies e retorna a primeira resposta definitiva.
func (p *ProxyPool) ExecutarComCorrida(ctx context.Context, cliente *ClienteHTTP, endpoint string, params url.Values, cabecalhos map[string][]string) (*RespostaHTTP, error) {
	p.mu.RLock()
	lista := make([]string, len(p.proxies))
	copy(lista, p.proxies)
	paralelo := p.paralelo
	maxTentativas := p.maxTentativas
	p.mu.RUnlock()

	if len(lista) == 0 {
		// Sem proxies: chamada direta
		return cliente.Get(ctx, endpoint, params, cabecalhos, "")
	}

	if len(lista) == 1 {
		// Endpoint rotativo único (ex: DataImpulse porta 823): 1 requisição por vez, sem desperdiçar tráfego
		return cliente.Get(ctx, endpoint, params, cabecalhos, lista[0])
	}

	// Embaralha para distribuir carga
	rand.Shuffle(len(lista), func(i, j int) {
		lista[i], lista[j] = lista[j], lista[i]
	})

	teto := len(lista)
	if teto > maxTentativas {
		teto = maxTentativas
	}

	type resultado struct {
		resp *RespostaHTTP
		err  error
	}

	for inicio := 0; inicio < teto; inicio += paralelo {
		fim := inicio + paralelo
		if fim > teto {
			fim = teto
		}
		lote := lista[inicio:fim]

		ctxLote, cancel := context.WithCancel(ctx)
		ch := make(chan resultado, len(lote))

		for _, proxyURL := range lote {
			go func(pURL string) {
				r, err := cliente.Get(ctxLote, endpoint, params, cabecalhos, pURL)
				ch <- resultado{resp: r, err: err}
			}(proxyURL)
		}

		var ultimaResposta *RespostaHTTP
		var recebidos int

		timer := time.NewTimer(15 * time.Second)
		for recebidos < len(lote) {
			select {
			case <-ctx.Done():
				timer.Stop()
				cancel()
				return nil, ctx.Err()
			case res := <-ch:
				recebidos++
				if res.err == nil && res.resp != nil {
					// Resposta definitiva encontrada: cancela as outras requisições do lote
					if res.resp.StatusCode == 200 || res.resp.StatusCode == 400 || res.resp.StatusCode == 404 {
						timer.Stop()
						cancel()
						return res.resp, nil
					}
					ultimaResposta = res.resp
				}
			case <-timer.C:
				cancel()
				recebidos = len(lote)
			}
		}
		timer.Stop()
		cancel()

		if ultimaResposta != nil && ultimaResposta.StatusCode == 200 {
			return ultimaResposta, nil
		}
	}

	return nil, fmt.Errorf("nenhum proxy do pool obteve resposta com sucesso")
}
