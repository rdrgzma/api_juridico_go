package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/numeric"
)

type StatusLead string

const (
	StatusLeadNovo        StatusLead = "novo"
	StatusLeadContatado   StatusLead = "contatado"
	StatusLeadQualificado StatusLead = "qualificado"
	StatusLeadConvertido  StatusLead = "convertido"
	StatusLeadPerdido     StatusLead = "perdido"
)

type CalculoSalvo struct {
	ID                 int64           `json:"id"`
	ClienteID          *int64          `json:"cliente_id"`
	ProcessoJuridicoID *int64          `json:"processo_juridico_id"`
	UUID               string          `json:"uuid"`
	HashValidacao     string          `json:"hash_validacao"`
	NumeroProcesso    *string         `json:"numero_processo"`
	DataAtualizacao   string          `json:"data_atualizacao"`
	IndexadorCodigo   string          `json:"indexador_codigo"`
	TotalGeral        numeric.Decimal `json:"total_geral"`
	PayloadRequisicao string          `json:"payload_requisicao"`
	ResultadoJSON     string          `json:"resultado_json"`
	LeadNome          *string         `json:"lead_nome"`
	LeadEmail         *string         `json:"lead_email"`
	LeadWhatsapp      *string         `json:"lead_whatsapp"`
	LeadOAB           *string         `json:"lead_oab"`
	StatusLead        StatusLead      `json:"status_lead" db:",default"`
	Origem            string          `json:"origem" db:",default"`
	Tags              *string         `json:"tags"`
	ObservacoesCRM    *string         `json:"observacoes_crm"`
	IPOrigem          *string         `json:"ip_origem"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
}

func (CalculoSalvo) TableName() string {
	return "calculos_salvos"
}

func ViewCalculoSalvo(calculo *CalculoSalvo) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin() {
			return auth.Allow(true)
		}
		return auth.Allow(user.IsCliente() && calculo.ClienteID != nil && *user.ClienteID == *calculo.ClienteID)
	}
}
