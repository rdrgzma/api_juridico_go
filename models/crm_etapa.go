package models

import "time"

type CRMEtapa struct {
	ID            int64     `json:"id"`
	Slug          string    `json:"slug"`
	Nome          string    `json:"nome"`
	Cor           string    `json:"cor" db:",default"`
	Ordem         int64     `json:"ordem" db:",default"`
	PadraoInicial bool      `json:"padrao_inicial"`
	EhConvertido  bool      `json:"eh_convertido"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (CRMEtapa) TableName() string {
	return "crm_etapas"
}
