package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/juridico/apikey"
	"app/models"
)

type CriarLeadCRMInput struct {
	Nome           string
	Email          string
	Whatsapp       string
	OAB            string
	NumeroProcesso string
	StatusLead     string
	Origem         string
	Tags           string
	ObservacoesCRM string
	ValorEstimado  string
	Deduplicar     bool
}

type ConversaoLeadResult struct {
	Cliente         models.Cliente `json:"cliente"`
	ClienteCriado   bool           `json:"cliente_criado"`
	SenhaProvisoria string         `json:"senha_provisoria,omitempty"`
	ChaveAPI        string         `json:"chave_api,omitempty"`
}

func NormalizarStatusLead(raw string) models.StatusLead {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "contatado":
		return models.StatusLeadContatado
	case "qualificado":
		return models.StatusLeadQualificado
	case "convertido":
		return models.StatusLeadConvertido
	case "perdido":
		return models.StatusLeadPerdido
	default:
		return models.StatusLeadNovo
	}
}

func StatusLeadValido(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "novo", "contatado", "qualificado", "convertido", "perdido":
		return true
	default:
		return false
	}
}

func CriarLeadCRM(ctx context.Context, input CriarLeadCRMInput, ipOrigem string) (models.CalculoSalvo, bool, error) {
	nome := strings.TrimSpace(input.Nome)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	whatsapp := strings.TrimSpace(input.Whatsapp)
	oab := strings.TrimSpace(input.OAB)
	processo := strings.TrimSpace(input.NumeroProcesso)
	origem := strings.ToLower(strings.TrimSpace(input.Origem))
	if origem == "" {
		origem = "manual"
	}
	if len(origem) > 40 {
		origem = origem[:40]
	}

	if nome == "" && email == "" && whatsapp == "" {
		return models.CalculoSalvo{}, false, fmt.Errorf("informe ao menos nome, e-mail ou WhatsApp do lead")
	}

	if input.Deduplicar && email != "" {
		existente, err := model.Query[models.CalculoSalvo]().
			WhereEq("lead_email", email).
			OrderByDesc("id").
			First(ctx)
		if err == nil {
			if nome != "" {
				existente.LeadNome = &nome
			}
			if whatsapp != "" {
				existente.LeadWhatsapp = &whatsapp
			}
			if oab != "" {
				existente.LeadOAB = &oab
			}
			if processo != "" {
				existente.NumeroProcesso = &processo
			}
			if tags := strings.TrimSpace(input.Tags); tags != "" {
				existente.Tags = &tags
			}
			if obs := strings.TrimSpace(input.ObservacoesCRM); obs != "" {
				existente.ObservacoesCRM = &obs
			}
			if input.StatusLead != "" {
				if ok, _ := EtapaValidaNoCRM(ctx, input.StatusLead); ok {
					existente.StatusLead = models.StatusLead(strings.ToLower(strings.TrimSpace(input.StatusLead)))
				}
			}
			if err := model.Save(ctx, &existente); err != nil {
				return models.CalculoSalvo{}, false, err
			}
			return existente, false, nil
		} else if !db.IsNotFound(err) {
			return models.CalculoSalvo{}, false, err
		}
	}

	valorStr := strings.ReplaceAll(strings.TrimSpace(input.ValorEstimado), ",", ".")
	if valorStr == "" {
		valorStr = "0.00"
	}
	totalNumeric, err := numeric.Parse(valorStr)
	if err != nil {
		totalNumeric, _ = numeric.Parse("0.00")
	}

	id := uuid.NewString()
	now := date.Now(ctx).UTC()
	sum := sha256.Sum256([]byte(id + "|" + email + "|" + now.Format("20060102150405")))

	statusFinal := EtapaInicialCRM(ctx)
	if st := strings.ToLower(strings.TrimSpace(input.StatusLead)); st != "" {
		if ok, _ := EtapaValidaNoCRM(ctx, st); ok {
			statusFinal = st
		}
	}

	record := models.CalculoSalvo{
		UUID:              id,
		HashValidacao:     hex.EncodeToString(sum[:]),
		NumeroProcesso:    strPtrOrNil(processo),
		DataAtualizacao:   now.Format("2006-01-02"),
		IndexadorCodigo:   "CRM",
		TotalGeral:        totalNumeric,
		PayloadRequisicao: "{}",
		ResultadoJSON:     "{}",
		LeadNome:          strPtrOrNil(nome),
		LeadEmail:         strPtrOrNil(email),
		LeadWhatsapp:      strPtrOrNil(whatsapp),
		LeadOAB:           strPtrOrNil(oab),
		StatusLead:        models.StatusLead(statusFinal),
		Origem:            origem,
		Tags:              strPtrOrNil(input.Tags),
		ObservacoesCRM:    strPtrOrNil(input.ObservacoesCRM),
		IPOrigem:          strPtrOrNil(ipOrigem),
	}

	if err := model.Create(ctx, &record); err != nil {
		return models.CalculoSalvo{}, false, err
	}

	return record, true, nil
}

