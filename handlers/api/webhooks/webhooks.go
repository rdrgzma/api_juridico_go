package webhooks

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/api/apierr"
	appmw "app/middleware"
	"app/services"
)

type registrarInput struct {
	TipoAlvo   string   `json:"tipo_alvo"`
	Alvo       string   `json:"alvo"`
	URLDestino string   `json:"url_destino"`
	Segredo    string   `json:"segredo"`
	Eventos    []string `json:"eventos"`
}

type testarInput struct {
	URLDestino string `json:"url_destino"`
	Segredo    string `json:"segredo"`
	Evento     string `json:"evento"`
	Alvo       string `json:"alvo"`
	EnviarHTTP bool   `json:"enviar_http"`
}

func Index(r *web.Request) *web.Response {
	var clienteID int64
	if id := appmw.IdentidadeFrom(r); id != nil {
		clienteID = id.ClienteID
	}

	lista, err := services.From(r).Webhooks.Listar(r, clienteID)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao listar webhooks.")
	}

	return web.JSON(map[string]any{
		"ok":       true,
		"total":    len(lista),
		"webhooks": lista,
	})
}

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[registrarInput]()
	if err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida", "Corpo JSON inválido.")
	}

	var clienteID int64
	if id := appmw.IdentidadeFrom(r); id != nil {
		clienteID = id.ClienteID
	}

	sub, err := services.From(r).Webhooks.Registrar(r, clienteID, body.TipoAlvo, body.Alvo, body.URLDestino, body.Segredo, body.Eventos)
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "webhook_invalido", err.Error())
	}

	return web.Created(map[string]any{
		"ok":      true,
		"webhook": sub,
	})
}

func Destroy(r *web.Request) *web.Response {
	idWebhook := r.PathValue("id")
	var clienteID int64
	if id := appmw.IdentidadeFrom(r); id != nil {
		clienteID = id.ClienteID
	}

	ok, err := services.From(r).Webhooks.Remover(r, clienteID, idWebhook)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao remover webhook.")
	}
	if !ok {
		return apierr.JSON(r, http.StatusNotFound, "webhook_nao_encontrado", "Inscrição de webhook não encontrada.")
	}

	return web.JSON(map[string]any{
		"ok":       true,
		"removido": idWebhook,
	})
}

func Testar(r *web.Request) *web.Response {
	var body testarInput
	_ = r.BindInto(&body)

	evt, statusHTTP, err := services.From(r).Webhooks.DispararTeste(r, body.URLDestino, body.Segredo, body.Evento, body.Alvo, body.EnviarHTTP)
	if err != nil {
		return apierr.JSON(r, http.StatusBadGateway, "falha_envio_webhook", err.Error())
	}

	return web.JSON(map[string]any{
		"ok":          true,
		"status_http": statusHTTP,
		"payload":     evt,
	})
}
