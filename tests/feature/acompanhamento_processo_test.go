package feature_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/actions"
	"app/juridico/domain"
	"app/juridico/orquestrador"
	"app/models"
	"app/tests"
)

func TestAcompanhamentoProcessoPontoInicialDeduplicacaoCancelamentoEAgenda(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cli, userAdv, _ := createPortalUserComPerfil(t, client, "acomp-tjrs@escritorio.com.br", "segredo123", models.PerfilAmbos, 100)
	cli.AlertasHabilitados = true
	cli.AcompanhamentoHabilitado = true
	cli.AlertaEmailAtivo = true
	cli.AlertaEmailDestino = "alertas@acomp.com.br"
	cli.AlertaJanelaInicio = "00:00"
	cli.AlertaJanelaFim = "23:59"
	cli.AgendaHabilitada = true
	if err := model.Save(ctx, &cli); err != nil {
		t.Fatal(err)
	}

	cnjAlvo := "5002430-32.2026.8.21.0141"
	digAlvo := "50024303220268210141"

	// Snapshot L2 pré-existente com ato histórico antigo (não deve gerar alerta ao ativar acompanhamento)
	dataHistorica := time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC)
	orquestrador.NovaSQLitePersistencia().SalvarSnapshot(ctx, &domain.Processo{
		Numero:        cnjAlvo,
		NumeroDigitos: digAlvo,
		Tribunal:      "TJRS",
		Movimentacoes: []domain.Movimentacao{
			{
				Data:          dataHistorica,
				DataFormatada: "10/01/2026",
				Tipo:          "despacho",
				Descricao:     "Despacho histórico antigo",
				Fonte:         "datajud",
				IDExterno:     "hist-001",
			},
		},
	}, true)

	// 1. Ativar "Acompanhar processo" via endpoint real do Portal Web
	respAcomp := client.ActingAs(&userAdv).PostJSON("/portal/web/processos/acompanhar", map[string]any{
		"numero": cnjAlvo,
	}).AssertOK()
	if !strings.Contains(respAcomp.Body, `"acompanhando":true`) {
		t.Fatalf("esperava acompanhando=true na resposta, obteve: %s", respAcomp.Body)
	}

	// Confirma que o histórico antigo NÃO gerou nenhum alerta
	type cntRow struct {
		Total int `db:"total"`
	}
	alertasHist, _ := db.Select[cntRow](ctx, `SELECT COUNT(*) AS total FROM fila_alertas_processos WHERE cliente_id = ?`, cli.ID)
	if len(alertasHist) > 0 && alertasHist[0].Total != 0 {
		t.Fatalf("esperava 0 alertas para atos históricos anteriores ao acompanhamento, obteve %d", alertasHist[0].Total)
	}

	// 2. Sincroniza duas vezes o mesmo evento inédito -> gera exatamente 1 único alerta
	agora := time.Now().UTC()
	eventoNovo := &domain.Processo{
		Numero:        cnjAlvo,
		NumeroDigitos: digAlvo,
		Tribunal:      "TJRS",
		Movimentacoes: []domain.Movimentacao{
			{
				Data:          agora,
				DataFormatada: agora.Format("02/01/2006"),
				Tipo:          "intimacao",
				Descricao:     "Intimação eletrônica com prazo de 15 dias",
				Complemento:   "Manifestação no prazo de 15 dias úteis.",
				Fonte:         "comunica",
				IDExterno:     "comunica-777",
			},
		},
	}
	novas1, _, _ := actions.SincronizarMovimentacoesDeConsulta(ctx, cli.ID, eventoNovo)
	novas2, _, _ := actions.SincronizarMovimentacoesDeConsulta(ctx, cli.ID, eventoNovo)
	if novas1 != 1 || novas2 != 0 {
		t.Fatalf("esperava 1 novidade na 1ª sync e 0 na repetição, obteve novas1=%d novas2=%d", novas1, novas2)
	}

	var enviados []mail.Message
	_, envCount, failCount := actions.ProcessarFilaAlertasEmailComSender(ctx, 50, func(_ context.Context, m mail.Message) error {
		enviados = append(enviados, m)
		return nil
	})
	if envCount != 1 || failCount != 0 || len(enviados) != 1 {
		t.Fatalf("esperava 1 único e-mail enviado para a novidade, obteve env=%d fail=%d len=%d", envCount, failCount, len(enviados))
	}

	// Reprocessar ou sincronizar novamente não duplica alerta
	actions.SincronizarMovimentacoesDeConsulta(ctx, cli.ID, eventoNovo)
	totalAlertas, _ := db.Select[cntRow](ctx, `SELECT COUNT(*) AS total FROM fila_alertas_processos WHERE cliente_id = ?`, cli.ID)
	if len(totalAlertas) == 0 || totalAlertas[0].Total != 1 {
		t.Fatalf("esperava exatamente 1 registro na fila de alertas após repetição, obteve %+v", totalAlertas)
	}

	// 3. Cancelar acompanhamento ("Parar de acompanhar")
	respParar := client.ActingAs(&userAdv).PostJSON("/portal/web/processos/parar-acompanhar", map[string]any{
		"numero": cnjAlvo,
	}).AssertOK()
	if !strings.Contains(respParar.Body, `"acompanhando":false`) {
		t.Fatalf("esperava acompanhando=false ao parar acompanhamento, obteve: %s", respParar.Body)
	}

	// Novo evento após parar de acompanhar não gera alerta
	eventoPosCancelamento := &domain.Processo{
		Numero:        cnjAlvo,
		NumeroDigitos: digAlvo,
		Tribunal:      "TJRS",
		Movimentacoes: []domain.Movimentacao{
			{
				Data:          agora.Add(time.Minute),
				DataFormatada: agora.Format("02/01/2006"),
				Tipo:          "despacho",
				Descricao:     "Despacho após cancelamento",
				Fonte:         "datajud",
				IDExterno:     "pos-cancel-1",
			},
		},
	}
	_, _, _ = actions.SincronizarMovimentacoesDeConsulta(ctx, cli.ID, eventoPosCancelamento)
	totalPos, _ := db.Select[cntRow](ctx, `SELECT COUNT(*) AS total FROM fila_alertas_processos WHERE cliente_id = ?`, cli.ID)
	if len(totalPos) == 0 || totalPos[0].Total != 1 {
		t.Fatalf("não esperava novo alerta após parar acompanhamento, total=%+v", totalPos)
	}

	// 4. Criação de compromisso na Agenda após confirmação do calculador de prazos
	agendaResp := client.ActingAs(&userAdv).PostJSON("/portal/agenda", map[string]any{
		"titulo":          "Prazo fatal (15d) — 5002430-32.2026.8.21.0141",
		"tipo":            "prazo",
		"numero_processo": cnjAlvo,
		"tribunal":        "TJRS",
		"inicio_em":       agora.AddDate(0, 0, 15).Format("2006-01-02") + "T18:00",
		"descricao":       "Calculado a partir da intimação comunica-777",
		"origem":          "calculador_prazos",
	}).AssertRedirect("/portal/agenda")

	totalAgenda, _ := db.Select[cntRow](ctx, `SELECT COUNT(*) AS total FROM agenda_eventos WHERE cliente_id = ? AND numero_processo = ?`, cli.ID, cnjAlvo)
	if len(totalAgenda) == 0 || totalAgenda[0].Total != 1 {
		t.Fatalf("esperava compromisso criado na agenda após confirmação, obteve %+v (body=%s)", totalAgenda, agendaResp.Body)
	}
}

