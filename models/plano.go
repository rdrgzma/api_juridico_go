package models

import "time"

type PlanoConfig struct {
	ID                           int64                  `json:"id"`
	Slug                         string                 `json:"slug"`
	Nome                         string                 `json:"nome"`
	Descricao                    *string                `json:"descricao"`
	PerfilPadrao                 PerfilCliente          `json:"perfil_padrao" db:",default"`
	ValorMensalCentavos          int64                  `json:"valor_mensal_centavos" db:",default"`
	LimiteMensal                 int64                  `json:"limite_mensal" db:",default"`
	LimitePorMinuto              int64                  `json:"limite_por_minuto" db:",default"`
	IncluiRelatorios             bool                   `json:"inclui_relatorios"`
	LimiteRelatoriosMes          int64                  `json:"limite_relatorios_mes"`
	PeriodicidadeRelatorioPadrao PeriodicidadeRelatorio `json:"periodicidade_relatorio_padrao" db:",default"`
	IncluiEquipeWhitelabel       bool                   `json:"inclui_equipe_whitelabel"`
	IncluiAgenda                 bool                   `json:"inclui_agenda"`
	AgendaMultiplosColaboradores bool                   `json:"agenda_multiplos_colaboradores"`
	IncluiCadastrosJuridicos     bool                   `json:"inclui_cadastros_juridicos"`
	IncluiGED                    bool                   `json:"inclui_ged"`
	IncluiFaturamentoCliente     bool                   `json:"inclui_faturamento_cliente"`
	IncluiCalculadora            bool                   `json:"inclui_calculadora"`
	IncluiMNI                    bool                   `json:"inclui_mni" db:"inclui_mni"`
	IncluiAlertas                bool                   `json:"inclui_alertas" db:"inclui_alertas"`
	IncluiAcompanhamento         bool                   `json:"inclui_acompanhamento" db:"inclui_acompanhamento"`
	Ativo                        bool                   `json:"ativo"`
	Ordem                        int64                  `json:"ordem" db:",default"`
	CreatedAt                    time.Time              `json:"created_at"`
	UpdatedAt                    time.Time              `json:"updated_at"`
}

func (PlanoConfig) TableName() string {
	return "planos"
}
