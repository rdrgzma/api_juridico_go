package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func ObterConfiguracaoBilling(ctx context.Context) models.ConfiguracaoBilling {
	cfg, err := model.Query[models.ConfiguracaoBilling]().OrderBy("id").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		cfg = models.ConfiguracaoBilling{}
	}
	if cfg.ProvedorPadrao == "" {
		if envProv := strings.TrimSpace(os.Getenv("BILLING_DEFAULT_PROVIDER")); envProv != "" {
			cfg.ProvedorPadrao = envProv
		} else {
			cfg.ProvedorPadrao = "asaas"
		}
	}
	if cfg.AsaasAmbiente == "" {
		cfg.AsaasAmbiente = "sandbox"
	}
	if cfg.AsaasAPIKey == "" {
		cfg.AsaasAPIKey = strings.TrimSpace(os.Getenv("ASAAS_API_KEY"))
	}
	if cfg.AsaasWebhookToken == "" {
		cfg.AsaasWebhookToken = strings.TrimSpace(os.Getenv("BILLING_WEBHOOK_SECRET"))
	}
	if cfg.StripeSecretKey == "" {
		cfg.StripeSecretKey = strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY"))
	}
	if cfg.StripeWebhookSecret == "" {
		cfg.StripeWebhookSecret = strings.TrimSpace(os.Getenv("BILLING_WEBHOOK_SECRET"))
	}
	return cfg
}

func asaasBaseURL(ambiente string) string {
	if strings.ToLower(strings.TrimSpace(ambiente)) == "producao" {
		return "https://api.asaas.com/v3"
	}
	return "https://sandbox.asaas.com/api/v3"
}

