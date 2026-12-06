package billing

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func AsaasWebhook(r *web.Request) *web.Response {
	cfg := actions.ObterConfiguracaoBilling(r)
	if cfg.AsaasWebhookToken != "" {
		token := strings.TrimSpace(r.Request.Header.Get("asaas-access-token"))
		if token != cfg.AsaasWebhookToken {
			resp := web.JSON(map[string]any{"ok": false, "erro": "token inválido"})
			resp.Status = http.StatusUnauthorized
			return resp
		}
	}

	var payload struct {
		Event   string `json:"event"`
		Payment struct {
			ID string `json:"id"`
		} `json:"payment"`
	}
	if err := json.NewDecoder(r.Request.Body).Decode(&payload); err != nil {
		resp := web.JSON(map[string]any{"ok": false})
		resp.Status = http.StatusBadRequest
		return resp
	}

	if (payload.Event == "PAYMENT_RECEIVED" || payload.Event == "PAYMENT_CONFIRMED") && payload.Payment.ID != "" {
		if fatura, err := model.Query[models.Fatura]().WhereEq("external_id", payload.Payment.ID).First(r); err == nil {
			now := time.Now().UTC()
			fatura.Status = "pago"
			fatura.PagoEm = &now
			_ = model.Save(r, &fatura)
		}
	}

	return web.JSON(map[string]any{"ok": true})
}

func StripeWebhook(r *web.Request) *web.Response {
	var payload struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				ID string `json:"id"`
			} `json:"object"`
		} `json:"data"`
	}
	if err := json.NewDecoder(r.Request.Body).Decode(&payload); err != nil {
		resp := web.JSON(map[string]any{"ok": false})
		resp.Status = http.StatusBadRequest
		return resp
	}

	if (payload.Type == "checkout.session.completed" || payload.Type == "invoice.paid") && payload.Data.Object.ID != "" {
		if fatura, err := model.Query[models.Fatura]().WhereEq("external_id", payload.Data.Object.ID).First(r); err == nil {
			now := time.Now().UTC()
			fatura.Status = "pago"
			fatura.PagoEm = &now
			_ = model.Save(r, &fatura)
		}
	}

	return web.JSON(map[string]any{"ok": true})
}
