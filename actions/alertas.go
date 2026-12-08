package actions

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/juridico/cnj"
	"app/models"
)

type FilaAlertaProcesso struct {
	ID                  int64      `db:"id" json:"id"`
	ClienteID           int64      `db:"cliente_id" json:"cliente_id"`
	ProcessoJuridicoID  int64      `db:"processo_juridico_id" json:"processo_juridico_id"`
	Canal               string     `db:"canal" json:"canal"`
	DestinatarioTipo    string     `db:"destinatario_tipo" json:"destinatario_tipo"`
	DestinatarioNome    string     `db:"destinatario_nome" json:"destinatario_nome"`
	DestinatarioContato string     `db:"destinatario_contato" json:"destinatario_contato"`
	MovimentacaoID      int64      `db:"movimentacao_id" json:"movimentacao_id"`
	Resumo              string     `db:"resumo" json:"resumo"`
	DataMovimentacao    string     `db:"data_movimentacao" json:"data_movimentacao"`
	Status              string     `db:"status" json:"status"`
	Tentativas          int        `db:"tentativas" json:"tentativas"`
	AgendadoPara        time.Time  `db:"agendado_para" json:"agendado_para"`
	EnviadoEm           *time.Time `db:"enviado_em" json:"enviado_em"`
	ErroMsg             string     `db:"erro_msg" json:"erro_msg"`
	CreatedAt           *time.Time `db:"created_at" json:"created_at"`
}

func parseHoraMinuto(raw string, defH, defM int) (int, int) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return defH, defM
	}
	h, errH := strconv.Atoi(parts[0])
	m, errM := strconv.Atoi(parts[1])
	if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return defH, defM
	}
	return h, m
}

// CalcularProximoHorarioJanela garante que alertas gerados durante a madrugada
// (ex: sincronização automática das 03:30) aguardem até o início da janela configurada
// no fuso horário local definido pelo Admin.
func CalcularProximoHorarioJanela(ctx context.Context, agoraUTC time.Time, janelaInicio, janelaFim string) time.Time {
	sh, sm := parseHoraMinuto(janelaInicio, 8, 0)
	eh, em := parseHoraMinuto(janelaFim, 20, 0)

	startMin := sh*60 + sm
	endMin := eh*60 + em
	if startMin >= endMin {
		return agoraUTC
	}

	localNow, _ := ConverterParaHorarioAdmin(ctx, agoraUTC)
	deltaOffset := agoraUTC.Sub(localNow)
	curMin := localNow.Hour()*60 + localNow.Minute()

	if curMin >= startMin && curMin <= endMin {
		return agoraUTC
	}

	targetLocal := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), sh, sm, 0, 0, localNow.Location())
	if curMin > endMin {
		targetLocal = targetLocal.AddDate(0, 0, 1)
	}
	return targetLocal.Add(deltaOffset).UTC()
}

