package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/juridico/network"
	"app/models"
	"app/services"
)

func DefaultConfiguracaoProxy() models.ConfiguracaoProxy {
	return models.ConfiguracaoProxy{
		Provedor:         "dataimpulse",
		Ativo:            false,
		Modo:             "rotativo",
		Host:             "gw.dataimpulse.com",
		PortaRotativa:    823,
		PortaInicial:     10000,
		QuantidadePortas: 8,
		Pais:             "br",
		Paralelo:         2,
	}
}

func ObterConfiguracaoProxy(ctx context.Context) (models.ConfiguracaoProxy, bool, error) {
	cfg, err := model.Query[models.ConfiguracaoProxy]().OrderBy("id").First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return DefaultConfiguracaoProxy(), false, nil
		}
		return models.ConfiguracaoProxy{}, false, err
	}
	return cfg, true, nil
}

func MontarURLsDeConfiguracao(cfg models.ConfiguracaoProxy) []string {
	if !cfg.Ativo {
		return nil
	}

	var urls []string
	host := strings.TrimSpace(cfg.Host)
	loginFinal := network.MontarLoginDataImpulse(cfg.Login, cfg.Pais, cfg.ParametrosExtra)
	senha := cfg.Senha

	if host != "" && loginFinal != "" && senha != "" {
		if cfg.Modo == "sticky" {
			qtd := max(int64(1), min(int64(50), cfg.QuantidadePortas))
			portaIni := cfg.PortaInicial
			if portaIni <= 0 {
				portaIni = 10000
			}
			for i := int64(0); i < qtd; i++ {
				urls = append(urls, network.BuildProxyURL(host, int(portaIni+i), loginFinal, senha))
			}
		} else {
			porta := cfg.PortaRotativa
			if porta <= 0 {
				porta = 823
			}
			urls = append(urls, network.BuildProxyURL(host, int(porta), loginFinal, senha))
		}
	}

	for _, linha := range strings.FieldsFunc(cfg.ProxiesExtras, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	}) {
		linha = strings.TrimSpace(linha)
		if linha != "" {
			urls = append(urls, linha)
		}
	}

	return urls
}

func AplicarConfiguracaoProxy(ctx context.Context, cfg models.ConfiguracaoProxy) {
	svcs := services.From(ctx)
	if svcs == nil || svcs.ProxyPool == nil {
		return
	}

	urls := MontarURLsDeConfiguracao(cfg)
	paralelo := int(cfg.Paralelo)
	if paralelo <= 0 {
		paralelo = 2
	}
	svcs.ProxyPool.ReconfigurarLista(urls, paralelo, 12)
}

func PreviewMascaradoProxy(cfg models.ConfiguracaoProxy) string {
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		host = "gw.dataimpulse.com"
	}
	loginFinal := network.MontarLoginDataImpulse(cfg.Login, cfg.Pais, cfg.ParametrosExtra)
	if loginFinal == "" {
		loginFinal = "SEU_LOGIN__cr.br"
	}
	if cfg.Modo == "sticky" {
		portaIni := cfg.PortaInicial
		if portaIni <= 0 {
			portaIni = 10000
		}
		qtd := max(int64(1), cfg.QuantidadePortas)
		return "http://" + loginFinal + ":****@" + host + ":" + intToStr(portaIni) + ".." + intToStr(portaIni+qtd-1)
	}
	porta := cfg.PortaRotativa
	if porta <= 0 {
		porta = 823
	}
	return "http://" + loginFinal + ":****@" + host + ":" + intToStr(porta)
}

func intToStr(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var digits [20]byte
	i := len(digits)
	for v > 0 {
		i--
		digits[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		digits[i] = '-'
	}
	return string(digits[i:])
}
