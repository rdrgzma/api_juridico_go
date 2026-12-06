package models

import "time"

type GedDocumento struct {
	ID                 int64     `json:"id"`
	UUID               string    `json:"uuid"`
	EscopoTenant       string    `json:"escopo_tenant" db:",default"` // portal | admin_saas
	ClienteID          *int64    `json:"cliente_id"`
	OwnerUserID        int64     `json:"owner_user_id"`
	ClienteAdvogadoID  *int64    `json:"cliente_advogado_id"`
	ProcessoJuridicoID *int64    `json:"processo_juridico_id"`
	Visibilidade       string    `json:"visibilidade" db:",default"` // privado | escritorio
	Titulo             string    `json:"titulo"`
	Categoria          string    `json:"categoria" db:",default"`
	Tags               string    `json:"tags" db:",default"`
	Descricao          string    `json:"descricao" db:",default"`
	NomeOriginal       string    `json:"nome_original"`
	CaminhoStorage     string    `json:"-"`
	MimeType           string    `json:"mime_type" db:",default"`
	Extensao           string    `json:"extensao" db:",default"`
	TamanhoBytes       int64     `json:"tamanho_bytes" db:",default"`
	Sha256             string    `json:"sha256" db:",default"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (GedDocumento) TableName() string {
	return "ged_documentos"
}