// EnfileirarAlertasDeMovimentacoes agenda notificações por e-mail para movimentações inéditas
// detectadas em um processo da carteira, com deduplicação e respeito à janela de silêncio noturna.
func EnfileirarAlertasDeMovimentacoes(ctx context.Context, proc *models.ProcessoJuridico, movs []models.ProcessoMovimentacao, primeiraCarga bool) int {
	if ctx == nil || proc == nil || proc.ID <= 0 || len(movs) == 0 {
		return 0
	}
	if !proc.NotificarAdvogado && !proc.NotificarCliente {
		return 0
	}

	var (
		cli models.Cliente
		err error
	)
	func() {
		defer func() { _ = recover() }()
		cli, err = model.Find[models.Cliente](ctx, proc.ClienteID)
	}()
	if err != nil || !cli.Ativo || !cli.AlertasHabilitados || !cli.AlertaEmailAtivo {
		return 0
	}

	type destAlvo struct {
		tipo  string
		nome  string
		email string
	}
	var destinos []destAlvo

	if proc.NotificarAdvogado {
		emailAdv := strings.TrimSpace(cli.AlertaEmailDestino)
		if emailAdv == "" {
			emailAdv = strings.TrimSpace(cli.Email)
		}
		if strings.Contains(emailAdv, "@") {
			nomeAdv := strings.TrimSpace(cli.WhitelabelNome)
			if nomeAdv == "" {
				nomeAdv = strings.TrimSpace(cli.Nome)
			}
			destinos = append(destinos, destAlvo{tipo: "advogado", nome: nomeAdv, email: emailAdv})
		}
	}

	if proc.NotificarCliente && proc.ClienteAdvogadoID != nil && *proc.ClienteAdvogadoID > 0 {
		if ca, errCA := model.Find[models.ClienteAdvogado](ctx, *proc.ClienteAdvogadoID); errCA == nil {
			emailCli := strings.TrimSpace(ca.Email)
			if ca.Ativo && strings.Contains(emailCli, "@") {
				destinos = append(destinos, destAlvo{tipo: "cliente", nome: strings.TrimSpace(ca.Nome), email: emailCli})
			}
		}
	}

	if len(destinos) == 0 {
		return 0
	}

	nowUTC := time.Now().UTC()
	agendadoPara := CalcularProximoHorarioJanela(ctx, nowUTC, cli.AlertaJanelaInicio, cli.AlertaJanelaFim)
	corteHistorico := nowUTC.AddDate(0, 0, -7)

	enfileirados := 0
	for _, mov := range movs {
		if mov.ID <= 0 {
			continue
		}
		// Na 1ª carga histórica do processo ou quando houver marco inicial de acompanhamento,
		// evita disparar alertas para atos históricos anteriores ao acompanhamento.
		if primeiraCarga && mov.DataMovimento != nil && mov.DataMovimento.Before(corteHistorico) {
			continue
		}
		if proc.AcompanhadoDesdeEm != nil && mov.DataMovimento != nil && mov.DataMovimento.Before(proc.AcompanhadoDesdeEm.Add(-24*time.Hour)) {
			continue
		}

		resumo := strings.TrimSpace(mov.Descricao)
		if comp := strings.TrimSpace(mov.Complemento); comp != "" {
			if len(comp) > 180 {
				comp = comp[:180] + "..."
			}
			resumo = resumo + " — " + comp
		}
		if len(resumo) > 360 {
			resumo = resumo[:360] + "..."
		}

		for _, d := range destinos {
			res, execErr := db.Exec(ctx, `
				INSERT OR IGNORE INTO fila_alertas_processos
					(cliente_id, processo_juridico_id, canal, destinatario_tipo, destinatario_nome, destinatario_contato,
					 movimentacao_id, resumo, data_movimentacao, status, tentativas, agendado_para, created_at, updated_at)
				VALUES (?, ?, 'email', ?, ?, ?, ?, ?, ?, 'pendente', 0, ?, ?, ?)
			`, cli.ID, proc.ID, d.tipo, d.nome, d.email, mov.ID, resumo, mov.DataFormatada, agendadoPara, nowUTC, nowUTC)
			if execErr == nil && res != nil {
				if aff, _ := res.RowsAffected(); aff > 0 {
					enfileirados++
				}
			}
		}
	}

	return enfileirados
}

// ProcessarFilaAlertasEmail agrupa alertas pendentes vencidos por processo/destinatário
// para enviar 1 único e-mail consolidado White-label em vez de vários e-mails picados.
func ProcessarFilaAlertasEmail(ctx context.Context, limite int) (processados int, enviados int, falhos int) {
	return ProcessarFilaAlertasEmailComSender(ctx, limite, nil)
}

