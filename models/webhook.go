package models

import (
	"time"

	"go.laravel.com/db"
)

type Webhook struct {
	ID         int64             `json:"id"`
	PublicID   string            `json:"public_id"`
	ClienteID  *int64            `json:"cliente_id"`
	TipoAlvo   string            `json:"tipo_alvo"`
	Alvo       string            `json:"alvo"`
	URLDestino string            `json:"url_destino"`
	Segredo    string            `json:"-" db:",default"`
	Eventos    db.JSON[[]string] `json:"eventos"`
	Ativo      bool              `json:"ativo"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
}

func (Webhook) TableName() string {
	return "webhooks"
}
