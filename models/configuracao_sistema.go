package models

import "time"

type ConfiguracaoSistema struct {
	ID                  int64     `json:"id"`
	Timezone            string    `json:"timezone" db:",default"`
	FormatoData         string    `json:"formato_data" db:",default"`
	FormatoHora         string    `json:"formato_hora" db:",default"`
	ExibirSiglaFuso     bool      `json:"exibir_sigla_fuso"`
	OffsetMinutosAjuste int64     `json:"offset_minutos_ajuste" db:",default"`
	SmtpAtivo           bool      `json:"smtp_ativo" db:"smtp_ativo"`
	SmtpHost            string    `json:"smtp_host" db:"smtp_host"`
	SmtpPort            int64     `json:"smtp_port" db:"smtp_port"`
	SmtpUsuario         string    `json:"smtp_usuario" db:"smtp_usuario"`
	SmtpSenhaCifrada    string    `json:"-" db:"smtp_senha_cifrada"`
	SmtpCriptografia    string    `json:"smtp_criptografia" db:"smtp_criptografia"`
	SmtpRemetenteEmail  string    `json:"smtp_remetente_email" db:"smtp_remetente_email"`
	SmtpRemetenteNome   string    `json:"smtp_remetente_nome" db:"smtp_remetente_nome"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (ConfiguracaoSistema) TableName() string {
	return "configuracoes_sistema"
}
