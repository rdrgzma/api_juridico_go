package models

import "time"

type AgendaEvento struct {
	ID                int64     `json:"id"`
	ClienteID         *int64    `json:"cliente_id"`
	UserID            int64     `json:"user_id"`
	ResponsavelUserID *int64    `json:"responsavel_user_id"`
	Titulo            string    `json:"titulo"`
	Tipo              string    `json:"tipo" db:",default"`
	NumeroProcesso    string    `json:"numero_processo" db:",default"`
	Tribunal          string    `json:"tribunal" db:",default"`
	LocalOuLink       string    `json:"local_ou_link" db:",default"`
	Descricao         string    `json:"descricao" db:",default"`
	InicioEm          time.Time `json:"inicio_em"`
	FimEm             time.Time `json:"fim_em"`
	Status            string    `json:"status" db:",default"`
	Origem            string    `json:"origem" db:",default"`
	GoogleEventID     string    `json:"google_event_id" db:",default"`
	OutlookEventID    string    `json:"outlook_event_id" db:",default"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (AgendaEvento) TableName() string {
	return "agenda_eventos"
}

type AgendaConexao struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	Provedor       string     `json:"provedor"`
	EmailConectado string     `json:"email_conectado" db:",default"`
	AccessToken    string     `json:"-"`
	RefreshToken   string     `json:"-"`
	ExpiraEm       *time.Time `json:"expira_em"`
	CalendarioID   string     `json:"calendario_id" db:",default"`
	Ativo          bool       `json:"ativo"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (AgendaConexao) TableName() string {
	return "agenda_conexoes"
}