func ProcessarFilaAlertasEmailComSender(
	ctx context.Context,
	limite int,
	sender func(context.Context, mail.Message) error,
) (processados int, enviados int, falhos int) {
	if ctx == nil {
		return 0, 0, 0
	}
	if limite <= 0 {
		limite = 200
	}
	nowUTC := time.Now().UTC()

	itens, err := db.Select[FilaAlertaProcesso](ctx, `
		SELECT id, cliente_id, processo_juridico_id, canal, destinatario_tipo, destinatario_nome,
		       destinatario_contato, movimentacao_id, resumo, data_movimentacao, status, tentativas, agendado_para
		FROM fila_alertas_processos
		WHERE canal = 'email' AND status = 'pendente' AND agendado_para <= ?
		ORDER BY agendado_para ASC, id ASC
		LIMIT ?
	`, nowUTC, limite)
	if err != nil || len(itens) == 0 {
		return 0, 0, 0
	}

	type grupoKey struct {
		clienteID int64
		procID    int64
		tipo      string
		contato   string
	}
	grupos := make(map[grupoKey][]FilaAlertaProcesso)
	var ordem []grupoKey

	for _, it := range itens {
		k := grupoKey{
			clienteID: it.ClienteID,
			procID:    it.ProcessoJuridicoID,
			tipo:      it.DestinatarioTipo,
			contato:   it.DestinatarioContato,
		}
		if _, exists := grupos[k]; !exists {
			ordem = append(ordem, k)
		}
		grupos[k] = append(grupos[k], it)
	}

	for _, k := range ordem {
		lote := grupos[k]
		processados += len(lote)

		cli, errCli := model.Find[models.Cliente](ctx, k.clienteID)
		proc, errProc := model.Find[models.ProcessoJuridico](ctx, k.procID)
		if errCli != nil || errProc != nil || !cli.Ativo || !cli.AlertasHabilitados || !cli.AlertaEmailAtivo {
			marcarGrupoAlerta(ctx, lote, "ignorado", "Cliente ou recurso de alertas desabilitado.", nowUTC)
			continue
		}

		assunto, corpoHTML, corpoTexto := renderEmailAlertaConsolidado(cli, proc, lote)
		destNome := lote[0].DestinatarioNome
		msg := mail.Message{
			To:      []mail.Address{{Email: k.contato, Name: destNome}},
			Subject: assunto,
			HTML:    corpoHTML,
			Text:    corpoTexto,
		}
		var errSend error
		if sender != nil {
			errSend = sender(ctx, msg)
		} else {
			errSend = EnviarEmailClienteOuSistema(ctx, cli, msg)
		}
		if errSend != nil {
			falhos += len(lote)
			reagendarOuFalharGrupoAlerta(ctx, lote, errSend.Error(), nowUTC)
			continue
		}

		enviados += len(lote)
		marcarGrupoAlerta(ctx, lote, "enviado", "", nowUTC)
	}

	return processados, enviados, falhos
}

func marcarGrupoAlerta(ctx context.Context, lote []FilaAlertaProcesso, status, msg string, now time.Time) {
	for _, it := range lote {
		if status == "enviado" {
			_, _ = db.Exec(ctx, `UPDATE fila_alertas_processos SET status = ?, enviado_em = ?, erro_msg = '', updated_at = ? WHERE id = ?`, status, now, now, it.ID)
		} else {
			_, _ = db.Exec(ctx, `UPDATE fila_alertas_processos SET status = ?, erro_msg = ?, updated_at = ? WHERE id = ?`, status, msg, now, it.ID)
		}
	}
}

func reagendarOuFalharGrupoAlerta(ctx context.Context, lote []FilaAlertaProcesso, errMsg string, now time.Time) {
	if len(errMsg) > 350 {
		errMsg = errMsg[:350]
	}
	proxima := now.Add(10 * time.Minute)
	for _, it := range lote {
		tent := it.Tentativas + 1
		novoStatus := "pendente"
		if tent >= 3 {
			novoStatus = "falhou"
		}
		_, _ = db.Exec(ctx, `
			UPDATE fila_alertas_processos
			SET status = ?, tentativas = ?, agendado_para = ?, erro_msg = ?, updated_at = ?
			WHERE id = ?
		`, novoStatus, tent, proxima, errMsg, now, it.ID)
	}
}

