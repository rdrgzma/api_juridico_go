package models

import "time"

type Uso struct {
	ID        int64     `json:"id"`
	ClienteID *int64    `json:"cliente_id"`
	ChaveID   *int64    `json:"chave_id"`
	Momento   time.Time `json:"momento"`
	Metodo    string    `json:"metodo" db:",default"`
	Rota      string    `json:"rota" db:",default"`
	Caminho   string    `json:"caminho" db:",default"`
	Status    *int64    `json:"status"`
	Ms        *int64    `json:"ms"`
	IP        string    `json:"ip" db:",default"`
	Cobravel  bool      `json:"cobravel" db:",default"`
	Cobrado   bool      `json:"cobrado" db:",default"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
	Chave   *Chave   `json:"chave,omitzero" model:"belongs_to"`
}

func (Uso) TableName() string {
	return "usos"
}
