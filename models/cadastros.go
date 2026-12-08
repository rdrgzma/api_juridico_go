package models

import "time"

type ClienteAdvogado struct {
	ID           int64     `json:"id"`
	ClienteID    int64     `json:"cliente_id"`
	Nome         string    `json:"nome"`
	RazaoSocial  string    `json:"razao_social" db:",default"`
	CpfCnpj      string    `json:"cpf_cnpj" db:",default"`
	CpfCnpjLimpo string    `json:"cpf_cnpj_limpo" db:",default"`
	CPF          string    `json:"cpf" db:",default"`
	CPFLimpo     string    `json:"cpf_limpo" db:",default"`
	CNPJ         string    `json:"cnpj" db:",default"`
	CNPJLimpo    string    `json:"cnpj_limpo" db:",default"`
	TipoPessoa   string    `json:"tipo_pessoa" db:",default"`
	Email        string    `json:"email" db:",default"`
	Telefone     string    `json:"telefone" db:",default"`
	Observacoes  string    `json:"observacoes" db:",default"`
	Ativo        bool      `json:"ativo"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (ClienteAdvogado) TableName() string {
	return "clientes_advogado"
}

type ProcessoJuridico struct {
	ID                   int64      `json:"id"`
	ClienteID            int64      `json:"cliente_id"`
	ClienteAdvogadoID    *int64     `json:"cliente_advogado_id"`
	CpfCnpjVinculado     string     `json:"cpf_cnpj_vinculado" db:",default"`
	VinculoTipo          string     `json:"vinculo_tipo" db:",default"`
	PoloCliente          string     `json:"polo_cliente" db:",default"`
	PartesJSON           string     `json:"partes_json" db:",default"`
	NumeroCNJ            string     `json:"numero_cnj"`
	Tribunal             string     `json:"tribunal" db:",default"`
	Titulo               string     `json:"titulo" db:",default"`
	Fase                 string     `json:"fase" db:",default"`
	ValorCausaCentavos   int64      `json:"valor_causa_centavos" db:",default"`
	Observacoes          string     `json:"observacoes" db:",default"`
	NotificarAdvogado    bool       `json:"notificar_advogado" db:"notificar_advogado"`
	NotificarCliente     bool       `json:"notificar_cliente" db:"notificar_cliente"`
	AcompanhadoDesdeEm   *time.Time `json:"acompanhado_desde_em"`
	UltimoSincronizadoEm *time.Time `json:"ultimo_sincronizado_em"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func (ProcessoJuridico) TableName() string {
	return "processos_juridicos"
}

type ProcessoMovimentacao struct {
	ID                 int64      `json:"id"`
	ProcessoJuridicoID int64      `json:"processo_juridico_id"`
	ClienteID          int64      `json:"cliente_id"`
	DataMovimento      *time.Time `json:"data_movimento"`
	DataFormatada      string     `json:"data_formatada" db:",default"`
	Tipo               string     `json:"tipo" db:",default"`
	Descricao          string     `json:"descricao"`
	Complemento        string     `json:"complemento" db:",default"`
	Orgao              string     `json:"orgao" db:",default"`
	Fonte              string     `json:"fonte" db:",default"`
	IDExterno          string     `json:"id_externo" db:",default"`
	AgendadoEventoID   *int64     `json:"agendado_evento_id"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (ProcessoMovimentacao) TableName() string {
	return "processo_movimentacoes"
}

type ProcessoComentario struct {
	ID                 int64     `json:"id"`
	ProcessoJuridicoID int64     `json:"processo_juridico_id"`
	ClienteID          int64     `json:"cliente_id"`
	MovimentacaoID     *int64    `json:"movimentacao_id"`
	UserID             int64     `json:"user_id"`
	AutorNome          string    `json:"autor_nome"`
	AutorEmail         string    `json:"autor_email" db:",default"`
	Comentario         string    `json:"comentario"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (ProcessoComentario) TableName() string {
	return "processo_comentarios"
}
