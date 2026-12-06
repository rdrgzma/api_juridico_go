package models

import "time"

type ConfiguracaoBilling struct {
	ID                  int64     `json:"id"`
	ProvedorPadrao      string    `json:"provedor_padrao" db:",default"`
	AsaasAmbiente       string    `json:"asaas_ambiente" db:",default"`
	AsaasAPIKey         string    `json:"asaas_api_key" db:",default"`
	AsaasWebhookToken   string    `json:"asaas_webhook_token" db:",default"`
	StripePublicKey     string    `json:"stripe_public_key" db:",default"`
	StripeSecretKey     string    `json:"stripe_secret_key" db:",default"`
	StripeWebhookSecret string    `json:"stripe_webhook_secret" db:",default"`
	WebhookURLBase      string    `json:"webhook_url_base" db:",default"`
	Ativo               bool      `json:"ativo"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (ConfiguracaoBilling) TableName() string {
	return "configuracoes_billing"
}

type Fatura struct {
	ID            int64      `json:"id"`
	ClienteID     int64      `json:"cliente_id"`
	AssinaturaID  *int64     `json:"assinatura_id"`
	PlanoSlug     string     `json:"plano_slug" db:",default"`
	Provider      string     `json:"provider" db:",default"`
	ExternalID    string     `json:"external_id" db:",default"`
	InvoiceURL    string     `json:"invoice_url" db:",default"`
	BoletoURL     string     `json:"boleto_url" db:",default"`
	PixCopiaCola  string     `json:"pix_copia_cola" db:",default"`
	ValorCentavos int64      `json:"valor_centavos" db:",default"`
	Status        string     `json:"status" db:",default"`
	Competencia   string     `json:"competencia" db:",default"`
	Descricao     string     `json:"descricao" db:",default"`
	VencimentoEm  *time.Time `json:"vencimento_em"`
	PagoEm        *time.Time `json:"pago_em"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Fatura) TableName() string {
	return "faturas"
}
