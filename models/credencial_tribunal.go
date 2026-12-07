package models

import "time"

const (
	ModoMNIAutenticacaoSenha         = "senha"
	ModoMNIAutenticacaoCertificadoA1 = "certificado_a1"
	ModoMNIAutenticacaoAmbos         = "ambos"
)

type CredencialTribunal struct {
	ID               int64      `json:"id"`
	ClienteID        int64      `json:"cliente_id"`
	Tribunal         string     `json:"tribunal"`
	Sistema          string     `json:"sistema" db:",default"`
	EndpointWSDL     string     `json:"endpoint_wsdl" db:",default"`
	ModoAutenticacao string     `json:"modo_autenticacao" db:",default"`
	IDConsultante    string     `json:"id_consultante" db:",default"`
	SenhaCifrada     string     `json:"-" db:",default"`
	PfxCifrado       string     `json:"-" db:",default"`
	PfxSenhaCifrada  string     `json:"-" db:",default"`
	CertTitular      string     `json:"cert_titular" db:",default"`
	CertEmissor      string     `json:"cert_emissor" db:",default"`
	CertValidoAte    *time.Time `json:"cert_valido_ate"`
	Ativo            bool       `json:"ativo"`
	UltimoTesteEm    *time.Time `json:"ultimo_teste_em"`
	UltimoTesteOK    bool       `json:"ultimo_teste_ok"`
	UltimoTesteMsg   string     `json:"ultimo_teste_msg" db:",default"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (CredencialTribunal) TableName() string {
	return "credenciais_tribunais"
}

func (c CredencialTribunal) TemCertificadoA1() bool {
	return c.PfxCifrado != ""
}

func (c CredencialTribunal) TemSenhaMNI() bool {
	return c.SenhaCifrada != ""
}
