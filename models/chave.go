package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Chave struct {
	ID         int64      `json:"id"`
	ClienteID  int64      `json:"cliente_id"`
	Nome       string     `json:"nome" db:",default"`
	Prefixo    string     `json:"prefixo"`
	Hash       string     `json:"-"`
	RevogadaEm *time.Time `json:"revogada_em"`
	UltimoUso  *time.Time `json:"ultimo_uso"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
}

func (Chave) TableName() string {
	return "chaves"
}

func (c *Chave) IsAtiva() bool {
	return c != nil && c.RevogadaEm == nil
}

func ManageChave(chave *Chave) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin() {
			return auth.Allow(true)
		}
		return auth.Allow(user.IsCliente() && user.ClienteID != nil && *user.ClienteID == chave.ClienteID)
	}
}
