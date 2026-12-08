package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/actions"
	"app/juridico/domain"
	"app/models"
	"app/tests"
)

func TestAlertasProcessuaisFase1EmailConsolidadoEJanela(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Governança por plano/admin: cliente sem alertas recebe 403
	cliSem, userSem, _ := createPortalUserComPerfil(t, client, "sem-alerta@escritorio.com.br", "segredo123", models.PerfilWeb, 100)
	cliSem.AlertasHabilitados = false
	_ = model.Save(ctx, &cliSem)
	client.ActingAs(&userSem).Get("/portal/alertas").AssertStatus(http.StatusForbidden)

	// 2. Cliente habilitado com marca White-label + janela ampla para disparo imediato
	cli, userAdv, _ := createPortalUserComPerfil(t, client, "com-alerta@escritorio.com.br", "segredo123", models.PerfilAmbos, 100)
	cli.AlertasHabilitados = true
	cli.AlertaEmailAtivo = true
	cli.AlertaEmailDestino = "intimacoes@bancabeta.com.br"
	cli.AlertaJanelaInicio = "00:00"
	cli.AlertaJanelaFim = "23:59"
	cli.WhitelabelNome = "Banca Beta Jurídica"
	if err := model.Save(ctx, &cli); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&userAdv).
		Get("/portal/alertas").
		AssertOK().
		AssertInertia("Portal/Alertas")

	// 3. Cliente final cadastrado + processo com notificar_advogado=true e notificar_cliente=true
	cliAdv := models.ClienteAdvogado{
		ClienteID: cli.ID,
		Nome:      "Carlos Cliente Final",
		Email:     "carlos@cliente.com.br",
		Ativo:     true,
	}
	if err := model.Create(ctx, &cliAdv); err != nil {
		t.Fatal(err)
	}

	agora := time.Now().UTC()
	proc := models.ProcessoJuridico{
		ClienteID:            cli.ID,
		ClienteAdvogadoID:    &cliAdv.ID,
		NumeroCNJ:            "5002430-32.2026.8.21.0141",
		Tribunal:             "TJRS",
		Titulo:               "Carlos × Banco",
		NotificarAdvogado:    true,
		NotificarCliente:     true,
		UltimoSincronizadoEm: &agora,
	}
	if err := model.Create(ctx, &proc); err != nil {
		t.Fatal(err)
	}

	apiProc := &domain.Processo{
		Numero:   proc.NumeroCNJ,
		Tribunal: "TJRS",
		Movimentacoes: []domain.Movimentacao{
			{
				Data:          agora,
				DataFormatada: agora.Format("02/01/2006 15:04"),
				Tipo:          "despacho",
				Descricao:     "Conclusos para decisão",
				Complemento:   "Gabinete 1ª Vara",
				IDExterno:     "mni-mov-101",
			},
			{
				Data:          agora.Add(-time.Hour),
				DataFormatada: agora.Add(-time.Hour).Format("02/01/2006 15:04"),
				Tipo:          "intimacao",
				Descricao:     "Expedida intimação eletrônica",
				Complemento:   "Prazo 15 dias",
				IDExterno:     "mni-mov-102",
			},
		},
	}

	novas, enc, _ := actions.SincronizarMovimentacoesDeConsulta(ctx, cli.ID, apiProc)
	if !enc || novas != 2 {
		t.Fatalf("esperava 2 novas movimentações sincronizadas, obteve enc=%v novas=%d", enc, novas)
	}

	// Re-executar a mesma sincronização não deve duplicar alertas
	novas2, _, _ := actions.SincronizarMovimentacoesDeConsulta(ctx, cli.ID, apiProc)
	if novas2 != 0 {
		t.Fatalf("esperava 0 duplicatas na 2ª sincronização, obteve %d", novas2)
	}

	// 4. Despacha fila capturando os e-mails consolidados: 4 itens (2 movs × 2 destinatários) -> 2 e-mails
	var msgs []mail.Message
	procCount, envCount, failCount := actions.ProcessarFilaAlertasEmailComSender(ctx, 50, func(_ context.Context, m mail.Message) error {
		msgs = append(msgs, m)
		return nil
	})
	if procCount != 4 || envCount != 4 || failCount != 0 {
		t.Fatalf("esperava 4 alertas processados e enviados sem falha, obteve proc=%d env=%d fail=%d", procCount, envCount, failCount)
	}
	if len(msgs) != 2 {
		t.Fatalf("esperava exatamente 2 e-mails consolidados (1 advogado + 1 cliente), obteve %d", len(msgs))
	}

	var sawAdv, sawCli bool
	for _, msg := range msgs {
		if !strings.Contains(msg.Subject, "[Banca Beta Jurídica] 2 nova(s) movimentação(ões)") {
			t.Fatalf("assunto consolidado inesperado: %s", msg.Subject)
		}
		if !strings.Contains(msg.HTML, "Conclusos para decisão") || !strings.Contains(msg.HTML, "Expedida intimação eletrônica") {
			t.Fatalf("esperava ambas movimentações consolidadas no HTML do e-mail")
		}
		if len(msg.To) > 0 {
			if msg.To[0].Email == "intimacoes@bancabeta.com.br" {
				sawAdv = true
			}
			if msg.To[0].Email == "carlos@cliente.com.br" {
				sawCli = true
			}
		}
	}
	if !sawAdv || !sawCli {
		t.Fatalf("esperava e-mail consolidado para advogado (%v) e cliente final (%v)", sawAdv, sawCli)
	}

	// Confirma status 'enviado' no banco
	type stRow struct {
		Total int `db:"total"`
	}
	envRows, _ := db.Select[stRow](ctx, `SELECT COUNT(*) AS total FROM fila_alertas_processos WHERE cliente_id = ? AND status = 'enviado'`, cli.ID)
	if len(envRows) == 0 || envRows[0].Total != 4 {
		t.Fatalf("esperava 4 linhas marcadas como enviado, obteve %+v", envRows)
	}

	// 5. Valida janela de silêncio noturna (03:30 BRT = 06:30 UTC -> agenda para 08:00 BRT = 11:00 UTC)
	madrugadaUTC := time.Date(2026, 12, 7, 6, 30, 0, 0, time.UTC)
	agendado := actions.CalcularProximoHorarioJanela(ctx, madrugadaUTC, "08:00", "20:00")
	if agendado.Hour() != 11 || agendado.Minute() != 0 {
		t.Fatalf("esperava agendamento às 11:00 UTC (08:00 BRT), obteve %s", agendado.Format(time.RFC3339))
	}
}