func EnviarEmailTesteAlerta(ctx context.Context, cli models.Cliente, destinoEmail string) error {
	destino := strings.TrimSpace(destinoEmail)
	if destino == "" {
		destino = strings.TrimSpace(cli.AlertaEmailDestino)
	}
	if destino == "" {
		destino = strings.TrimSpace(cli.Email)
	}
	if !strings.Contains(destino, "@") {
		return fmt.Errorf("informe um endereço de e-mail válido para o teste")
	}

	procExemplo := models.ProcessoJuridico{
		NumeroCNJ: "5002430-32.2026.8.21.0141",
		Tribunal:  "TJRS",
		Titulo:    "Exemplo de Alerta Processual White-label",
	}
	loteExemplo := []FilaAlertaProcesso{
		{
			DestinatarioTipo:    "advogado",
			DestinatarioNome:    cli.Nome,
			DestinatarioContato: destino,
			DataMovimentacao:    time.Now().Format("02/01/2006 15:04"),
			Resumo:              "Juntada de petição / Conclusos para decisão (mensagem de teste do módulo de Alertas).",
		},
	}
	assunto, corpoHTML, corpoTexto := renderEmailAlertaConsolidado(cli, procExemplo, loteExemplo)
	smtpCfg, err := ResolverSMTPCliente(ctx, cli)
	if err != nil {
		return err
	}
	if smtpCfg == nil {
		return fmt.Errorf("nenhum servidor SMTP ativo (configure um SMTP próprio ou ative o SMTP Global do Sistema no Admin)")
	}
	return EnviarViaSMTP(ctx, *smtpCfg, mail.Message{
		To:      []mail.Address{{Email: destino, Name: cli.Nome}},
		Subject: "[Teste] " + assunto,
		HTML:    corpoHTML,
		Text:    corpoTexto,
	})
}

// DispararAlertaManual permite que o usuário dispare imediatamente um alerta por e-mail
// sobre um processo da sua carteira (para advogado, cliente final ou ambos), registrando no histórico.
func DispararAlertaManual(
	ctx context.Context,
	cli models.Cliente,
	procID int64,
	enviarAdvogado bool,
	enviarCliente bool,
	mensagemCustom string,
) (int, error) {
	return DispararAlertaManualComSender(ctx, cli, procID, enviarAdvogado, enviarCliente, mensagemCustom, nil)
}

