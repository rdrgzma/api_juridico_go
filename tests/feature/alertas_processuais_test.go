package feature_test

import (
	"context"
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