func TestAlertasSMTPAdminClienteEDisparoManual(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Admin configura SMTP padrão do sistema (senha cifrada em AES-256)
	admin := createAdminUser(t, client, "admin-smtp@juridicosaas.com.br", "segredo123")
	client.ActingAs(&admin).PutJSON("/admin/configuracoes/smtp", map[string]any{
		"smtp_ativo":           true,
		"smtp_host":            "smtp.sistema.test",
		"smtp_port":            587,
		"smtp_usuario":         "sistema@juridicosaas.com.br",
		"smtp_senha":           "senha-super-secreta-admin",
		"smtp_criptografia":    "starttls",
		"smtp_remetente_email": "noreply@juridicosaas.com.br",
		"smtp_remetente_nome":  "Plataforma Jurídica",
	}).AssertRedirect("/admin/configuracoes")

	cfg, err := model.Query[models.ConfiguracaoSistema]().OrderBy("id").First(ctx)
	if err != nil {
		t.Fatalf("erro ao carregar configuracao_sistema: %v", err)
	}
	if !strings.HasPrefix(cfg.SmtpSenhaCifrada, "v1:") {
		t.Fatalf("esperava senha SMTP do sistema cifrada com prefixo v1:, obteve %q", cfg.SmtpSenhaCifrada)
	}

	smtpSys, err := actions.ResolverSMTPSistema(ctx)
	if err != nil || smtpSys == nil {
		t.Fatalf("esperava ResolverSMTPSistema válido, obteve smtp=%+v err=%v", smtpSys, err)
	}
	if smtpSys.Host != "smtp.sistema.test" || smtpSys.Senha != "senha-super-secreta-admin" {
		t.Fatalf("SMTP do sistema resolvido incorretamente: %+v", smtpSys)
	}

	// 2. Cliente habilitado salva SMTP próprio e valida resolução (próprio vs fallback do sistema)
	cli, userAdv, _ := createPortalUserComPerfil(t, client, "smtp-cliente@escritorio.com.br", "segredo123", models.PerfilAmbos, 100)
	cli.AlertasHabilitados = true
	if err := model.Save(ctx, &cli); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&userAdv).PutJSON("/portal/alertas/config", map[string]any{
		"alerta_email_ativo":           true,
		"alerta_email_destino":         "advogado@bancasmtp.com.br",
		"alerta_janela_inicio":         "08:00",
		"alerta_janela_fim":            "20:00",
		"alerta_smtp_proprio":          true,
		"alerta_smtp_host":             "smtp.escritorio.test",
		"alerta_smtp_port":             465,
		"alerta_smtp_usuario":          "alertas@bancasmtp.com.br",
		"alerta_smtp_senha":            "senha-cliente-smtp",
		"alerta_smtp_criptografia":     "tls",
		"alerta_smtp_remetente_email":  "alertas@bancasmtp.com.br",
		"alerta_smtp_remetente_nome":   "Banca SMTP Próprio",
	}).AssertRedirect("/portal/alertas")

	cliReloaded, err := model.Find[models.Cliente](ctx, cli.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(cliReloaded.AlertaSmtpSenhaCifrada, "v1:") {
		t.Fatalf("esperava senha SMTP do cliente cifrada com prefixo v1:, obteve %q", cliReloaded.AlertaSmtpSenhaCifrada)
	}

	smtpCli, err := actions.ResolverSMTPCliente(ctx, cliReloaded)
	if err != nil || smtpCli == nil {
		t.Fatalf("esperava ResolverSMTPCliente válido, obteve smtp=%+v err=%v", smtpCli, err)
	}
	if smtpCli.Host != "smtp.escritorio.test" || smtpCli.Port != 465 || smtpCli.Senha != "senha-cliente-smtp" {
		t.Fatalf("SMTP próprio do cliente resolvido incorretamente: %+v", smtpCli)
	}

	// Ao desativar SMTP próprio, deve fazer fallback para o SMTP do sistema configurado pelo Admin
	cliReloaded.AlertaSmtpProprio = false
	_ = model.Save(ctx, &cliReloaded)
	smtpFallback, err := actions.ResolverSMTPCliente(ctx, cliReloaded)
	if err != nil || smtpFallback == nil || smtpFallback.Host != "smtp.sistema.test" {
		t.Fatalf("esperava fallback para SMTP do sistema, obteve smtp=%+v err=%v", smtpFallback, err)
	}

	// 3. Governança no disparo manual: cliente sem alertas habilitados recebe 403
	cliSem, userSem, _ := createPortalUserComPerfil(t, client, "sem-manual@escritorio.com.br", "segredo123", models.PerfilWeb, 100)
	cliSem.AlertasHabilitados = false
	_ = model.Save(ctx, &cliSem)
	client.ActingAs(&userSem).PostJSON("/portal/alertas/processos/1/disparar", map[string]any{
		"enviar_advogado": true,
	}).AssertStatus(http.StatusForbidden)

	// 4. Disparo manual imediato para advogado e cliente final + trilha de auditoria
	cliAdv := models.ClienteAdvogado{
		ClienteID: cliReloaded.ID,
		Nome:      "Maria Cliente Final",
		Email:     "maria@clientefinal.com.br",
	}
	if err := model.Create(ctx, &cliAdv); err != nil {
		t.Fatal(err)
	}
	proc := models.ProcessoJuridico{
		ClienteID:         cliReloaded.ID,
		ClienteAdvogadoID: &cliAdv.ID,
		NumeroCNJ:         "5009988-11.2025.8.21.0001",
		Tribunal:          "TJRS",
		NotificarAdvogado: true,
		NotificarCliente:  true,
	}
	if err := model.Create(ctx, &proc); err != nil {
		t.Fatal(err)
	}

	var enviados []mail.Message
	qtd, err := actions.DispararAlertaManualComSender(ctx, cliReloaded, proc.ID, true, true, "Favor providenciar manifestação até sexta-feira.", func(_ context.Context, m mail.Message) error {
		enviados = append(enviados, m)
		return nil
	})
	if err != nil {
		t.Fatalf("erro inesperado no disparo manual: %v", err)
	}
	if qtd != 2 || len(enviados) != 2 {
		t.Fatalf("esperava 2 disparos manuais (advogado + cliente), obteve qtd=%d len=%d", qtd, len(enviados))
	}
	if !strings.Contains(enviados[0].HTML, "Favor providenciar manifestação até sexta-feira.") {
		t.Fatalf("esperava mensagem personalizada no HTML do alerta manual")
	}

	// Verifica auditoria gravada na fila com status 'enviado' e movimentacao_id negativo
	type auditRow struct {
		Total int `db:"total"`
	}
	rows, err := db.Select[auditRow](ctx, fmt.Sprintf(`SELECT COUNT(*) AS total FROM fila_alertas_processos WHERE cliente_id = ? AND processo_juridico_id = ? AND status = 'enviado' AND movimentacao_id < 0`), cliReloaded.ID, proc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || rows[0].Total != 2 {
		t.Fatalf("esperava 2 registros de auditoria de disparo manual, obteve %+v", rows)
	}
}