func ConverterLeadEmCliente(
	ctx context.Context,
	calculo *models.CalculoSalvo,
	planoSlug string,
	perfilRaw string,
) (ConversaoLeadResult, error) {
	if calculo.LeadEmail == nil || strings.TrimSpace(*calculo.LeadEmail) == "" {
		return ConversaoLeadResult{}, fmt.Errorf("este lead não possui e-mail cadastrado para conversão em cliente")
	}

	email := strings.ToLower(strings.TrimSpace(*calculo.LeadEmail))
	nome := email
	if calculo.LeadNome != nil && strings.TrimSpace(*calculo.LeadNome) != "" {
		nome = strings.TrimSpace(*calculo.LeadNome)
	}

	slug := strings.ToLower(strings.TrimSpace(planoSlug))
	if slug == "" {
		slug = string(models.PlanoBasico)
	}

	planoCfg, err := BuscarPlanoPorSlug(ctx, slug)
	if err != nil {
		return ConversaoLeadResult{}, err
	}

	valorMensal := int64(19900)
	limiteMensal := int64(1000)
	limiteRPM := int64(60)
	perfilFinal := models.PerfilAmbos
	relHabilitados := false
	relLimiteMes := int64(0)
	relPeriodicidade := models.PeriodicidadeDiario
	equipeWhitelabel := false
	agendaHab := false
	agendaMulti := false
	cadastrosHab := false
	gedHab := false
	faturamentoCliHab := false
	calcHab := false
	mniHab := false
	alertasHab := false
	acompHab := false
	if planoCfg != nil {
		slug = planoCfg.Slug
		valorMensal = planoCfg.ValorMensalCentavos
		limiteMensal = planoCfg.LimiteMensal
		limiteRPM = planoCfg.LimitePorMinuto
		relHabilitados = planoCfg.IncluiRelatorios
		relLimiteMes = planoCfg.LimiteRelatoriosMes
		if planoCfg.PeriodicidadeRelatorioPadrao != "" {
			relPeriodicidade = planoCfg.PeriodicidadeRelatorioPadrao
		}
		if planoCfg.PerfilPadrao != "" {
			perfilFinal = planoCfg.PerfilPadrao
		}
		equipeWhitelabel = planoCfg.IncluiEquipeWhitelabel
		agendaHab = planoCfg.IncluiAgenda
		agendaMulti = planoCfg.AgendaMultiplosColaboradores
		cadastrosHab = planoCfg.IncluiCadastrosJuridicos
		gedHab = planoCfg.IncluiGED
		faturamentoCliHab = planoCfg.IncluiFaturamentoCliente
		calcHab = planoCfg.IncluiCalculadora
		mniHab = planoCfg.IncluiMNI
		alertasHab = planoCfg.IncluiAlertas
		acompHab = planoCfg.IncluiAcompanhamento
	}

	switch strings.ToLower(strings.TrimSpace(perfilRaw)) {
	case "api":
		perfilFinal = models.PerfilAPI
	case "web":
		perfilFinal = models.PerfilWeb
	case "ambos":
		perfilFinal = models.PerfilAmbos
	}

	clienteCriado := false
	cliente, err := model.Query[models.Cliente]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(err) {
		var obsParts []string
		if calculo.LeadWhatsapp != nil && strings.TrimSpace(*calculo.LeadWhatsapp) != "" {
			obsParts = append(obsParts, "WhatsApp: "+strings.TrimSpace(*calculo.LeadWhatsapp))
		}
		if calculo.LeadOAB != nil && strings.TrimSpace(*calculo.LeadOAB) != "" {
			obsParts = append(obsParts, "OAB: "+strings.TrimSpace(*calculo.LeadOAB))
		}
		if calculo.Origem != "" {
			obsParts = append(obsParts, "Origem CRM: "+calculo.Origem)
		}

		cliente = models.Cliente{
			Nome:                          nome,
			Email:                         email,
			Empresa:                       nome,
			Plano:                         models.Plano(slug),
			Perfil:                        perfilFinal,
			ValorMensalCentavos:           valorMensal,
			LimiteMensal:                  limiteMensal,
			LimitePorMinuto:               limiteRPM,
			RelatoriosHabilitados:         relHabilitados,
			LimiteRelatoriosMes:           relLimiteMes,
			RelatorioPeriodicidade:        relPeriodicidade,
			RelatorioHorario:              "08:00",
			RelatorioProcessosMonitorados: "[]",
			EquipeWhitelabelHabilitado:    equipeWhitelabel,
			AgendaHabilitada:              agendaHab,
			AgendaMultiplosColaboradores:  agendaMulti,
			CadastrosJuridicosHabilitado:  cadastrosHab,
			GedHabilitado:                 gedHab,
			FaturamentoClienteHabilitado:  faturamentoCliHab,
			CalculadoraHabilitada:         calcHab,
			MNIHabilitado:                 mniHab,
			AlertasHabilitados:            alertasHab,
			AcompanhamentoHabilitado:      acompHab,
			AlertaEmailAtivo:              true,
			AlertaJanelaInicio:            "08:00",
			AlertaJanelaFim:               "20:00",
			Ativo:                         true,
			Observacoes:                   strPtrOrNil(strings.Join(obsParts, " | ")),
		}
		if err := model.Create(ctx, &cliente); err != nil {
			return ConversaoLeadResult{}, err
		}
		clienteCriado = true
	} else if err != nil {
		return ConversaoLeadResult{}, err
	}

	senhaTemp := ""
	_, userErr := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if db.IsNotFound(userErr) {
		rawPass := make([]byte, 6)
		_, _ = rand.Read(rawPass)
		senhaTemp = "RJ-" + hex.EncodeToString(rawPass)

		hashed, err := hash.Make(ctx, senhaTemp)
		if err != nil {
			return ConversaoLeadResult{}, err
		}

		user := models.User{
			Name:      cliente.Nome,
			Email:     email,
			Password:  hashed,
			Role:      models.RoleCliente,
			Ativo:     true,
			ClienteID: &cliente.ID,
		}
		if err := model.Create(ctx, &user); err != nil {
			return ConversaoLeadResult{}, err
		}
	} else if userErr != nil {
		return ConversaoLeadResult{}, userErr
	}

	var plainKey string
	if cliente.PermiteAPI() {
		plain, prefixo, hashKey, err := apikey.GenerateKey()
		if err != nil {
			return ConversaoLeadResult{}, err
		}

		chave := models.Chave{
			ClienteID: cliente.ID,
			Nome:      "Chave Onboarding CRM",
			Prefixo:   prefixo,
			Hash:      hashKey,
		}
		if err := model.Create(ctx, &chave); err != nil {
			return ConversaoLeadResult{}, err
		}
		plainKey = plain
	}

	calculo.ClienteID = &cliente.ID
	calculo.StatusLead = models.StatusLeadConvertido
	if err := model.Save(ctx, calculo); err != nil {
		return ConversaoLeadResult{}, err
	}

	return ConversaoLeadResult{
		Cliente:         cliente,
		ClienteCriado:   clienteCriado,
		SenhaProvisoria: senhaTemp,
		ChaveAPI:        plainKey,
	}, nil
}

func GerarTokenCRM(ctx context.Context, nome string) (string, models.CRMToken, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		nome = "Automação CRM"
	}

	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", models.CRMToken{}, fmt.Errorf("gerar token crm: %w", err)
	}

	plain := "rj_crm_" + hex.EncodeToString(raw)
	prefixo := plain[:16]
	hashHex := apikey.HashSHA256(plain)

	record := models.CRMToken{
		Nome:    nome,
		Prefixo: prefixo,
		Hash:    hashHex,
	}
	if err := model.Create(ctx, &record); err != nil {
		return "", models.CRMToken{}, err
	}

	return plain, record, nil
}

func ValidarTokenCRM(ctx context.Context, token string) (*models.CRMToken, error) {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 200 {
		return nil, nil
	}

	hashHex := apikey.HashSHA256(token)
	record, err := model.Query[models.CRMToken]().
		WhereEq("hash", hashHex).
		WhereNull("revogado_em").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	now := date.Now(ctx).UTC()
	_, _ = db.Exec(ctx, "UPDATE crm_tokens SET ultimo_uso = ?, updated_at = ? WHERE id = ?", now, now, record.ID)
	record.UltimoUso = &now

	return &record, nil
}

func strPtrOrNil(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}
