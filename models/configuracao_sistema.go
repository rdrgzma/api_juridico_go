package models

import "time"

type ConfiguracaoSistema struct {
	ID                  int64     `json:"id"`
	Timezone            string    `json:"timezone" db:",default"`
	FormatoData         string    `json:"formato_data" db:",default"`
	FormatoHora         string    `json:"formato_hora" db:",default"`
	ExibirSiglaFuso     bool      `json:"exibir_sigla_fuso"`
	OffsetMinutosAjuste int64     `json:"offset_minutos_ajuste" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (ConfiguracaoSistema) TableName() string {
	return "configuracoes_sistema"
}
