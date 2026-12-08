package processos

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api/apierr"
	appmw "app/middleware"
	"app/juridico/cnj"
	"app/juridico/domain"
	"app/services"
)

type processoQuery struct {
	Modo        string `json:"modo"`
	Publicacoes string `json:"publicacoes"`
}

type consultarInput struct {
	NumeroProcesso string `json:"numero_processo"`
	Numero         string `json:"numero"`
	Modo           string `json:"modo"`
	Publicacoes    *bool  `json:"publicacoes"`
}

func Exists(r *web.Request) *web.Response {
	numero := r.PathValue("numero")
	parsed := cnj.Parse(numero)
	if !parsed.Valido {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "numero_invalido",
			"Número fora do padrão CNJ (NNNNNNN-DD.AAAA.J.TR.OOOO) ou com dígito verificador errado.")
	}

	achou, fonte, err := services.From(r).Orquestrador.Existe(r, parsed.Formatado)
	if err != nil {
		return mapSourceError(r, err)
	}

	return web.JSON(domain.RespostaExiste{
		OK:     true,
		Numero: parsed.Formatado,
		Existe: achou,
		Fonte:  fonte,
	})
}

func Show(r *web.Request) *web.Response {
	numero := r.PathValue("numero")
	parsed := cnj.Parse(numero)
	if !parsed.Valido {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "numero_invalido",
			"Número fora do padrão CNJ (NNNNNNN-DD.AAAA.J.TR.OOOO) ou com dígito verificador errado.")
	}

	q, err := r.Query[processoQuery]()
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida", "Parâmetros de consulta inválidos.")
	}

	modo := strings.ToLower(strings.TrimSpace(q.Modo))
	if modo == "" {
		modo = "completo"
	}
	if modo != "completo" && modo != "rapido" {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida",
			"Modo inválido. Valores aceitos: 'completo', 'rapido'.")
	}

	comPublicacoes := true
	pubParam := strings.ToLower(strings.TrimSpace(q.Publicacoes))
	if pubParam == "false" || pubParam == "0" || pubParam == "nao" || pubParam == "não" {
		comPublicacoes = false
	}

	return consultar(r, parsed.Formatado, comPublicacoes, modo)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[consultarInput]()
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida",
			"Corpo da requisição deve ser um JSON válido contendo 'numero_processo'.")
	}

	numero := input.NumeroProcesso
	if numero == "" {
		numero = input.Numero
	}

	parsed := cnj.Parse(numero)
	if !parsed.Valido {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "numero_invalido",
			"Número fora do padrão CNJ (NNNNNNN-DD.AAAA.J.TR.OOOO) ou com dígito verificador errado.")
	}

	modo := strings.ToLower(strings.TrimSpace(input.Modo))
	if modo == "" {
		modo = "completo"
	}
	if modo != "completo" && modo != "rapido" {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida",
			"Modo inválido. Valores aceitos: 'completo', 'rapido'.")
	}

	comPublicacoes := true
	if input.Publicacoes != nil {
		comPublicacoes = *input.Publicacoes
	}

	return consultar(r, parsed.Formatado, comPublicacoes, modo)
}

func consultar(r *web.Request, numeroFormatado string, comPublicacoes bool, modo string) *web.Response {
	inicio := time.Now()
	var clienteID int64
	if id := appmw.IdentidadeFrom(r); id != nil {
		clienteID = id.ClienteID
	}
	proc, avisos, rastro, err := actions.ConsultarProcessoPriorizandoMNIRastreado(r, clienteID, numeroFormatado, comPublicacoes, modo)
	if err != nil {
		if errors.Is(err, domain.ErrNumeroInvalido) {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "numero_invalido", "Número fora do padrão CNJ.")
		}
		return mapSourceError(r, err)
	}

	if proc == nil {
		if len(avisos) > 0 {
			return apierr.JSON(r, http.StatusServiceUnavailable, "fonte_indisponivel", strings.Join(avisos, " ")).
				WithHeader("Retry-After", "30")
		}
		return apierr.JSON(r, http.StatusNotFound, "processo_nao_encontrado",
			"O processo não aparece no DataJud nem no DJEN. Se foi distribuído agora, tente de novo mais tarde; processo em segredo de justiça não é publicado.")
	}

	if id := appmw.IdentidadeFrom(r); id != nil && id.ClienteID > 0 {
		actions.SincronizarMovimentacoesDeConsulta(r, id.ClienteID, proc)
	}

	return web.JSON(domain.RespostaProcesso{
		OK:              true,
		ConsultadoEm:    date.Now(r).UTC().Format(time.RFC3339),
		TempoMs:         time.Since(inicio).Milliseconds(),
		Avisos:          avisos,
		Rastreabilidade: rastro,
		Processo:        *proc,
	})
}

func mapSourceError(r *web.Request, err error) *web.Response {
	var apiErr *domain.ErroAPI
	if errors.Is(err, domain.ErrFonteIndisponivel) || (errors.As(err, &apiErr) && apiErr.Status == http.StatusServiceUnavailable) {
		return apierr.JSON(r, http.StatusServiceUnavailable, "fonte_indisponivel",
			"A fonte do CNJ não respondeu. Tente de novo em instantes.").
			WithHeader("Retry-After", "30")
	}

	return apierr.JSON(r, http.StatusBadGateway, "falha_na_fonte",
		"A fonte do CNJ devolveu uma resposta inesperada.")
}
