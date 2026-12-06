package webarea

import (
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
	"app/services"
)

type registrarWebhookInput struct {
	TipoAlvo   string   `json:"tipo_alvo"`
	Alvo       string   `json:"alvo"`
	URLDestino string   `json:"url_destino"`
	Segredo    string   `json:"segredo"`
	Eventos    []string `json:"eventos"`
}

type testarWebhookInput struct {
	URLDestino string `json:"url_destino"`
	Segredo    string `json:"segredo"`
	Evento     string `json:"evento"`
	Alvo       string `json:"alvo"`
	EnviarHTTP bool   `json:"enviar_http"`
}

func WebhooksPage(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	lista, err := services.From(r).Webhooks.Listar(r, cliente.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Web/Webhooks", inertia.Props{
		"cliente":  cliente,
		"webhooks": lista,
	})
}

func StoreWebhook(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	body, err := r.Bind[registrarWebhookInput]()
	if err != nil {
		r.Session().Flash("erro", "Dados inválidos para criar webhook.")
		return web.RedirectRoute("portal.web.webhooks")
	}

	sub, err := services.From(r).Webhooks.Registrar(
		r,
		cliente.ID,
		body.TipoAlvo,
		body.Alvo,
		body.URLDestino,
		body.Segredo,
		body.Eventos,
	)
	if err != nil {
		r.Session().Flash("erro", err.Error())
		return web.RedirectRoute("portal.web.webhooks")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"webhook_criado",
		fmt.Sprintf("webhook:%s", sub.ID),
		fmt.Sprintf("Webhook %s (%s) registrado via Área Web", sub.TipoAlvo, sub.Alvo),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Webhook %s criado com sucesso para monitorar %s.", sub.ID, sub.Alvo))
	return web.RedirectRoute("portal.web.webhooks")
}

func DestroyWebhook(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	idWebhook := r.PathValue("id")
	ok, err := services.From(r).Webhooks.Remover(r, cliente.ID, idWebhook)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"webhook_removido",
		fmt.Sprintf("webhook:%s", idWebhook),
		"Inscrição de webhook removida via Área Web",
		r.IP(),
	)

	r.Session().Flash("toast", "Webhook removido com sucesso.")
	return web.RedirectRoute("portal.web.webhooks")
}

func TestarWebhook(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	var body testarWebhookInput
	_ = r.BindInto(&body)

	return portalctx.ExecutarComCota(r, cliente, "web:webhooks.testar", "/portal/web/webhooks/testar", false, func() *web.Response {
		evt, statusHTTP, err := services.From(r).Webhooks.DispararTeste(
			r,
			body.URLDestino,
			body.Segredo,
			body.Evento,
			body.Alvo,
			body.EnviarHTTP,
		)
		if err != nil {
			return erroJSON(http.StatusBadGateway, "falha_envio_webhook", err.Error())
		}

		return web.JSON(map[string]any{
			"ok":          true,
			"status_http": statusHTTP,
			"payload":     evt,
		})
	})
}
