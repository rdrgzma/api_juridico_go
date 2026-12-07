package actions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/juridico/apikey"
	"app/juridico/calculator"
	"app/juridico/cnj"
	"app/juridico/domain"
	"app/models"
	"app/services"
	"app/support/pdf"
)

var (
	ErrRelatoriosDesabilitados  = errors.New("relatórios de processos não estão habilitados para o seu plano atual")
	ErrLimiteRelatoriosAtingido = errors.New("limite mensal de relatórios atingido para o seu plano")
	ErrSemProcessosRelatorio    = errors.New("informe ao menos um número CNJ, uma OAB ou cadastre processos monitorados")
)

type CotaRelatorios struct {
	Habilitado    bool   `json:"habilitado"`
	UsadosMes     int64  `json:"usados_mes"`
	LimiteMes     int64  `json:"limite_mes"`
	Restante      int64  `json:"restante"`
	Periodicidade string `json:"periodicidade"`
	Horario       string `json:"horario"`
	ReiniciaEm    string `json:"reinicia_em"`
}

type GerarRelatorioInput struct {
	Titulo              string   `json:"titulo"`
	Numeros             []string `json:"numeros"`
	OABUF               string   `json:"oab_uf"`
	OABNumero           string   `json:"oab_numero"`
	DiasOAB             int      `json:"dias_oab"`
	Modo                string   `json:"modo"`
	IncluirPublicacoes  *bool    `json:"incluir_publicacoes"`
	IncluirCalculos     *bool    `json:"incluir_calculos"`
	Origem              string   `json:"origem"`
	Periodicidade       string   `json:"periodicidade"`
	GeradoPorNome       string   `json:"-"`
	GeradoPorEmail      string   `json:"-"`
	EscritorioNome      string   `json:"-"`
	EscritorioCabecalho string   `json:"-"`
	IgnorarCotaAdmin    bool     `json:"-"`
}

type CalculoVinculadoRelatorio struct {
	UUID               string  `json:"uuid"`
	NumeroProcesso     string  `json:"numero_processo"`
	IndexadorCodigo    string  `json:"indexador_codigo"`
	DataInicio         string  `json:"data_inicio"`
	DataAtualizacao    string  `json:"data_atualizacao"`
	ValorOriginal      float64 `json:"valor_original"`
	PrincipalCorrigido float64 `json:"principal_corrigido"`
	Juros              float64 `json:"juros"`
	Multa              float64 `json:"multa"`
	Honorarios         float64 `json:"honorarios"`
	TotalGeral         float64 `json:"total_geral"`
	EmitidoEm          string  `json:"emitido_em"`
	HashValidacao      string  `json:"hash_validacao"`
}

type ItemProcessoRelatorio struct {
	Numero   string                      `json:"numero"`
	Status   string                      `json:"status"` // "encontrado", "nao_encontrado", "numero_invalido", "erro"
	Mensagem string                      `json:"mensagem,omitempty"`
	Avisos   []string                    `json:"avisos,omitempty"`
	Processo *domain.Processo            `json:"processo,omitempty"`
	Calculos []CalculoVinculadoRelatorio `json:"calculos,omitempty"`
}

type RelatorioSnapshot struct {
	UUID                string                  `json:"uuid"`
	Titulo              string                  `json:"titulo"`
	ClienteNome         string                  `json:"cliente_nome"`
	ClienteEmpresa      string                  `json:"cliente_empresa"`
	EscritorioNome      string                  `json:"escritorio_nome,omitempty"`
	EscritorioCabecalho string                  `json:"escritorio_cabecalho,omitempty"`
	GeradoPorNome       string                  `json:"gerado_por_nome,omitempty"`
	GeradoPorEmail      string                  `json:"gerado_por_email,omitempty"`
	Origem              string                  `json:"origem"`
	Periodicidade       string                  `json:"periodicidade"`
	GeradoEm            string                  `json:"gerado_em"`
	GeradoEmFormatado   string                  `json:"gerado_em_formatado,omitempty"`
	TotalProcessos      int                     `json:"total_processos"`
	TotalEncontrados   int                     `json:"total_encontrados"`
	TotalMovimentacoes int                     `json:"total_movimentacoes"`
	TotalPublicacoes   int                     `json:"total_publicacoes"`
	TotalCalculos      int                     `json:"total_calculos"`
	Itens              []ItemProcessoRelatorio `json:"itens"`
}

