package mni

import "strings"

type TribunalMNIOpcao struct {
	Tribunal          string   `json:"tribunal"`
	Nome              string   `json:"nome"`
	Sistema           string   `json:"sistema"` // "eproc" ou "pje"
	EndpointPrincipal string   `json:"endpoint_principal"`
	EndpointsExtras   []string `json:"endpoints_extras,omitempty"`
}

var catalogoOficial = []TribunalMNIOpcao{
	{
		Tribunal:          "TJRS",
		Nome:              "Tribunal de Justiça do Rio Grande do Sul (eproc 1º e 2º Grau)",
		Sistema:           "eproc",
		EndpointPrincipal: "https://eproc1g.tjrs.jus.br/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2",
		EndpointsExtras:   []string{"https://eproc2g.tjrs.jus.br/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2"},
	},
	{
		Tribunal:          "TRF4",
		Nome:              "Tribunal Regional Federal da 4ª Região (RS/SC/PR — eproc)",
		Sistema:           "eproc",
		EndpointPrincipal: "https://eproc.trf4.jus.br/eproc2trf4/ws/controlador_ws.php?srv=intercomunicacao2.2",
	},
	{
		Tribunal:          "TJSC",
		Nome:              "Tribunal de Justiça de Santa Catarina (eproc 1º e 2º Grau)",
		Sistema:           "eproc",
		EndpointPrincipal: "https://eproc1g.tjsc.jus.br/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2",
		EndpointsExtras:   []string{"https://eproc2g.tjsc.jus.br/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2"},
	},
	{
		Tribunal:          "TRF2",
		Nome:              "Tribunal Regional Federal da 2ª Região (RJ/ES — eproc)",
		Sistema:           "eproc",
		EndpointPrincipal: "https://eproc.trf2.jus.br/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2",
	},
	{
		Tribunal:          "TJTO",
		Nome:              "Tribunal de Justiça do Tocantins (eproc)",
		Sistema:           "eproc",
		EndpointPrincipal: "https://eproc1.tjto.jus.br/eprocV2_prod_1grau/ws/controlador_ws.php?srv=intercomunicacao2.2",
	},
	{
		Tribunal:          "TRF1",
		Nome:              "Tribunal Regional Federal da 1ª Região (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje1g.trf1.jus.br/pje/intercomunicacao",
		EndpointsExtras:   []string{"https://pje2g.trf1.jus.br/pje/intercomunicacao"},
	},
	{
		Tribunal:          "TRF3",
		Nome:              "Tribunal Regional Federal da 3ª Região (SP/MS — PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje1g.trf3.jus.br/pje/intercomunicacao",
		EndpointsExtras:   []string{"https://pje2g.trf3.jus.br/pje/intercomunicacao"},
	},
	{
		Tribunal:          "TRF5",
		Nome:              "Tribunal Regional Federal da 5ª Região (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.trf5.jus.br/pje/intercomunicacao",
	},
	{
		Tribunal:          "TRF6",
		Nome:              "Tribunal Regional Federal da 6ª Região (MG — PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje1g.trf6.jus.br/pje/intercomunicacao",
	},
	{
		Tribunal:          "TJDFT",
		Nome:              "Tribunal de Justiça do Distrito Federal e Territórios (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjdft.jus.br/pje/intercomunicacao",
	},
	{
		Tribunal:          "TJMG",
		Nome:              "Tribunal de Justiça de Minas Gerais (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjmg.jus.br/pje/intercomunicacao",
	},
	{
		Tribunal:          "TJBA",
		Nome:              "Tribunal de Justiça da Bahia (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjba.jus.br/pje/intercomunicacao",
	},
	{
		Tribunal:          "TJPE",
		Nome:              "Tribunal de Justiça de Pernambuco (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjpe.jus.br/1g/intercomunicacao",
	},
	{
		Tribunal:          "TJCE",
		Nome:              "Tribunal de Justiça do Ceará (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjce.jus.br/pje1grau/intercomunicacao",
	},
	{
		Tribunal:          "TJES",
		Nome:              "Tribunal de Justiça do Espírito Santo (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjes.jus.br/pje/intercomunicacao",
	},
	{
		Tribunal:          "TJPB",
		Nome:              "Tribunal de Justiça da Paraíba (PJe)",
		Sistema:           "pje",
		EndpointPrincipal: "https://pje.tjpb.jus.br/pje/intercomunicacao",
	},
}

func CatalogoTribunais() []TribunalMNIOpcao {
	out := make([]TribunalMNIOpcao, len(catalogoOficial))
	copy(out, catalogoOficial)
	return out
}

func BuscarOpcaoTribunal(sigla string) (TribunalMNIOpcao, bool) {
	alvo := strings.ToUpper(strings.TrimSpace(sigla))
	for _, item := range catalogoOficial {
		if item.Tribunal == alvo {
			return item, true
		}
	}
	return TribunalMNIOpcao{}, false
}

func ResolverEndpoints(tribunal, endpointCustom string) []string {
	custom := strings.TrimSpace(endpointCustom)
	op, ok := BuscarOpcaoTribunal(tribunal)
	var lista []string
	if custom != "" {
		lista = append(lista, custom)
	} else if ok && op.EndpointPrincipal != "" {
		lista = append(lista, op.EndpointPrincipal)
	}
	if ok {
		for _, ex := range op.EndpointsExtras {
			if ex != "" && ex != custom {
				lista = append(lista, ex)
			}
		}
	}
	return lista
}
