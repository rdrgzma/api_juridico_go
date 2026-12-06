package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/juridico/calculator"
	"app/juridico/cnj"
	"app/models"
	"app/services"
)

const laudoHashSalt = "ROBO_JURIDICO_SALT_2026"

type LeadInput struct {
	Nome       string
	Email      string
	Whatsapp   string
	OAB        string
	StatusLead models.StatusLead
}

type AutoFillInfo struct {
	OK                bool     `json:"ok"`
	Mensagem          string   `json:"mensagem,omitempty"`
	NumeroFormatado   string   `json:"numero_formatado,omitempty"`
	Tribunal          string   `json:"tribunal,omitempty"`
	Segmento          string   `json:"segmento,omitempty"`
	Ano               int      `json:"ano,omitempty"`
	IndexadorSugerido string   `json:"indexador_sugerido,omitempty"`
	DataSugerida      string   `json:"data_sugerida,omitempty"`
	ValorSugerido     *float64 `json:"valor_sugerido"`
	DescricaoSugerida string   `json:"descricao_sugerida,omitempty"`
	Classe            string   `json:"classe,omitempty"`
	TituloPartes      string   `json:"titulo_partes,omitempty"`
	Link              string   `json:"link,omitempty"`
	LinkPeca          string   `json:"link_peca,omitempty"`
}

type AutenticidadeResultado struct {
	Valido        bool
	Motivo        string
	Calculo       *models.CalculoSalvo
	HashValidacao string
	DataEmissao   string
}

func MapearTribunalParaIndexador(tribunal string) string {
	t := strings.ToUpper(strings.TrimSpace(tribunal))
	mapaDireto := map[string]string{
		"TJSP":  "TJSP",
		"TJRJ":  "TJRJ",
		"TJMG":  "TJMG",
		"TJRS":  "TJRS",
		"TJPR":  "TJPR",
		"TJSC":  "TJSC",
		"TJES":  "TJES",
		"TJCE":  "TJCE",
		"TJDFT": "TJDF",
		"TJDF":  "TJDF",
	}

	if idx, ok := mapaDireto[t]; ok {
		return idx
	}
	if strings.HasPrefix(t, "TRF") || t == "CJF" || t == "STJ" {
		return "JF_GERAL"
	}
	if strings.HasPrefix(t, "TRT") || t == "TST" {
		return "TST_TRABALHISTA"
	}
	if strings.HasPrefix(t, "TJ") {
		return "INPC"
	}
	return "IPCA"
}

func AutocompletarPorProcesso(ctx context.Context, numero string) AutoFillInfo {
	parsed := cnj.Parse(numero)
	if !parsed.Valido {
		return AutoFillInfo{
			OK:       false,
			Mensagem: "Número de processo CNJ inválido ou dígito verificador incorreto.",
		}
	}

	anoAtual := date.Now(ctx).Year()
	anoSug := parsed.Ano
	if anoSug < 2023 {
		anoSug = 2023
	}
	if anoSug > anoAtual {
		anoSug = anoAtual
	}

	info := AutoFillInfo{
		OK:                true,
		NumeroFormatado:   parsed.Formatado,
		Tribunal:          parsed.Tribunal,
		Segmento:          parsed.NomeSegmento,
		Ano:               parsed.Ano,
		IndexadorSugerido: MapearTribunalParaIndexador(parsed.Tribunal),
		DataSugerida:      fmt.Sprintf("%04d-01-15", anoSug),
		DescricaoSugerida: fmt.Sprintf("Valor da Causa / Condenação (%s)", parsed.Tribunal),
		Link:              cnj.GerarLinkTribunal(parsed.Formatado, parsed.Tribunal, "G1", parsed.OrigemCodigo),
	}

	// Consulta rápida com timeout curto para enriquecer valor da causa, data e partes sem travar a UI...
	ctxLookup, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	proc, _, err := services.From(ctx).Orquestrador.ConsultarProcessoDetalhado(ctxLookup, parsed.Formatado, true, "completo")
	if err == nil && proc != nil {
		if proc.DataAjuizamento != nil && !proc.DataAjuizamento.IsZero() {
			info.DataSugerida = proc.DataAjuizamento.Format("2006-01-02")
		}
		if proc.ValorCausa != nil && *proc.ValorCausa > 0 {
			info.ValorSugerido = proc.ValorCausa
		}
		if proc.Classe != "" {
			info.Classe = proc.Classe
			info.DescricaoSugerida = fmt.Sprintf("%s (%s)", proc.Classe, parsed.Tribunal)
		}
		if proc.Titulo != "" && proc.Titulo != "— × —" {
			info.TituloPartes = proc.Titulo
		}
		if proc.Link != "" {
			info.Link = proc.Link
		}
		if proc.LinkPeca != "" {
			info.LinkPeca = proc.LinkPeca
		}
	}

	return info
}

