package middleware

import (
	"sync"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

// ProxySync garante que, após um restart do servidor, a configuração de proxy
// DataImpulse salva no banco (`configuracoes_proxy`) seja carregada no ProxyPool em memória.
type ProxySync struct {
	once sync.Once
}

func (m *ProxySync) Handle(r *web.Request, next web.Next) *web.Response {
	m.once.Do(func() {
		svcs := services.From(r)
		if svcs == nil || svcs.ProxyPool == nil {
			return
		}
		cfg, existe, err := actions.ObterConfiguracaoProxy(r)
		if err == nil && existe && cfg.Ativo {
			actions.AplicarConfiguracaoProxy(r, cfg)
		}
	})
	return next(r)
}
