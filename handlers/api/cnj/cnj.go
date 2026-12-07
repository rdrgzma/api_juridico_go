package cnj

import (
	"go.laravel.com/web"

	"app/handlers/api/apierr"
	jurcnj "app/juridico/cnj"
	"app/juridico/domain"
)

func Show(r *web.Request) *web.Response {
	numero := r.PathValue("numero")
	if numero == "" {
		return apierr.JSON(r, 422, "numero_invalido", "Número CNJ obrigatório.")
	}

	parsed := jurcnj.Parse(numero)
	if !parsed.Valido {
		return web.JSON(domain.RespostaCNJ{
			OK:            true,
			Numero:        numero,
			NumeroDigitos: jurcnj.ApenasDigitos(numero),
			Valido:        false,
		})
	}

	return web.JSON(domain.RespostaCNJ{
		OK:            true,
		Numero:        parsed.Formatado,
		NumeroDigitos: parsed.Digitos,
		Valido:        true,
		Tribunal:      parsed.Tribunal,
		Segmento:      parsed.NomeSegmento,
		Ano:           parsed.Ano,
		OrigemCodigo:  parsed.OrigemCodigo,
		LinkTribunal:  jurcnj.GerarLinkTribunal(parsed.Formatado, parsed.Tribunal, "", parsed.OrigemCodigo),
	})
}