func ComputeLaudoHash(id, numeroProcesso, dataAtualizacao, totalGeral string, itensCount int) string {
	type hashPayload struct {
		UUID            string `json:"uuid"`
		Processo        string `json:"processo"`
		DataAtualizacao string `json:"data_atualizacao"`
		TotalGeral      string `json:"total_geral"`
		ItensCount      int    `json:"itens_count"`
	}

	raw, _ := json.Marshal(hashPayload{
		UUID:            id,
		Processo:        strings.TrimSpace(numeroProcesso),
		DataAtualizacao: strings.TrimSpace(dataAtualizacao),
		TotalGeral:      totalGeral,
		ItensCount:      itensCount,
	})
	sum := sha256.Sum256(append(raw, []byte(laudoHashSalt)...))
	return hex.EncodeToString(sum[:])
}

func SalvarCalculo(
	ctx context.Context,
	req calculator.CalculoJudicialRequest,
	resp *calculator.CalculoJudicialResponse,
	lead LeadInput,
	ipOrigem string,
	clienteID *int64,
) (models.CalculoSalvo, error) {
	return SalvarCalculoComProcesso(ctx, req, resp, lead, ipOrigem, clienteID, nil)
}

func SalvarCalculoComProcesso(
	ctx context.Context,
	req calculator.CalculoJudicialRequest,
	resp *calculator.CalculoJudicialResponse,
	lead LeadInput,
	ipOrigem string,
	clienteID *int64,
	processoJuridicoID *int64,
) (models.CalculoSalvo, error) {
	id := uuid.NewString()

	var resolvedProcID *int64
	if clienteID != nil && *clienteID > 0 {
		if processoJuridicoID != nil && *processoJuridicoID > 0 {
			if pj, pErr := model.Query[models.ProcessoJuridico]().
				WhereEq("id", *processoJuridicoID).
				WhereEq("cliente_id", *clienteID).
				First(ctx); pErr == nil {
				pid := pj.ID
				resolvedProcID = &pid
				if strings.TrimSpace(req.NumeroProcesso) == "" && strings.TrimSpace(pj.NumeroCNJ) != "" {
					req.NumeroProcesso = pj.NumeroCNJ
				}
			}
		} else if numTrim := strings.TrimSpace(req.NumeroProcesso); numTrim != "" {
			alvo := numTrim
			if parsed := cnj.Parse(numTrim); parsed.Valido {
				alvo = parsed.Formatado
				req.NumeroProcesso = parsed.Formatado
			}
			if pj, pErr := model.Query[models.ProcessoJuridico]().
				WhereEq("cliente_id", *clienteID).
				WhereEq("numero_cnj", alvo).
				First(ctx); pErr == nil {
				pid := pj.ID
				resolvedProcID = &pid
			}
		}
	}

	totalStr := resp.Resumo.TotalGeralDevido.StringFixed(2)
	totalNumeric, err := numeric.Parse(totalStr)
	if err != nil {
		return models.CalculoSalvo{}, fmt.Errorf("converter total_geral: %w", err)
	}

	itensCount := len(resp.ItensLiquidados)
	if itensCount == 0 {
		itensCount = len(resp.Itens)
	}

	dataAtual := strings.TrimSpace(req.DataAtualizacao)
	if dataAtual == "" {
		dataAtual = date.Now(ctx).Format("2006-01-02")
	}

	indexador := strings.ToUpper(strings.TrimSpace(req.IndexadorCodigo))
	if indexador == "" {
		indexador = "TJSP"
	}

	hashValidacao := ComputeLaudoHash(id, req.NumeroProcesso, dataAtual, totalStr, itensCount)

	reqJSON, err := json.Marshal(req)
	if err != nil {
		return models.CalculoSalvo{}, fmt.Errorf("serializar requisicao: %w", err)
	}
	respJSON, err := json.Marshal(resp)
	if err != nil {
		return models.CalculoSalvo{}, fmt.Errorf("serializar resultado: %w", err)
	}

	statusLead := lead.StatusLead
	if statusLead == "" {
		statusLead = models.StatusLeadNovo
	}

	record := models.CalculoSalvo{
		ClienteID:          clienteID,
		ProcessoJuridicoID: resolvedProcID,
		UUID:               id,
		HashValidacao:      hashValidacao,
		NumeroProcesso:     nullableString(req.NumeroProcesso),
		DataAtualizacao:    dataAtual,
		IndexadorCodigo:    indexador,
		TotalGeral:         totalNumeric,
		PayloadRequisicao:  string(reqJSON),
		ResultadoJSON:      string(respJSON),
		LeadNome:           nullableString(lead.Nome),
		LeadEmail:          nullableString(lead.Email),
		LeadWhatsapp:       nullableString(lead.Whatsapp),
		LeadOAB:            nullableString(lead.OAB),
		StatusLead:         statusLead,
		IPOrigem:           nullableString(ipOrigem),
	}

	if err := model.Create(ctx, &record); err != nil {
		return models.CalculoSalvo{}, fmt.Errorf("salvar calculo certificado: %w", err)
	}

	// Registra no histórico de movimentações do processo quando atrelado
	if resolvedProcID != nil && clienteID != nil {
		agoraUTC := date.Now(ctx).UTC()
		mov := models.ProcessoMovimentacao{
			ProcessoJuridicoID: *resolvedProcID,
			ClienteID:          *clienteID,
			DataMovimento:      &agoraUTC,
			DataFormatada:      FormatarDataAdmin(ctx, agoraUTC),
			Tipo:               "calculo",
			Descricao:          fmt.Sprintf("Cálculo / Laudo #%s gerado — Total: R$ %s (%s)", record.UUID[:8], totalStr, indexador),
			Complemento:        fmt.Sprintf("Data-base: %s · Selo SHA-256: %s", dataAtual, hashValidacao[:16]),
			Orgao:              "Calculadora Judicial",
			Fonte:              "calculadora",
			IDExterno:          "calc:" + record.UUID,
		}
		_ = model.Create(ctx, &mov)
	}

	return record, nil
}

