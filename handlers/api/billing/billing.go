package billing

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api/apierr"
	"app/models"
)

type webhookBillingPayload struct {
	Event          string `json:"event"`
	ExternalID     string `json:"external_id"`
	SubscriptionID string `json:"subscription_id"`
	CustomerEmail  string `json:"customer_email"`
	PlanoSlug      string `json:"plano_slug"`
	Status         string `json:"status"`
}

// Webhook recebe notificações de gateways de pagamento (Asaas, Stripe, Mercado Pago).
// Protegido por BILLING_WEBHOOK_SECRET via cabeçalho X-Billing-Secret ou Bearer.
func Webhook(r *web.Request) *web.Response {
	provider := strings.ToLower(strings.TrimSpace(r.PathValue("provider")))
	if provider == "" {
		provider = "asaas"
	}

	var body webhookBillingPayload
	if err := r.BindInto(&body); err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "payload_invalido", "JSON de webhook de cobrança inválido.")
	}

	extID := strings.TrimSpace(body.ExternalID)
	if extID == "" {
		extID = strings.TrimSpace(body.SubscriptionID)
	}

	var assinatura models.Assinatura
	var err error
	if extID != "" {
		assinatura, err = model.Query[models.Assinatura]().WhereEq("external_id", extID).First(r)
	}
	if err != nil && !db.IsNotFound(err) {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao consultar assinatura.")
	}

	now := date.Now(r).UTC()
	evt := strings.ToLower(strings.TrimSpace(body.Event + " " + body.Status))

	var cliente models.Cliente
	var cliErr error
	if assinatura.ID > 0 {
		cliente, cliErr = model.Find[models.Cliente](r, assinatura.ClienteID)
	} else if email := strings.ToLower(strings.TrimSpace(body.CustomerEmail)); email != "" {
		cliente, cliErr = model.Query[models.Cliente]().WhereEq("email", email).First(r)
	} else {
		return apierr.JSON(r, http.StatusNotFound, "assinatura_nao_encontrada", "Assinatura ou cliente não localizado.")
	}
	if cliErr != nil {
		return apierr.JSON(r, http.StatusNotFound, "cliente_nao_encontrado", "Cliente não encontrado.")
	}

	if strings.Contains(evt, "paid") || strings.Contains(evt, "confirmed") || strings.Contains(evt, "active") || strings.Contains(evt, "approved") {
		cliente.Ativo = true
		if body.PlanoSlug != "" {
			if pl, _ := actions.BuscarPlanoPorSlug(r, body.PlanoSlug); pl != nil {
				_ = actions.TransferirClienteParaPlano(r, &cliente, *pl, true, true)
			}
		} else {
			_ = model.Save(r, &cliente)
		}
		if assinatura.ID > 0 {
			assinatura.Status = "ativa"
			assinatura.PagoEm = &now
			_ = model.Save(r, &assinatura)
		}
		actions.RegistrarEvento(r, nil, "billing_pago", fmt.Sprintf("cliente:%d", cliente.ID),
			fmt.Sprintf("Pagamento confirmado via %s (plano=%s)", provider, cliente.Plano), r.IP())
	} else if strings.Contains(evt, "canceled") || strings.Contains(evt, "overdue") || strings.Contains(evt, "suspended") {
		cliente.Ativo = false
		_ = model.Save(r, &cliente)
		if assinatura.ID > 0 {
			assinatura.Status = "suspensa"
			_ = model.Save(r, &assinatura)
		}
		actions.RegistrarEvento(r, nil, "billing_suspenso", fmt.Sprintf("cliente:%d", cliente.ID),
			fmt.Sprintf("Assinatura suspensa/cancelada via %s", provider), r.IP())
	}

	return web.JSON(map[string]any{
		"ok":         true,
		"provider":   provider,
		"cliente_id": cliente.ID,
		"ativo":      cliente.Ativo,
	})
}
