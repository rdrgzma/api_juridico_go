package oab

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/handlers/api/apierr"
	"app/juridico/domain"
	"app/services"
)

var ufsValidas = map[string]bool{
	"AC": true, "AL": true, "AM": true, "AP": true, "BA": true, "CE": true,
	"DF": true, "ES": true, "GO": true, "MA": true, "MG": true, "MS": true,
	"MT": true, "PA": true, "PB": true, "PE": true, "PI": true, "PR": true,
	"RJ": true, "RN": true, "RO": true, "RR": true, "RS": true, "SC": true,
	"SE": true, "SP": true, "TO": true,
}

type processosQuery struct {
	Dias     string `json:"dias"`
	Tribunal string `json:"tribunal"`
}

type publicacoesQuery struct {
	Dias    string `json:"dias"`
	Paginas string `json:"paginas"`
}

func Processos(r *web.Request) *web.Response {
	uf := strings.ToUpper(strings.TrimSpace(r.PathValue("uf")))
	numero := strings.ToUpper(strings.TrimSpace(r.PathValue("numero")))

	if !ufsValidas[uf] {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "uf_invalida", fmt.Sprintf("UF desconhecida: %s", uf))
	}

	q, _ := r.Query[processosQuery]()
	dias := 30
	if q.Dias != "" {
		v, err := strconv.Atoi(q.Dias)
		if err != nil || v < 1 || v > 365 {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida",
				"Parâmetro 'dias' deve ser um inteiro entre 1 e 365.")
		}
		dias = v
	}

	resumos, err := services.From(r).Orquestrador.BuscarPorOAB(r, numero, uf, strings.TrimSpace(q.Tribunal), dias)
	if err != nil {
		return mapSourceError(r, err)
	}

	return web.JSON(domain.RespostaOABProcessos{
		OK:          true,
		OAB:         fmt.Sprintf("OAB/%s %s", uf, numero),
		PeriodoDias: dias,
		Total:       len(resumos),
		Processos:   resumos,
	})
}

func Publicacoes(r *web.Request) *web.Response {
	uf := strings.ToUpper(strings.TrimSpace(r.PathValue("uf")))
	numero := strings.ToUpper(strings.TrimSpace(r.PathValue("numero")))

	if !ufsValidas[uf] {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "uf_invalida", fmt.Sprintf("UF desconhecida: %s", uf))
	}

	q, _ := r.Query[publicacoesQuery]()
	dias := 7
	if q.Dias != "" {
		v, err := strconv.Atoi(q.Dias)
		if err != nil || v < 1 || v > 90 {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida",
				"Parâmetro 'dias' deve ser um inteiro entre 1 e 90.")
		}
		dias = v
	}

	paginas := 1
	if q.Paginas != "" {
		v, err := strconv.Atoi(q.Paginas)
		if err != nil || v < 1 || v > 20 {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida",
				"Parâmetro 'paginas' deve ser um inteiro entre 1 e 20.")
		}
		paginas = v
	}

	fim := date.Now(r).UTC()
	inicio := fim.AddDate(0, 0, -dias)

	pubs, err := services.From(r).Orquestrador.PublicacoesPorOAB(r, numero, uf, inicio, fim, paginas)
	if err != nil {
		return mapSourceError(r, err)
	}

	if pubs == nil {
		pubs = []domain.Publicacao{}
	}

	return web.JSON(domain.RespostaOABPublicacoes{
		OK:          true,
		OAB:         fmt.Sprintf("OAB/%s %s", uf, numero),
		Inicio:      inicio.Format("2006-01-02"),
		Fim:         fim.Format("2006-01-02"),
		Total:       len(pubs),
		Publicacoes: pubs,
	})
}

func mapSourceError(r *web.Request, err error) *web.Response {
	var apiErr *domain.ErroAPI
	if errors.Is(err, domain.ErrFonteIndisponivel) || (errors.As(err, &apiErr) && apiErr.Status == http.StatusServiceUnavailable) {
		return apierr.JSON(r, http.StatusServiceUnavailable, "fonte_indisponivel",
			"A fonte do DJEN não respondeu. Tente de novo em instantes.").
			WithHeader("Retry-After", "30")
	}

	return apierr.JSON(r, http.StatusBadGateway, "falha_na_fonte",
		"A fonte do CNJ devolveu uma resposta inesperada.")
}
