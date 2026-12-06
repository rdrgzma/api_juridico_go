package models

import "time"

type Evento struct {
	ID        int64     `json:"id"`
	Momento   time.Time `json:"momento"`
	UserID    *int64    `json:"user_id"`
	UserEmail string    `json:"user_email" db:",default"`
	Acao      string    `json:"acao"`
	Alvo      string    `json:"alvo" db:",default"`
	Detalhe   string    `json:"detalhe" db:",default"`
	IP        string    `json:"ip" db:",default"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (Evento) TableName() string {
	return "eventos"
}
