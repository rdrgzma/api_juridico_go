package models

import "time"

type Assinatura struct {
	ID            int64      `json:"id"`
	ClienteID     int64      `json:"cliente_id"`
	PlanoSlug     string     `json:"plano_slug"`
	Provider      string     `json:"provider" db:",default"`
	ExternalID    string     `json:"external_id" db:",default"`
	CheckoutURL   string     `json:"checkout_url" db:",default"`
	Status        string     `json:"status" db:",default"`
	ValorCentavos int64      `json:"valor_centavos" db:",default"`
	PagoEm        *time.Time `json:"pago_em"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Assinatura) TableName() string {
	return "assinaturas"
}