func ParseProcessosMonitorados(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return []string{}
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err == nil {
		return cleanNumeros(list)
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == ';'
	})
	return cleanNumeros(parts)
}

func SerializeProcessosMonitorados(list []string) string {
	clean := cleanNumeros(list)
	b, err := json.Marshal(clean)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func cleanNumeros(list []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(list))
	for _, item := range list {
		s := strings.TrimSpace(item)
		if s == "" {
			continue
		}
		if parsed := cnj.Parse(s); parsed.Valido {
			s = parsed.Formatado
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
		if len(out) >= 25 {
			break
		}
	}
	return out
}

func ObterCotaRelatoriosMes(ctx context.Context, cliente models.Cliente) (CotaRelatorios, error) {
	now := date.Now(ctx).UTC()
	inicioMes := apikey.InicioDoMesBrasil(now)

	usados, err := db.SelectOne[int64](ctx, `
		SELECT COUNT(*) FROM relatorios_processos
		WHERE cliente_id = ? AND gerado_em >= ?
	`, cliente.ID, inicioMes)
	if err != nil {
		return CotaRelatorios{}, err
	}

	periodicidade := string(models.NormalizarPeriodicidade(string(cliente.RelatorioPeriodicidade)))
	horario := strings.TrimSpace(cliente.RelatorioHorario)
	if horario == "" {
		horario = "08:00"
	}

	return CotaRelatorios{
		Habilitado:    cliente.RelatoriosHabilitados,
		UsadosMes:     usados,
		LimiteMes:     cliente.LimiteRelatoriosMes,
		Restante:      max(int64(0), cliente.LimiteRelatoriosMes-usados),
		Periodicidade: periodicidade,
		Horario:       horario,
		ReiniciaEm:    FormatarDataAdmin(ctx, apikey.InicioDoProximoMesBrasil(now)),
	}, nil
}

func GerarRelatorioProcessos(
	ctx context.Context,
	cliente models.Cliente,
	input GerarRelatorioInput,
) (models.RelatorioProcesso, RelatorioSnapshot, error) {
	if !input.IgnorarCotaAdmin {
		if !cliente.RelatoriosHabilitados {
			return models.RelatorioProcesso{}, RelatorioSnapshot{}, ErrRelatoriosDesabilitados
		}

		cota, err := ObterCotaRelatoriosMes(ctx, cliente)
		if err != nil {
			return models.RelatorioProcesso{}, RelatorioSnapshot{}, err
		}
		if cota.UsadosMes >= cliente.LimiteRelatoriosMes {
			return models.RelatorioProcesso{}, RelatorioSnapshot{}, ErrLimiteRelatoriosAtingido
		}
	}

	numeros := cleanNumeros(input.Numeros)

	// Se o cliente informou OAB, busca os processos vinculados no DJEN
	oabUF := strings.ToUpper(strings.TrimSpace(input.OABUF))
	oabNum := strings.TrimSpace(input.OABNumero)
	if oabUF != "" && oabNum != "" {
		dias := input.DiasOAB
		if dias <= 0 || dias > 365 {
			dias = 30
		}
		if resumos, err := services.From(ctx).Orquestrador.BuscarPorOAB(ctx, oabNum, oabUF, "", dias); err == nil {
			for _, res := range resumos {
				numeros = append(numeros, res.Numero)
			}
			numeros = cleanNumeros(numeros)
		}
	}

	// Se ainda estiver vazio, usa os processos monitorados configurados no cliente
	if len(numeros) == 0 {
		numeros = ParseProcessosMonitorados(cliente.RelatorioProcessosMonitorados)
	}

	if len(numeros) == 0 {
		return models.RelatorioProcesso{}, RelatorioSnapshot{}, ErrSemProcessosRelatorio
	}

	modo := strings.ToLower(strings.TrimSpace(input.Modo))
	if modo != "rapido" {
		modo = "completo"
	}
	incluirPubs := true
	if input.IncluirPublicacoes != nil {
		incluirPubs = *input.IncluirPublicacoes
	}
	incluirCalculos := true
	if input.IncluirCalculos != nil {
		incluirCalculos = *input.IncluirCalculos
	}

	origem := strings.ToLower(strings.TrimSpace(input.Origem))
	if origem == "" {
		origem = "web"
	}
	periodicidade := string(models.NormalizarPeriodicidade(input.Periodicidade))
	if strings.TrimSpace(input.Periodicidade) == "" {
		periodicidade = string(models.PeriodicidadeSobDemanda)
	}

	now := date.Now(ctx).UTC()
	nowLocal, _ := ConverterParaHorarioAdmin(ctx, now)
	titulo := strings.TrimSpace(input.Titulo)
	if titulo == "" {
		titulo = fmt.Sprintf("Relatório de Processos — %s", FormatarDataAdmin(ctx, now))
	}
	if len(titulo) > 180 {
		titulo = titulo[:180]
	}

	orq := services.From(ctx).Orquestrador
	if modo == "completo" && len(numeros) > 1 {
		// Pré-aquece todos os processos por tribunal via query `terms` em lote (até 50 por requisição)
		_ = orq.PreAquecerProcessosLote(ctx, numeros)
	}
	itens := make([]ItemProcessoRelatorio, 0, len(numeros))
	totalEncontrados := 0
	totalMovs := 0
	totalPubs := 0
	totalCalculos := 0

	for _, num := range numeros {
		parsed := cnj.Parse(num)
		if !parsed.Valido {
			itens = append(itens, ItemProcessoRelatorio{
				Numero:   num,
				Status:   "numero_invalido",
				Mensagem: "Número fora do padrão CNJ (NNNNNNN-DD.AAAA.J.TR.OOOO) ou dígito verificador incorreto.",
			})
			continue
		}

		proc, avisos, err := ConsultarProcessoPriorizandoMNI(ctx, cliente.ID, parsed.Formatado, incluirPubs, modo)
		var calcsItem []CalculoVinculadoRelatorio
		if incluirCalculos {
			calcsItem = buscarCalculosParaRelatorio(ctx, cliente.ID, parsed.Formatado)
			totalCalculos += len(calcsItem)
		}
		if err != nil {
			itens = append(itens, ItemProcessoRelatorio{
				Numero:   parsed.Formatado,
				Status:   "erro",
				Mensagem: err.Error(),
				Avisos:   avisos,
				Calculos: calcsItem,
			})
			continue
		}
		if proc == nil {
			itens = append(itens, ItemProcessoRelatorio{
				Numero:   parsed.Formatado,
				Status:   "nao_encontrado",
				Mensagem: "Processo não encontrado nas bases públicas (DataJud/DJEN) ou em segredo de justiça.",
				Avisos:   avisos,
				Calculos: calcsItem,
			})
			continue
		}

		// Toda consulta em relatório também atualiza movimentações do processo cadastrado na carteira sem novas requisições externas
		_, _, _ = SincronizarMovimentacoesDeConsulta(ctx, cliente.ID, proc)

		totalEncontrados++
		totalMovs += len(proc.Movimentacoes)
		totalPubs += len(proc.Publicacoes)
		itens = append(itens, ItemProcessoRelatorio{
			Numero:   parsed.Formatado,
			Status:   "encontrado",
			Avisos:   avisos,
			Processo: proc,
			Calculos: calcsItem,
		})
	}

	escritorio := strings.TrimSpace(input.EscritorioNome)
	if escritorio == "" {
		escritorio = strings.TrimSpace(cliente.WhitelabelNome)
	}
	if escritorio == "" {
		escritorio = strings.TrimSpace(cliente.Empresa)
	}
	if escritorio == "" {
		escritorio = cliente.Nome
	}
	cabecalho := strings.TrimSpace(input.EscritorioCabecalho)
	if cabecalho == "" {
		cabecalho = strings.TrimSpace(cliente.WhitelabelCabecalho)
	}

	id := uuid.NewString()
	snap := RelatorioSnapshot{
		UUID:                id,
		Titulo:              titulo,
		ClienteNome:         cliente.Nome,
		ClienteEmpresa:      cliente.Empresa,
		EscritorioNome:      escritorio,
		EscritorioCabecalho: cabecalho,
		GeradoPorNome:       strings.TrimSpace(input.GeradoPorNome),
		GeradoPorEmail:      strings.TrimSpace(input.GeradoPorEmail),
		Origem:              origem,
		Periodicidade:       periodicidade,
		GeradoEm:            nowLocal.Format(time.RFC3339),
		GeradoEmFormatado:   FormatarDataHoraAdmin(ctx, now),
		TotalProcessos:      len(itens),
		TotalEncontrados:   totalEncontrados,
		TotalMovimentacoes: totalMovs,
		TotalPublicacoes:   totalPubs,
		TotalCalculos:      totalCalculos,
		Itens:              itens,
	}

	snapBytes, err := json.Marshal(snap)
	if err != nil {
		return models.RelatorioProcesso{}, RelatorioSnapshot{}, err
	}

	record := models.RelatorioProcesso{
		UUID:               id,
		ClienteID:          cliente.ID,
		Titulo:             titulo,
		Origem:             origem,
		Periodicidade:      periodicidade,
		TotalProcessos:     int64(len(itens)),
		TotalMovimentacoes: int64(totalMovs),
		TotalPublicacoes:   int64(totalPubs),
		ProcessosJSON:      string(snapBytes),
		GeradoEm:           now,
	}
	if err := model.Create(ctx, &record); err != nil {
		return models.RelatorioProcesso{}, RelatorioSnapshot{}, err
	}

	_, _ = db.Exec(ctx, "UPDATE clientes SET relatorio_ultimo_gerado_em = ?, updated_at = ? WHERE id = ?", now, now, cliente.ID)

	return record, snap, nil
}

func ParseRelatorioSnapshot(record models.RelatorioProcesso) (RelatorioSnapshot, error) {
	var snap RelatorioSnapshot
	if err := json.Unmarshal([]byte(record.ProcessosJSON), &snap); err != nil {
		return RelatorioSnapshot{}, err
	}
	return snap, nil
}

func RenderRelatorioPDF(ctx context.Context, record models.RelatorioProcesso, snap RelatorioSnapshot) []byte {
	geradoLocal := FormatarDataHoraAdmin(ctx, record.GeradoEm)
	footer := fmt.Sprintf("Robô Jurídico · Relatório %s · Gerado em %s", record.UUID[:8], geradoLocal)
	doc := pdf.New(footer)

	escritorio := strings.TrimSpace(snap.EscritorioNome)
	if escritorio == "" {
		if strings.TrimSpace(snap.ClienteEmpresa) != "" {
			escritorio = snap.ClienteEmpresa
		} else {
			escritorio = snap.ClienteNome
		}
	}

	sub := fmt.Sprintf("Periodicidade: %s · Emitido em %s · Código: %s",
		strings.ToUpper(snap.Periodicidade),
		geradoLocal,
		record.UUID[:8],
	)

	var metaLines []string
	if escritorio != "" {
		escLine := "Escritório: " + escritorio
		if strings.TrimSpace(snap.EscritorioCabecalho) != "" {
			escLine += " — " + strings.TrimSpace(snap.EscritorioCabecalho)
		}
		metaLines = append(metaLines, escLine)
	}
	if strings.TrimSpace(snap.GeradoPorNome) != "" || strings.TrimSpace(snap.GeradoPorEmail) != "" {
		autor := strings.TrimSpace(snap.GeradoPorNome)
		if strings.TrimSpace(snap.GeradoPorEmail) != "" {
			if autor != "" {
				autor += " (" + strings.TrimSpace(snap.GeradoPorEmail) + ")"
			} else {
				autor = strings.TrimSpace(snap.GeradoPorEmail)
			}
		}
		metaLines = append(metaLines, "Gerado por: "+autor)
	} else if snap.ClienteNome != "" {
		metaLines = append(metaLines, "Titular da Conta: "+snap.ClienteNome)
	}

	doc.HeaderBanner(snap.Titulo, sub, metaLines...)

	cards := [][2]string{
		{"Processos Consultados", fmt.Sprintf("%d", snap.TotalProcessos)},
		{"Localizados no CNJ", fmt.Sprintf("%d", snap.TotalEncontrados)},
		{"Movimentações", fmt.Sprintf("%d", snap.TotalMovimentacoes)},
		{"Publicações DJEN", fmt.Sprintf("%d", snap.TotalPublicacoes)},
	}
	if snap.TotalCalculos > 0 {
		cards = append(cards, [2]string{"Cálculos / Laudos", fmt.Sprintf("%d", snap.TotalCalculos)})
	}
	doc.SummaryCards(cards)

	for idx, item := range snap.Itens {
		doc.SectionTitle(fmt.Sprintf("%d. Processo %s  [%s]", idx+1, item.Numero, strings.ToUpper(item.Status)))

		if item.Processo == nil {
			doc.KeyValue("Observação", item.Mensagem)
		} else {
			p := item.Processo
			doc.KeyValue("Tribunal / Grau", strings.TrimSpace(p.Tribunal+" "+p.Grau))
			doc.KeyValue("Classe / Assunto", strings.TrimSpace(p.Classe+" - "+p.Assunto))
			doc.KeyValue("Órgão Julgador / Comarca", strings.TrimSpace(p.OrgaoJulgador+" "+p.Comarca))
			if p.ValorCausaFormatado != "" || p.DataAjuizamentoFormatada != "" {
				doc.KeyValue("Valor da Causa / Ajuizamento", fmt.Sprintf("%s · %s", p.ValorCausaFormatado, p.DataAjuizamentoFormatada))
			}

			if len(p.Polos.Ativo) > 0 {
				nomes := make([]string, 0, len(p.Polos.Ativo))
				for _, pt := range p.Polos.Ativo {
					nomes = append(nomes, pt.Nome)
				}
				doc.KeyValue("Polo Ativo", strings.Join(nomes, "; "))
			}
			if len(p.Polos.Passivo) > 0 {
				nomes := make([]string, 0, len(p.Polos.Passivo))
				for _, pt := range p.Polos.Passivo {
					nomes = append(nomes, pt.Nome)
				}
				doc.KeyValue("Polo Passivo", strings.Join(nomes, "; "))
			}

			if len(p.Movimentacoes) > 0 {
				doc.Spacer(4)
				doc.Subheading(fmt.Sprintf("Últimas Movimentações (%d)", len(p.Movimentacoes)))
				maxMovs := min(10, len(p.Movimentacoes))
				for i := 0; i < maxMovs; i++ {
					m := p.Movimentacoes[i]
					linha := fmt.Sprintf("[%s] %s", m.DataFormatada, m.Descricao)
					if m.Complemento != "" {
						comp := m.Complemento
						if len([]rune(comp)) > 180 {
							comp = string([]rune(comp)[:180]) + "..."
						}
						linha += " — " + comp
					}
					doc.Bullet(linha)
				}
			}

			if len(p.Publicacoes) > 0 {
				doc.Spacer(4)
				doc.Subheading(fmt.Sprintf("Publicações no DJEN (%d)", len(p.Publicacoes)))
				maxPubs := min(5, len(p.Publicacoes))
				for i := 0; i < maxPubs; i++ {
					pub := p.Publicacoes[i]
					txt := pub.Texto
					if len([]rune(txt)) > 260 {
						txt = string([]rune(txt)[:260]) + "..."
					}
					doc.Bullet(fmt.Sprintf("[%s · %s] %s", pub.DataFormatada, pub.Orgao, txt))
				}
			}
		}

		if len(item.Calculos) > 0 {
			doc.Spacer(4)
			doc.Subheading(fmt.Sprintf("Memórias de Cálculo / Laudos Vinculados (%d)", len(item.Calculos)))
			for _, calc := range item.Calculos {
				linha := fmt.Sprintf("[%s · %s] Original: R$ %.2f · Corrigido: R$ %.2f · Juros: R$ %.2f · Total: R$ %.2f (Período %s a %s)",
					calc.EmitidoEm,
					calc.IndexadorCodigo,
					calc.ValorOriginal,
					calc.PrincipalCorrigido,
					calc.Juros,
					calc.TotalGeral,
					calc.DataInicio,
					calc.DataAtualizacao,
				)
				doc.Bullet(linha)
			}
		}

		doc.Spacer(6)
		doc.Divider()
	}

	return doc.Bytes()
}

// ExecutarRelatoriosAgendados verifica todos os clientes ativos com relatórios periódicos
// habilitados e gera automaticamente novos relatórios quando o intervalo vencer.
func ExecutarRelatoriosAgendados(ctx context.Context) (gerados int, ignorados int, erros []string) {
	clientes, err := model.Query[models.Cliente]().
		WhereEq("ativo", true).
		WhereEq("relatorios_habilitados", true).
		Get(ctx)
	if err != nil {
		return 0, 0, []string{err.Error()}
	}

	now := date.Now(ctx).UTC()
	for _, cli := range clientes {
		per := models.NormalizarPeriodicidade(string(cli.RelatorioPeriodicidade))
		if per == models.PeriodicidadeSobDemanda {
			ignorados++
			continue
		}

		if !intervaloVencido(cli.RelatorioUltimoGeradoEm, per, now) {
			ignorados++
			continue
		}

		monitorados := ParseProcessosMonitorados(cli.RelatorioProcessosMonitorados)
		if len(monitorados) == 0 {
			ignorados++
			continue
		}

		_, _, genErr := GerarRelatorioProcessos(ctx, cli, GerarRelatorioInput{
			Titulo:        fmt.Sprintf("Relatório %s de Processos — %s", labelPeriodicidade(per), FormatarDataAdmin(ctx, now)),
			Numeros:       monitorados,
			Origem:        "agendado",
			Periodicidade: string(per),
		})
		if genErr != nil {
			erros = append(erros, fmt.Sprintf("cliente %d (%s): %v", cli.ID, cli.Nome, genErr))
			continue
		}
		gerados++
	}

	return gerados, ignorados, erros
}

func intervaloVencido(ultimo *time.Time, per models.PeriodicidadeRelatorio, now time.Time) bool {
	if ultimo == nil {
		return true
	}
	diff := now.Sub(ultimo.UTC())
	switch per {
	case models.PeriodicidadeDiario:
		return diff >= 23*time.Hour
	case models.PeriodicidadeSemanal:
		return diff >= 7*24*time.Hour
	case models.PeriodicidadeQuinzenal:
		return diff >= 15*24*time.Hour
	case models.PeriodicidadeMensal:
		return diff >= 30*24*time.Hour
	default:
		return false
	}
}

func labelPeriodicidade(per models.PeriodicidadeRelatorio) string {
	switch per {
	case models.PeriodicidadeDiario:
		return "Diário"
	case models.PeriodicidadeSemanal:
		return "Semanal"
	case models.PeriodicidadeQuinzenal:
		return "Quinzenal"
	case models.PeriodicidadeMensal:
		return "Mensal"
	default:
		return "Sob Demanda"
	}
}

func ResumirCalculoSalvo(ctx context.Context, c models.CalculoSalvo) CalculoVinculadoRelatorio {
	numProc := ""
	if c.NumeroProcesso != nil {
		numProc = strings.TrimSpace(*c.NumeroProcesso)
	}
	totalGeral, _ := strconv.ParseFloat(strings.TrimSpace(c.TotalGeral.String()), 64)

	var req calculator.CalculoJudicialRequest
	dataInicio := c.DataAtualizacao
	if strings.TrimSpace(c.PayloadRequisicao) != "" {
		if err := json.Unmarshal([]byte(c.PayloadRequisicao), &req); err == nil {
			for _, p := range req.Parcelas {
				dv := strings.TrimSpace(p.DataVencimento)
				if dv != "" && (dataInicio == c.DataAtualizacao || dv < dataInicio) {
					dataInicio = dv
				}
			}
		}
	}

	var valorOrig, principalCorr, juros, multa, honorarios float64
	if strings.TrimSpace(c.ResultadoJSON) != "" {
		var resp calculator.CalculoJudicialResponse
		if err := json.Unmarshal([]byte(c.ResultadoJSON), &resp); err == nil {
			valorOrig = resp.Resumo.TotalPrincipalOriginal.InexactFloat64()
			principalCorr = resp.Resumo.TotalPrincipalCorrigido.InexactFloat64()
			juros = resp.Resumo.TotalJuros.InexactFloat64()
			multa = resp.Resumo.TotalMultas.InexactFloat64()
			honorarios = resp.Resumo.TotalHonorarios.InexactFloat64()
			if totalGeral == 0 {
				totalGeral = resp.Resumo.TotalGeralDevido.InexactFloat64()
			}
		}
	}

	return CalculoVinculadoRelatorio{
		UUID:               c.UUID,
		NumeroProcesso:     numProc,
		IndexadorCodigo:    c.IndexadorCodigo,
		DataInicio:         dataInicio,
		DataAtualizacao:    c.DataAtualizacao,
		ValorOriginal:      valorOrig,
		PrincipalCorrigido: principalCorr,
		Juros:              juros,
		Multa:              multa,
		Honorarios:         honorarios,
		TotalGeral:         totalGeral,
		EmitidoEm:          FormatarDataHoraAdmin(ctx, c.CreatedAt),
		HashValidacao:      c.HashValidacao,
	}
}

func buscarCalculosParaRelatorio(ctx context.Context, clienteID int64, numeroCNJ string) []CalculoVinculadoRelatorio {
	rows, err := model.Query[models.CalculoSalvo]().
		WhereEq("cliente_id", clienteID).
		OrderByDesc("id").
		Limit(200).
		Get(ctx)
	if err != nil || len(rows) == 0 {
		return nil
	}

	matchedProcIDs := make(map[int64]bool)
	if procs, pErr := model.Query[models.ProcessoJuridico]().
		WhereEq("cliente_id", clienteID).
		WhereEq("numero_cnj", numeroCNJ).
		Get(ctx); pErr == nil {
		for _, p := range procs {
			matchedProcIDs[p.ID] = true
		}
	}

	var out []CalculoVinculadoRelatorio
	for _, c := range rows {
		numProc := ""
		if c.NumeroProcesso != nil {
			numProc = strings.TrimSpace(*c.NumeroProcesso)
		}
		belongs := strings.EqualFold(numProc, numeroCNJ)
		if !belongs && c.ProcessoJuridicoID != nil {
			belongs = matchedProcIDs[*c.ProcessoJuridicoID]
		}
		if !belongs {
			continue
		}
		out = append(out, ResumirCalculoSalvo(ctx, c))
		if len(out) >= 20 {
			break
		}
	}
	return out
}