func TestAcompanhamentoProcessoGovernancaPorPlanoECliente(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cli, userAdv, _ := createPortalUserComPerfil(t, client, "acomp-gov@escritorio.com.br", "segredo123", models.PerfilAmbos, 100)
	cli.AcompanhamentoHabilitado = false
	if err := model.Save(ctx, &cli); err != nil {
		t.Fatal(err)
	}

	cnjAlvo := "5002430-32.2026.8.21.0141"

	// Sem acompanhamento habilitado no plano ou no cliente -> 403
	respBloq := client.ActingAs(&userAdv).PostJSON("/portal/web/processos/acompanhar", map[string]any{
		"numero": cnjAlvo,
	}).AssertStatus(403)
	if !strings.Contains(respBloq.Body, `"recurso_nao_habilitado"`) {
		t.Fatalf("esperava codigo recurso_nao_habilitado, obteve: %s", respBloq.Body)
	}

	// Ao transferir para um plano com IncluiAcompanhamento=true e sincronizar limites -> 200
	planoPro := models.PlanoConfig{
		Slug:                 "pro-acomp",
		Nome:                 "Pro Acompanhamento",
		PerfilPadrao:         models.PerfilAmbos,
		LimiteMensal:         1000,
		LimitePorMinuto:      60,
		IncluiAcompanhamento: true,
		Ativo:                true,
	}
	if err := actions.TransferirClienteParaPlano(ctx, &cli, planoPro, true, false); err != nil {
		t.Fatal(err)
	}
	if !cli.AcompanhamentoHabilitado {
		t.Fatalf("esperava AcompanhamentoHabilitado=true após transferência para plano com IncluiAcompanhamento=true")
	}

	respOk := client.ActingAs(&userAdv).PostJSON("/portal/web/processos/acompanhar", map[string]any{
		"numero": cnjAlvo,
	}).AssertOK()
	if !strings.Contains(respOk.Body, `"acompanhando":true`) {
		t.Fatalf("esperava acompanhando=true após liberação pelo plano, obteve: %s", respOk.Body)
	}
}
