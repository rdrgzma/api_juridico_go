package models

import "time"

type CRMToken struct {
	ID         int64      `json:"id"`
	Nome       string     `json:"nome"`
	Prefixo    string     `json:"prefixo"`
	Hash       string     `json:"-"`
	UltimoUso  *time.Time `json:"ultimo_uso"`
	RevogadoEm *time.Time `json:"revogado_em"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (CRMToken) TableName() string {
	return "crm_tokens"
}
