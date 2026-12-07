package conta

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/handlers/api/apierr"
	"app/juridico/apikey"
	"app/juridico/domain"
	appmw "app/middleware"
	"app/services"
	"app/support/buildinfo"
)

func Show(r *web.Request) *web.Response {
	identidade := appmw.IdentidadeFrom(r)
	if identidade == nil {
		return apierr.JSON(r, http.StatusUnauthorized, "nao_autorizado",
			"Envie uma chave válida no cabeçalho X-API-Key.")
	}

	build := buildinfo.Current()
	reiniciaEm := apikey.InicioDoProximoMesBrasil(date.Now(r)).Format(time.RFC3339)

	if identidade.EhInterna || identidade.LimiteMensal == nil {
		return web.JSON(domain.RespostaConta{
			OK:              true,
			VersaoAPI:       build.Versao,
			Commit:          build.Commit,
			Cliente:         identidade.NomeCliente,
			Plano:           "interno",
			UsadoNoMes:      0,
			ReiniciaEm:      reiniciaEm,
			LimitePorMinuto: int(identidade.LimitePorMinuto),
		})
	}

	usado, err := services.From(r).APIKeys.ObterConsumoMes(r, identidade.ClienteID)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao obter consumo da conta.")
	}

	limite := int(*identidade.LimiteMensal)
	usadoInt := int(usado)
	restante := max(0, limite-usadoInt)

	return web.JSON(domain.RespostaConta{
		OK:              true,
		VersaoAPI:       build.Versao,
		Commit:          build.Commit,
		Cliente:         identidade.NomeCliente,
		Plano:           identidade.Plano,
		LimiteMensal:    &limite,
		UsadoNoMes:      usadoInt,
		Restante:        &restante,
		ReiniciaEm:      reiniciaEm,
		LimitePorMinuto: int(identidade.LimitePorMinuto),
	})
}
