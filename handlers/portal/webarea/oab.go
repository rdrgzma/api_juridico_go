package webarea

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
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

type oabProcessosInput struct {
	UF       string `json:"uf"`
	Numero   string `json:"numero"`
	Dias     int    `json:"dias"`
	Tribunal string `json:"tribunal"`
}

type oabPublicacoesInput struct {
	UF      string `json:"uf"`
	Numero  string `json:"numero"`
	Dias    int    `json:"dias"`
	Paginas int    `json:"paginas"`
}

func OABPage(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	cota, err := cotaProps(r, cliente)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Web/OAB", inertia.Props{
		"cliente": cliente,
		"cota":    cota,
	})
}

func BuscarProcessosOAB(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[oabProcessosInput]()
	if err != nil {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Dados inválidos para busca por OAB.")
	}

	uf := strings.ToUpper(strings.TrimSpace(input.UF))
	numero := strings.ToUpper(strings.TrimSpace(input.Numero))
	if !ufsValidas[uf] {
		return erroJSON(http.StatusUnprocessableEntity, "uf_invalida", fmt.Sprintf("UF desconhecida: %s", uf))
	}
	if numero == "" {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe o número da inscrição na OAB.")
	}

	dias := input.Dias
	if dias == 0 {
		dias = 30
	}
	if dias < 1 || dias > 365 {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Período em dias deve estar entre 1 e 365.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:oab.processos", "/portal/web/oab/processos", true, func() *web.Response {
		resumos, err := services.From(r).Orquestrador.BuscarPorOAB(r, numero, uf, strings.TrimSpace(input.Tribunal), dias)
		if err != nil {
			return mapFonteErro(err)
		}

		if resumos == nil {
			resumos = []domain.ResumoProcesso{}
		}

		return web.JSON(domain.RespostaOABProcessos{
			OK:          true,
			OAB:         fmt.Sprintf("OAB/%s %s", uf, numero),
			PeriodoDias: dias,
			Total:       len(resumos),
			Processos:   resumos,
		})
	})
}

func BuscarPublicacoesOAB(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[oabPublicacoesInput]()
	if err != nil {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Dados inválidos para busca de publicações.")
	}

	uf := strings.ToUpper(strings.TrimSpace(input.UF))
	numero := strings.ToUpper(strings.TrimSpace(input.Numero))
	if !ufsValidas[uf] {
		return erroJSON(http.StatusUnprocessableEntity, "uf_invalida", fmt.Sprintf("UF desconhecida: %s", uf))
	}
	if numero == "" {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe o número da inscrição na OAB.")
	}

	dias := input.Dias
	if dias == 0 {
		dias = 7
	}
	if dias < 1 || dias > 90 {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Período em dias deve estar entre 1 e 90.")
	}

	paginas := input.Paginas
	if paginas == 0 {
		paginas = 1
	}
	if paginas < 1 || paginas > 20 {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Quantidade de páginas deve estar entre 1 e 20.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:oab.publicacoes", "/portal/web/oab/publicacoes", true, func() *web.Response {
		fim := date.Now(r).UTC()
		inicio := fim.AddDate(0, 0, -dias)

		pubs, err := services.From(r).Orquestrador.PublicacoesPorOAB(r, numero, uf, inicio, fim, paginas)
		if err != nil {
			return mapFonteErro(err)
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
	})
}
