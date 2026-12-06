package integracoes

import (
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateBillingInput struct {
	ProvedorPadrao      string `json:"provedor_padrao"`
	AsaasAmbiente       string `json:"asaas_ambiente"`
	AsaasAPIKey         string `json:"asaas_api_key"`
	AsaasWebhookToken   string `json:"asaas_webhook_token"`
	StripePublicKey     string `json:"stripe_public_key"`
	StripeSecretKey     string `json:"stripe_secret_key"`
	StripeWebhookSecret string `json:"stripe_webhook_secret"`
	WebhookURLBase      string `json:"webhook_url_base"`
	Ativo               bool   `json:"ativo"`
}

func Show(r *web.Request) *web.Response {
	cfg := actions.ObterConfiguracaoBilling(r)

	scheme := "https"
	if strings.HasPrefix(r.Request.Host, "localhost") || strings.HasPrefix(r.Request.Host, "127.0.0.1") || strings.HasSuffix(r.Request.Host, ".test") {
		scheme = "http"
	}
	baseURL := cfg.WebhookURLBase
	if strings.TrimSpace(baseURL) == "" {
		baseURL = fmt.Sprintf("%s://%s", scheme, r.Request.Host)
	}

	return inertia.Render("Admin/Integracoes", inertia.Props{
		"config": map[string]any{
			"provedor_padrao":       cfg.ProvedorPadrao,
			"asaas_ambiente":        cfg.AsaasAmbiente,
			"asaas_api_key":         cfg.AsaasAPIKey,
			"asaas_webhook_token":   cfg.AsaasWebhookToken,
			"stripe_public_key":     cfg.StripePublicKey,
			"stripe_secret_key":     cfg.StripeSecretKey,
			"stripe_webhook_secret": cfg.StripeWebhookSecret,
			"webhook_url_base":      cfg.WebhookURLBase,
			"ativo":                 cfg.Ativo,
		},
		"webhookUrls": map[string]string{
			"asaas":  strings.TrimRight(baseURL, "/") + "/v1/webhooks/asaas",
			"stripe": strings.TrimRight(baseURL, "/") + "/v1/webhooks/stripe",
		},
	})
}

func Update(r *web.Request) *web.Response {
	input, err := r.Bind[UpdateBillingInput]()
	if err != nil {
		return web.Fail(err)
	}

	cfg, findErr := model.Query[models.ConfiguracaoBilling]().OrderBy("id").First(r)
	isNew := db.IsNotFound(findErr)

	prov := strings.ToLower(strings.TrimSpace(input.ProvedorPadrao))
	if prov != "asaas" && prov != "stripe" && prov != "manual" {
		prov = "asaas"
	}
	amb := strings.ToLower(strings.TrimSpace(input.AsaasAmbiente))
	if amb != "producao" {
		amb = "sandbox"
	}

	cfg.ProvedorPadrao = prov
	cfg.AsaasAmbiente = amb
	cfg.AsaasAPIKey = strings.TrimSpace(input.AsaasAPIKey)
	cfg.AsaasWebhookToken = strings.TrimSpace(input.AsaasWebhookToken)
	cfg.StripePublicKey = strings.TrimSpace(input.StripePublicKey)
	cfg.StripeSecretKey = strings.TrimSpace(input.StripeSecretKey)
	cfg.StripeWebhookSecret = strings.TrimSpace(input.StripeWebhookSecret)
	cfg.WebhookURLBase = strings.TrimSpace(input.WebhookURLBase)
	cfg.Ativo = input.Ativo

	if isNew {
		if err := model.Create(r, &cfg); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Save(r, &cfg); err != nil {
			return web.Fail(err)
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"integracoes_billing_atualizadas",
		"configuracoes_billing",
		fmt.Sprintf("Gateways Asaas/Stripe atualizados (padrão=%s, asaas=%s)", cfg.ProvedorPadrao, cfg.AsaasAmbiente),
		r.IP(),
	)

	r.Session().Flash("toast", "Configurações de Asaas e Stripe salvas com sucesso.")
	return web.RedirectRoute("admin.integracoes.show")
}

func TestAsaas(r *web.Request) *web.Response {
	cfg := actions.ObterConfiguracaoBilling(r)
	ok, msg := actions.TestarAsaas(cfg)
	if ok {
		r.Session().Flash("toast", msg)
	} else {
		r.Session().Flash("erro", msg)
	}
	return web.RedirectRoute("admin.integracoes.show")
}

func TestStripe(r *web.Request) *web.Response {
	cfg := actions.ObterConfiguracaoBilling(r)
	ok, msg := actions.TestarStripe(cfg)
	if ok {
		r.Session().Flash("toast", msg)
	} else {
		r.Session().Flash("erro", msg)
	}
	return web.RedirectRoute("admin.integracoes.show")
}
