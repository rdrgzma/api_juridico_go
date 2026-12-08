package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Plano string

const (
	PlanoBasico     Plano = "basico"
	PlanoPro        Plano = "pro"
	PlanoEnterprise Plano = "enterprise"
)

type PerfilCliente string

const (
	PerfilAPI   PerfilCliente = "api"
	PerfilWeb   PerfilCliente = "web"
	PerfilAmbos PerfilCliente = "ambos"
)

type Cliente struct {
	ID                            int64                  `json:"id"`
	Nome                          string                 `json:"nome"`
	Email                         string                 `json:"email"`
	Empresa                       string                 `json:"empresa" db:",default"`
	Plano                         Plano                  `json:"plano" db:",default"`
	Perfil                        PerfilCliente          `json:"perfil" db:",default"`
	ValorMensalCentavos           int64                  `json:"valor_mensal_centavos" db:",default"`
	LimiteMensal                  int64                  `json:"limite_mensal" db:",default"`
	LimitePorMinuto               int64                  `json:"limite_por_minuto" db:",default"`
	RelatoriosHabilitados         bool                   `json:"relatorios_habilitados"`
	LimiteRelatoriosMes           int64                  `json:"limite_relatorios_mes"`
	RelatorioPeriodicidade        PeriodicidadeRelatorio `json:"relatorio_periodicidade" db:",default"`
	RelatorioHorario              string                 `json:"relatorio_horario" db:",default"`
	RelatorioProcessosMonitorados string                 `json:"relatorio_processos_monitorados" db:",default"`
	RelatorioUltimoGeradoEm       *time.Time             `json:"relatorio_ultimo_gerado_em"`
	EquipeWhitelabelHabilitado    bool                   `json:"equipe_whitelabel_habilitado"`
	AgendaHabilitada              bool                   `json:"agenda_habilitada"`
	AgendaMultiplosColaboradores  bool                   `json:"agenda_multiplos_colaboradores"`
	CadastrosJuridicosHabilitado  bool                   `json:"cadastros_juridicos_habilitado"`
	GedHabilitado                 bool                   `json:"ged_habilitado"`
	FaturamentoClienteHabilitado  bool                   `json:"faturamento_cliente_habilitado"`
	CalculadoraHabilitada         bool                   `json:"calculadora_habilitada"`
	MNIHabilitado                 bool                   `json:"mni_habilitado" db:"mni_habilitado"`
	AlertasHabilitados            bool                   `json:"alertas_habilitados" db:"alertas_habilitados"`
	AcompanhamentoHabilitado      bool                   `json:"acompanhamento_habilitado" db:"acompanhamento_habilitado"`
	AlertaEmailAtivo              bool                   `json:"alerta_email_ativo" db:"alerta_email_ativo"`
	AlertaEmailDestino            string                 `json:"alerta_email_destino" db:"alerta_email_destino"`
	AlertaJanelaInicio            string                 `json:"alerta_janela_inicio" db:"alerta_janela_inicio"`
	AlertaJanelaFim               string                 `json:"alerta_janela_fim" db:"alerta_janela_fim"`
	AlertaSmtpProprio             bool                   `json:"alerta_smtp_proprio" db:"alerta_smtp_proprio"`
	AlertaSmtpHost                string                 `json:"alerta_smtp_host" db:"alerta_smtp_host"`
	AlertaSmtpPort                int64                  `json:"alerta_smtp_port" db:"alerta_smtp_port"`
	AlertaSmtpUsuario             string                 `json:"alerta_smtp_usuario" db:"alerta_smtp_usuario"`
	AlertaSmtpSenhaCifrada        string                 `json:"-" db:"alerta_smtp_senha_cifrada"`
	AlertaSmtpCriptografia        string                 `json:"alerta_smtp_criptografia" db:"alerta_smtp_criptografia"`
	AlertaSmtpRemetenteEmail      string                 `json:"alerta_smtp_remetente_email" db:"alerta_smtp_remetente_email"`
	AlertaSmtpRemetenteNome       string                 `json:"alerta_smtp_remetente_nome" db:"alerta_smtp_remetente_nome"`
	WhitelabelNome                string                 `json:"whitelabel_nome" db:",default"`
	WhitelabelCabecalho           string                 `json:"whitelabel_cabecalho" db:",default"`
	WhitelabelLogoURL             string                 `json:"whitelabel_logo_url" db:",default"`
	BillingProvider               string                 `json:"billing_provider" db:",default"`
	BillingCustomerID             string                 `json:"billing_customer_id" db:",default"`
	BillingSubscriptionID         string                 `json:"billing_subscription_id" db:",default"`
	BillingStatus                 string                 `json:"billing_status" db:",default"`
	Ativo                         bool                   `json:"ativo"`
	Observacoes                   *string                `json:"observacoes"`
	CreatedAt                     time.Time              `json:"created_at"`
	UpdatedAt                     time.Time              `json:"updated_at"`

	Users      []User              `json:"users,omitzero" model:"has_many"`
	Chaves     []Chave             `json:"chaves,omitzero" model:"has_many"`
	Usos       []Uso               `json:"usos,omitzero" model:"has_many"`
	Calculos   []CalculoSalvo      `json:"calculos,omitzero" model:"has_many"`
	Webhooks   []Webhook           `json:"webhooks,omitzero" model:"has_many"`
	Relatorios []RelatorioProcesso `json:"relatorios,omitzero" model:"has_many"`
}

func (Cliente) TableName() string {
	return "clientes"
}

func (c Cliente) PerfilNormalizado() PerfilCliente {
	switch c.Perfil {
	case PerfilWeb, PerfilAmbos, PerfilAPI:
		return c.Perfil
	default:
		return PerfilAPI
	}
}

func (c Cliente) PermiteAPI() bool {
	p := c.PerfilNormalizado()
	return p == PerfilAPI || p == PerfilAmbos
}

func (c Cliente) PermiteWeb() bool {
	p := c.PerfilNormalizado()
	return p == PerfilWeb || p == PerfilAmbos
}

func ManageCliente(cliente *Cliente) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.IsAdmin() {
			return auth.Allow(true)
		}
		return auth.Allow(user.IsCliente() && user.ClienteID != nil && *user.ClienteID == cliente.ID)
	}
}
