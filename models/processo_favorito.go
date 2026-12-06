package models

import "time"

type ProcessoFavorito struct {
	ID                 int64     `json:"id"`
	ClienteID          int64     `json:"cliente_id"`
	NumeroProcesso     string    `json:"numero_processo"`
	Apelido            string    `json:"apelido" db:",default"`
	Tribunal           string    `json:"tribunal" db:",default"`
	UltimaMovimentacao string    `json:"ultima_movimentacao" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (ProcessoFavorito) TableName() string {
	return "processos_favoritos"
}
