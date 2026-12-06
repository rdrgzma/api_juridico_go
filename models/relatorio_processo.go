package models

import "time"

type PeriodicidadeRelatorio string

const (
	PeriodicidadeSobDemanda PeriodicidadeRelatorio = "sob_demanda"
	PeriodicidadeDiario     PeriodicidadeRelatorio = "diario"
	PeriodicidadeSemanal    PeriodicidadeRelatorio = "semanal"
	PeriodicidadeQuinzenal  PeriodicidadeRelatorio = "quinzenal"
	PeriodicidadeMensal     PeriodicidadeRelatorio = "mensal"
)

func NormalizarPeriodicidade(raw string) PeriodicidadeRelatorio {
	switch PeriodicidadeRelatorio(raw) {
	case PeriodicidadeDiario, PeriodicidadeSemanal, PeriodicidadeQuinzenal, PeriodicidadeMensal, PeriodicidadeSobDemanda:
		return PeriodicidadeRelatorio(raw)
	default:
		return PeriodicidadeDiario
	}
}

type RelatorioProcesso struct {
	ID                 int64     `json:"id"`
	UUID               string    `json:"uuid"`
	ClienteID          int64     `json:"cliente_id"`
	Titulo             string    `json:"titulo"`
	Origem             string    `json:"origem" db:",default"`
	Periodicidade      string    `json:"periodicidade" db:",default"`
	TotalProcessos     int64     `json:"total_processos" db:",default"`
	TotalMovimentacoes int64     `json:"total_movimentacoes" db:",default"`
	TotalPublicacoes   int64     `json:"total_publicacoes" db:",default"`
	ProcessosJSON      string    `json:"-"`
	GeradoEm           time.Time `json:"gerado_em"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Cliente *Cliente `json:"cliente,omitzero" model:"belongs_to"`
}

func (RelatorioProcesso) TableName() string {
	return "relatorios_processos"
}