func TestarAsaas(cfg models.ConfiguracaoBilling) (bool, string) {
	if strings.TrimSpace(cfg.AsaasAPIKey) == "" {
		return false, "Chave da API Asaas não informada."
	}
	req, err := http.NewRequest(http.MethodGet, asaasBaseURL(cfg.AsaasAmbiente)+"/myAccount/commercialInfo", nil)
	if err != nil {
		return false, err.Error()
	}
	req.Header.Set("access_token", cfg.AsaasAPIKey)
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return false, "Erro de rede ao conectar no Asaas: " + err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, fmt.Sprintf("Conexão Asaas (%s) validada com sucesso (HTTP %d).", cfg.AsaasAmbiente, resp.StatusCode)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	return false, fmt.Sprintf("Asaas retornou HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

func TestarStripe(cfg models.ConfiguracaoBilling) (bool, string) {
	if strings.TrimSpace(cfg.StripeSecretKey) == "" {
		return false, "Secret Key do Stripe não informada."
	}
	req, err := http.NewRequest(http.MethodGet, "https://api.stripe.com/v1/balance", nil)
	if err != nil {
		return false, err.Error()
	}
	req.SetBasicAuth(cfg.StripeSecretKey, "")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return false, "Erro de rede ao conectar no Stripe: " + err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, fmt.Sprintf("Conexão Stripe validada com sucesso (HTTP %d).", resp.StatusCode)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
	return false, fmt.Sprintf("Stripe retornou HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
}

type GatewayChargeResult struct {
	ExternalID   string
	InvoiceURL   string
	BoletoURL    string
	PixCopiaCola string
}

func GerarCobrancaAsaas(
	ctx context.Context,
	cfg models.ConfiguracaoBilling,
	cliente *models.Cliente,
	valorCentavos int64,
	vencimento time.Time,
	descricao string,
) (GatewayChargeResult, error) {
	return GerarCobrancaAsaasDetalhada(ctx, cfg, cliente, valorCentavos, vencimento, descricao, "UNDEFINED", "")
}

func GerarCobrancaAsaasDetalhada(
	ctx context.Context,
	cfg models.ConfiguracaoBilling,
	cliente *models.Cliente,
	valorCentavos int64,
	vencimento time.Time,
	descricao string,
	billingType string,
	cpfCnpj string,
) (GatewayChargeResult, error) {
	if strings.TrimSpace(cfg.AsaasAPIKey) == "" {
		return GatewayChargeResult{}, fmt.Errorf("chave Asaas não configurada")
	}

	bType := strings.ToUpper(strings.TrimSpace(billingType))
	switch bType {
	case "PIX", "BOLETO", "CREDIT_CARD":
	default:
		bType = "UNDEFINED"
	}

	digitsDoc := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cpfCnpj)

	base := asaasBaseURL(cfg.AsaasAmbiente)
	httpClient := &http.Client{Timeout: 15 * time.Second}

	customerID := strings.TrimSpace(cliente.BillingCustomerID)
	if customerID == "" {
		custMap := map[string]any{
			"name":  cliente.Nome,
			"email": cliente.Email,
		}
		if len(digitsDoc) == 11 || len(digitsDoc) == 14 {
			custMap["cpfCnpj"] = digitsDoc
		}
		custPayload, _ := json.Marshal(custMap)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/customers", bytes.NewReader(custPayload))
		req.Header.Set("access_token", cfg.AsaasAPIKey)
		req.Header.Set("Content-Type", "application/json")
		resp, err := httpClient.Do(req)
		if err != nil {
			return GatewayChargeResult{}, err
		}
		rawCust, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		var custResp struct {
			ID     string `json:"id"`
			Errors []struct {
				Description string `json:"description"`
			} `json:"errors"`
		}
		_ = json.Unmarshal(rawCust, &custResp)
		if custResp.ID == "" {
			if len(custResp.Errors) > 0 && custResp.Errors[0].Description != "" {
				return GatewayChargeResult{}, fmt.Errorf("Asaas: %s", custResp.Errors[0].Description)
			}
			return GatewayChargeResult{}, fmt.Errorf("falha ao criar cliente no Asaas (HTTP %d)", resp.StatusCode)
		}
		customerID = custResp.ID
		cliente.BillingProvider = "asaas"
		cliente.BillingCustomerID = customerID
		_ = model.Save(ctx, cliente)
	}

	payPayload, _ := json.Marshal(map[string]any{
		"customer":    customerID,
		"billingType": bType,
		"value":       float64(valorCentavos) / 100.0,
		"dueDate":     vencimento.Format("2006-01-02"),
		"description": descricao,
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/payments", bytes.NewReader(payPayload))
	req.Header.Set("access_token", cfg.AsaasAPIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return GatewayChargeResult{}, err
	}
	rawPay, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	resp.Body.Close()

	var payResp struct {
		ID          string `json:"id"`
		InvoiceURL  string `json:"invoiceUrl"`
		BankSlipURL string `json:"bankSlipUrl"`
		Errors      []struct {
			Description string `json:"description"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(rawPay, &payResp); err != nil || payResp.ID == "" {
		if len(payResp.Errors) > 0 && payResp.Errors[0].Description != "" {
			return GatewayChargeResult{}, fmt.Errorf("Asaas: %s", payResp.Errors[0].Description)
		}
		return GatewayChargeResult{}, fmt.Errorf("falha ao criar cobrança no Asaas (HTTP %d)", resp.StatusCode)
	}

	pixCopiaCola := ""
	if bType == "PIX" || bType == "UNDEFINED" {
		pixReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/payments/"+payResp.ID+"/pixQrCode", nil)
		pixReq.Header.Set("access_token", cfg.AsaasAPIKey)
		if pixResp, pErr := httpClient.Do(pixReq); pErr == nil {
			if pixResp.StatusCode >= 200 && pixResp.StatusCode < 300 {
				var qr struct {
					Payload string `json:"payload"`
				}
				_ = json.NewDecoder(io.LimitReader(pixResp.Body, 8192)).Decode(&qr)
				pixCopiaCola = strings.TrimSpace(qr.Payload)
			}
			pixResp.Body.Close()
		}
	}

	return GatewayChargeResult{
		ExternalID:   payResp.ID,
		InvoiceURL:   payResp.InvoiceURL,
		BoletoURL:    payResp.BankSlipURL,
		PixCopiaCola: pixCopiaCola,
	}, nil
}

func GerarCheckoutStripe(
	ctx context.Context,
	cfg models.ConfiguracaoBilling,
	cliente *models.Cliente,
	valorCentavos int64,
	descricao string,
	successURL string,
	cancelURL string,
) (GatewayChargeResult, error) {
	if strings.TrimSpace(cfg.StripeSecretKey) == "" {
		return GatewayChargeResult{}, fmt.Errorf("chave Stripe não configurada")
	}

	form := url.Values{
		"mode":                                        {"payment"},
		"customer_email":                              {cliente.Email},
		"success_url":                                 {successURL},
		"cancel_url":                                  {cancelURL},
		"line_items[0][price_data][currency]":         {"brl"},
		"line_items[0][price_data][unit_amount]":      {fmt.Sprintf("%d", valorCentavos)},
		"line_items[0][price_data][product_data][name]": {descricao},
		"line_items[0][quantity]":                     {"1"},
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(form.Encode()))
	req.SetBasicAuth(cfg.StripeSecretKey, "")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return GatewayChargeResult{}, err
	}
	defer resp.Body.Close()

	var sess struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil || sess.ID == "" {
		return GatewayChargeResult{}, fmt.Errorf("falha ao criar Checkout Session no Stripe (HTTP %d)", resp.StatusCode)
	}

	return GatewayChargeResult{
		ExternalID: sess.ID,
		InvoiceURL: sess.URL,
	}, nil
}