func DispararAlertaManualComSender(
	ctx context.Context,
	cli models.Cliente,
	procID int64,
	enviarAdvogado bool,
	enviarCliente bool,
	mensagemCustom string,
	sender func(context.Context, mail.Message) error,
) (int, error) {
	if !cli.Ativo || !cli.AlertasHabilitados {
		return 0, fmt.Errorf("o módulo de alertas não está habilitado para esta conta")
	}
	if !enviarAdvogado && !enviarCliente {
		return 0, fmt.Errorf("selecione ao menos um destinatário (Advogado ou Cliente Final)")
	}

	proc, err := model.Find[models.ProcessoJuridico](ctx, procID)
	if err != nil || proc.ClienteID != cli.ID {
		return 0, fmt.Errorf("processo não encontrado na carteira do cliente")
	}

	type dest struct {
		tipo  string
		nome  string
		email string
	}
	var alvos []dest

	if enviarAdvogado {
		em := strings.TrimSpace(cli.AlertaEmailDestino)
		if em == "" {
			em = strings.TrimSpace(cli.Email)
		}
		if strings.Contains(em, "@") {
			nome := strings.TrimSpace(cli.WhitelabelNome)
			if nome == "" {
				nome = strings.TrimSpace(cli.Nome)
			}
			alvos = append(alvos, dest{tipo: "advogado", nome: nome, email: em})
		}
	}
	if enviarCliente {
		if proc.ClienteAdvogadoID == nil || *proc.ClienteAdvogadoID <= 0 {
			return 0, fmt.Errorf("este processo não possui cliente final vinculado com e-mail")
		}
		ca, errCA := model.Find[models.ClienteAdvogado](ctx, *proc.ClienteAdvogadoID)
		if errCA != nil || !strings.Contains(strings.TrimSpace(ca.Email), "@") {
			return 0, fmt.Errorf("o cliente final vinculado não possui um endereço de e-mail válido")
		}
		alvos = append(alvos, dest{tipo: "cliente", nome: strings.TrimSpace(ca.Nome), email: strings.TrimSpace(ca.Email)})
	}
	if len(alvos) == 0 {
		return 0, fmt.Errorf("nenhum endereço de e-mail válido encontrado para os destinatários selecionados")
	}

	// Busca últimas 3 movimentações para compor o resumo caso não haja apenas mensagem custom
	ultimas, _ := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		OrderByDesc("id").
		Limit(3).
		Get(ctx)

	nowUTC := time.Now().UTC()
	var itens []FilaAlertaProcesso
	msgTrim := strings.TrimSpace(mensagemCustom)
	if msgTrim != "" {
		itens = append(itens, FilaAlertaProcesso{
			DataMovimentacao: nowUTC.Format("02/01/2006 15:04"),
			Resumo:           msgTrim,
		})
	}
	for _, m := range ultimas {
		res := strings.TrimSpace(m.Descricao)
		if comp := strings.TrimSpace(m.Complemento); comp != "" {
			res += " — " + comp
		}
		itens = append(itens, FilaAlertaProcesso{
			DataMovimentacao: m.DataFormatada,
			Resumo:           res,
		})
	}
	if len(itens) == 0 {
		itens = append(itens, FilaAlertaProcesso{
			DataMovimentacao: nowUTC.Format("02/01/2006 15:04"),
			Resumo:           "Atualização manual registrada pelo escritório para acompanhamento do processo.",
		})
	}

	enviados := 0
	for idx, a := range alvos {
		loteDest := make([]FilaAlertaProcesso, len(itens))
		copy(loteDest, itens)
		loteDest[0].DestinatarioTipo = a.tipo
		loteDest[0].DestinatarioNome = a.nome
		loteDest[0].DestinatarioContato = a.email

		assunto, corpoHTML, corpoTexto := renderEmailAlertaConsolidado(cli, proc, loteDest)
		msg := mail.Message{
			To:      []mail.Address{{Email: a.email, Name: a.nome}},
			Subject: assunto,
			HTML:    corpoHTML,
			Text:    corpoTexto,
		}
		var errSend error
		if sender != nil {
			errSend = sender(ctx, msg)
		} else {
			errSend = EnviarEmailClienteOuSistema(ctx, cli, msg)
		}

		resumoAudit := itens[0].Resumo
		if len(resumoAudit) > 360 {
			resumoAudit = resumoAudit[:360] + "..."
		}
		movSyntheticID := -(nowUTC.UnixNano() + int64(idx+1))
		if errSend != nil {
			_, _ = db.Exec(ctx, `
				INSERT INTO fila_alertas_processos
					(cliente_id, processo_juridico_id, canal, destinatario_tipo, destinatario_nome, destinatario_contato,
					 movimentacao_id, resumo, data_movimentacao, status, tentativas, agendado_para, erro_msg, created_at, updated_at)
				VALUES (?, ?, 'email', ?, ?, ?, ?, ?, ?, 'falhou', 1, ?, ?, ?, ?)
			`, cli.ID, proc.ID, a.tipo, a.nome, a.email, movSyntheticID, "[Manual] "+resumoAudit, itens[0].DataMovimentacao, nowUTC, errSend.Error(), nowUTC, nowUTC)
			return enviados, errSend
		}

		_, _ = db.Exec(ctx, `
			INSERT INTO fila_alertas_processos
				(cliente_id, processo_juridico_id, canal, destinatario_tipo, destinatario_nome, destinatario_contato,
				 movimentacao_id, resumo, data_movimentacao, status, tentativas, agendado_para, enviado_em, created_at, updated_at)
			VALUES (?, ?, 'email', ?, ?, ?, ?, ?, ?, 'enviado', 1, ?, ?, ?, ?)
		`, cli.ID, proc.ID, a.tipo, a.nome, a.email, movSyntheticID, "[Manual] "+resumoAudit, itens[0].DataMovimentacao, nowUTC, nowUTC, nowUTC, nowUTC)
		enviados++
	}

	return enviados, nil
}

const tplEmailAlertaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<body style="margin:0;padding:24px;background:#f8fafc;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#0f172a;">
  <div style="max-width:620px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:16px;overflow:hidden;">
    <div style="background:#0f172a;padding:20px 24px;color:#ffffff;">
      <div style="font-size:16px;font-weight:700;">{{.Marca}}</div>
      {{if .Cabecalho}}<div style="font-size:12px;color:#cbd5e1;margin-top:4px;">{{.Cabecalho}}</div>{{end}}
    </div>
    <div style="padding:24px;">
      <p style="margin:0 0 12px;font-size:14px;">Olá{{if .DestinatarioNome}}, <strong>{{.DestinatarioNome}}</strong>{{end}}.</p>
      <p style="margin:0 0 16px;font-size:14px;color:#334155;">
        Foram registradas <strong>{{.Quantidade}}</strong> nova(s) movimentação(ões) no processo abaixo:
      </p>
      <div style="background:#f1f5f9;border-radius:12px;padding:14px 16px;margin-bottom:18px;">
        <div style="font-family:monospace;font-size:15px;font-weight:700;color:#0f172a;">{{.NumeroCNJ}}</div>
        {{if .Tribunal}}<div style="font-size:12px;color:#475569;margin-top:4px;">Tribunal: <strong>{{.Tribunal}}</strong></div>{{end}}
        {{if .Titulo}}<div style="font-size:12px;color:#475569;margin-top:2px;">{{.Titulo}}</div>{{end}}
      </div>
      <div style="margin-bottom:20px;">
        {{range .Itens}}
        <div style="border-left:3px solid #4f46e5;padding:8px 12px;margin-bottom:10px;background:#f8fafc;border-radius:0 8px 8px 0;">
          <div style="font-size:11px;font-weight:700;color:#4f46e5;">{{if .DataMovimentacao}}{{.DataMovimentacao}}{{else}}Andamento recente{{end}}</div>
          <div style="font-size:13px;color:#1e293b;margin-top:3px;">{{.Resumo}}</div>
        </div>
        {{end}}
      </div>
      {{if .LinkTribunal}}
      <a href="{{.LinkTribunal}}" style="display:inline-block;background:#4f46e5;color:#ffffff;text-decoration:none;padding:10px 18px;border-radius:10px;font-size:13px;font-weight:600;">
        Consultar no Tribunal ↗
      </a>
      {{end}}
    </div>
    <div style="padding:14px 24px;background:#f8fafc;border-top:1px solid #e2e8f0;font-size:11px;color:#64748b;">
      Notificação automática enviada por {{.Marca}}.
    </div>
  </div>
</body>
</html>`

var parsedEmailAlertaTpl = template.Must(template.New("alerta_email").Parse(tplEmailAlertaHTML))

func renderEmailAlertaConsolidado(cli models.Cliente, proc models.ProcessoJuridico, lote []FilaAlertaProcesso) (assunto, htmlOut, textOut string) {
	marca := strings.TrimSpace(cli.WhitelabelNome)
	if marca == "" {
		marca = "Robô Jurídico"
	}
	cabecalho := strings.TrimSpace(cli.WhitelabelCabecalho)
	parsedCNJ := cnj.Parse(proc.NumeroCNJ)
	linkTribunal := cnj.GerarLinkTribunal(proc.NumeroCNJ, proc.Tribunal, "", parsedCNJ.OrigemCodigo)

	assunto = fmt.Sprintf("[%s] %d nova(s) movimentação(ões) — %s", marca, len(lote), proc.NumeroCNJ)

	var htmlBuf bytes.Buffer
	_ = parsedEmailAlertaTpl.Execute(&htmlBuf, map[string]any{
		"Marca":            marca,
		"Cabecalho":        cabecalho,
		"DestinatarioNome": lote[0].DestinatarioNome,
		"Quantidade":       len(lote),
		"NumeroCNJ":        proc.NumeroCNJ,
		"Tribunal":         proc.Tribunal,
		"Titulo":           proc.Titulo,
		"Itens":            lote,
		"LinkTribunal":     linkTribunal,
	})

	var txt strings.Builder
	txt.WriteString(fmt.Sprintf("%s — Atualização Processual\n", marca))
	txt.WriteString(fmt.Sprintf("Processo: %s (%s)\n", proc.NumeroCNJ, proc.Tribunal))
	if proc.Titulo != "" {
		txt.WriteString(fmt.Sprintf("Partes: %s\n", proc.Titulo))
	}
	txt.WriteString("\nNovas movimentações:\n")
	for _, it := range lote {
		txt.WriteString(fmt.Sprintf("- [%s] %s\n", it.DataMovimentacao, it.Resumo))
	}
	if linkTribunal != "" {
		txt.WriteString(fmt.Sprintf("\nAbrir no tribunal: %s\n", linkTribunal))
	}

	return assunto, htmlBuf.String(), txt.String()
}
