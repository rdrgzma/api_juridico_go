package proxy

import (
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type UpdateProxyInput struct {
	Provedor         string `json:"provedor"`
	Ativo            bool   `json:"ativo"`
	Modo             string `json:"modo"`
	Host             string `json:"host"`
	PortaRotativa    int64  `json:"porta_rotativa"`
	PortaInicial     int64  `json:"porta_inicial"`
	QuantidadePortas int64  `json:"quantidade_portas"`
	Login            string `json:"login"`
	Senha            string `json:"senha"`
	Pais             string `json:"pais"`
	ParametrosExtra  string `json:"parametros_extra"`
	Paralelo         int64  `json:"paralelo"`
	ProxiesExtras    string `json:"proxies_extras"`
}

func (f *UpdateProxyInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Modo, rule.In("", "rotativo", "sticky")),
		rule.Field(&f.Host, rule.Max(150)),
		rule.Field(&f.Login, rule.Max(180)),
		rule.Field(&f.Pais, rule.Max(10)),
	)
}

func Show(r *web.Request) *web.Response {
	cfg, existe, err := actions.ObterConfiguracaoProxy(r)
	if err != nil {
		return web.Fail(err)
	}
	if existe {
		actions.AplicarConfiguracaoProxy(r, cfg)
	}

	svcs := services.From(r)
	return inertia.Render("Admin/Proxy", inertia.Props{
		"config":         cfg,
		"temSenha":       strings.TrimSpace(cfg.Senha) != "",
		"totalPoolAtivo": svcs.ProxyPool.TotalProxies(),
		"previewUrl":     actions.PreviewMascaradoProxy(cfg),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProxyInput]()
	if err != nil {
		return web.Fail(err)
	}

	cfg, existe, err := actions.ObterConfiguracaoProxy(r)
	if err != nil {
		return web.Fail(err)
	}

	if prov := strings.TrimSpace(form.Provedor); prov != "" {
		cfg.Provedor = prov
	} else {
		cfg.Provedor = "dataimpulse"
	}
	cfg.Ativo = form.Ativo
	if form.Modo == "sticky" {
		cfg.Modo = "sticky"
	} else {
		cfg.Modo = "rotativo"
	}
	if host := strings.TrimSpace(form.Host); host != "" {
		cfg.Host = host
	} else {
		cfg.Host = "gw.dataimpulse.com"
	}
	if form.PortaRotativa > 0 {
		cfg.PortaRotativa = form.PortaRotativa
	} else {
		cfg.PortaRotativa = 823
	}
	if form.PortaInicial > 0 {
		cfg.PortaInicial = form.PortaInicial
	} else {
		cfg.PortaInicial = 10000
	}
	if form.QuantidadePortas > 0 {
		cfg.QuantidadePortas = min(int64(50), form.QuantidadePortas)
	} else {
		cfg.QuantidadePortas = 8
	}
	cfg.Login = strings.TrimSpace(form.Login)
	if strings.TrimSpace(form.Senha) != "" {
		cfg.Senha = strings.TrimSpace(form.Senha)
	}
	cfg.Pais = strings.ToLower(strings.TrimSpace(form.Pais))
	cfg.ParametrosExtra = strings.TrimSpace(form.ParametrosExtra)
	if form.Paralelo > 0 {
		cfg.Paralelo = min(int64(8), form.Paralelo)
	} else {
		cfg.Paralelo = 2
	}
	cfg.ProxiesExtras = strings.TrimSpace(form.ProxiesExtras)

	if existe {
		if err := model.Save(r, &cfg); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Create(r, &cfg); err != nil {
			return web.Fail(err)
		}
	}

	actions.AplicarConfiguracaoProxy(r, cfg)

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"proxy_atualizado",
		"proxy:"+cfg.Provedor,
		fmt.Sprintf("Proxy %s atualizado (ativo=%v, modo=%s, pais=%s, endpoints=%d)",
			cfg.Provedor, cfg.Ativo, cfg.Modo, cfg.Pais, services.From(r).ProxyPool.TotalProxies()),
		r.IP(),
	)

	r.Session().Flash("toast", "Configuração de Proxy Residencial DataImpulse salva e ativada em tempo real.")
	return web.RedirectRoute("admin.proxy.show")
}

func Test(r *web.Request) *web.Response {
	cfg, existe, err := actions.ObterConfiguracaoProxy(r)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "erro": err.Error()})
	}

	var input UpdateProxyInput
	if bindErr := r.BindInto(&input); bindErr == nil && strings.TrimSpace(input.Host) != "" {
		cfg.Ativo = true
		cfg.Modo = input.Modo
		cfg.Host = strings.TrimSpace(input.Host)
		cfg.PortaRotativa = input.PortaRotativa
		cfg.PortaInicial = input.PortaInicial
		cfg.QuantidadePortas = input.QuantidadePortas
		cfg.Login = strings.TrimSpace(input.Login)
		if strings.TrimSpace(input.Senha) != "" {
			cfg.Senha = strings.TrimSpace(input.Senha)
		}
		cfg.Pais = strings.ToLower(strings.TrimSpace(input.Pais))
		cfg.ParametrosExtra = strings.TrimSpace(input.ParametrosExtra)
		cfg.ProxiesExtras = strings.TrimSpace(input.ProxiesExtras)
	} else if existe {
		actions.AplicarConfiguracaoProxy(r, cfg)
	}

	var override string
	urls := actions.MontarURLsDeConfiguracao(cfg)
	if len(urls) > 0 {
		override = urls[0]
	}

	svcs := services.From(r)
	resultado := svcs.ProxyPool.TestarConexao(r, svcs.HTTPComunica, override)
	return web.JSON(resultado)
}
