package models

import "time"

type ConfiguracaoProxy struct {
	ID               int64     `json:"id"`
	Provedor         string    `json:"provedor" db:",default"`
	Ativo            bool      `json:"ativo"`
	Modo             string    `json:"modo" db:",default"`
	Host             string    `json:"host" db:",default"`
	PortaRotativa    int64     `json:"porta_rotativa" db:",default"`
	PortaInicial     int64     `json:"porta_inicial" db:",default"`
	QuantidadePortas int64     `json:"quantidade_portas" db:",default"`
	Login            string    `json:"login" db:",default"`
	Senha            string    `json:"-"`
	Pais             string    `json:"pais" db:",default"`
	ParametrosExtra  string    `json:"parametros_extra" db:",default"`
	Paralelo         int64     `json:"paralelo" db:",default"`
	ProxiesExtras    string    `json:"proxies_extras" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (ConfiguracaoProxy) TableName() string {
	return "configuracoes_proxy"
}