func VerificarAutenticidade(ctx context.Context, id string) (AutenticidadeResultado, error) {
	calculo, err := model.Query[models.CalculoSalvo]().WhereEq("uuid", id).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return AutenticidadeResultado{
				Valido: false,
				Motivo: "Cálculo não localizado na base pública de certificação.",
			}, nil
		}
		return AutenticidadeResultado{}, err
	}

	var req calculator.CalculoJudicialRequest
	_ = json.Unmarshal([]byte(calculo.PayloadRequisicao), &req)

	var resp calculator.CalculoJudicialResponse
	_ = json.Unmarshal([]byte(calculo.ResultadoJSON), &resp)

	itensCount := len(resp.ItensLiquidados)
	if itensCount == 0 {
		itensCount = len(resp.Itens)
	}

	procNum := req.NumeroProcesso
	if procNum == "" && calculo.NumeroProcesso != nil {
		procNum = *calculo.NumeroProcesso
	}

	hashEsperado := ComputeLaudoHash(
		calculo.UUID,
		procNum,
		calculo.DataAtualizacao,
		resp.Resumo.TotalGeralDevido.StringFixed(2),
		itensCount,
	)

	if hashEsperado != calculo.HashValidacao {
		return AutenticidadeResultado{
			Valido:        false,
			Motivo:        "Inconsistência de integridade: o hash criptográfico do registro foi violado ou adulterado.",
			Calculo:       &calculo,
			HashValidacao: calculo.HashValidacao,
		}, nil
	}

	return AutenticidadeResultado{
		Valido:        true,
		Calculo:       &calculo,
		HashValidacao: calculo.HashValidacao,
		DataEmissao:   FormatarDataHoraAdmin(ctx, calculo.CreatedAt),
	}, nil
}

func AtualizarCalculoParaHoje(ctx context.Context, original *models.CalculoSalvo) (models.CalculoSalvo, error) {
	var req calculator.CalculoJudicialRequest
	if err := json.Unmarshal([]byte(original.PayloadRequisicao), &req); err != nil {
		return models.CalculoSalvo{}, fmt.Errorf("decodificar calculo original: %w", err)
	}

	req.DataAtualizacao = date.Now(ctx).Format("2006-01-02")
	resp, err := services.From(ctx).CalcEngine.Executar(req)
	if err != nil {
		return models.CalculoSalvo{}, err
	}

	lead := LeadInput{
		Nome:       derefString(original.LeadNome),
		Email:      derefString(original.LeadEmail),
		Whatsapp:   derefString(original.LeadWhatsapp),
		OAB:        derefString(original.LeadOAB),
		StatusLead: original.StatusLead,
	}

	return SalvarCalculoComProcesso(ctx, req, resp, lead, derefString(original.IPOrigem), original.ClienteID, original.ProcessoJuridicoID)
}

func nullableString(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func brasilLocation() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*3600)
	}
	return loc
}
