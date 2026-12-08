package commands

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/schedule"

	"app/actions"
	"app/services"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("coletar-indices-economicos", func(ctx context.Context) error {
		services.From(ctx).Coletor.Executar(ctx)
		return nil
	}).DailyAt("06:00")

	s.Call("processar-fila-retry-cnj", func(ctx context.Context) error {
		res := actions.ProcessarFilaSincronizacaoCNJComMetricas(ctx, 100, "scheduler")
		if res.ItensProcessados > 0 || res.ItensComErro > 0 {
			slog.InfoContext(ctx, "Fila CNJ processada pelo scheduler",
				"processados", res.ItensProcessados,
				"concluidos", res.ItensConcluidos,
				"reagendados", res.ItensReagendados,
				"com_erro", res.ItensComErro,
				"pendentes", res.PendentesRestantes,
				"duracao_ms", res.DuracaoMs,
			)
		}
		return nil
	}).EveryFiveMinutes().WithoutOverlappingFor(4 * time.Minute)

	s.Call("processar-fila-alertas-email", func(ctx context.Context) error {
		_, _, _ = actions.ProcessarFilaAlertasEmail(ctx, 200)
		return nil
	}).EveryFiveMinutes().WithoutOverlappingFor(4 * time.Minute)

	s.Call("sincronizar-carteiras-madrugada", func(ctx context.Context) error {
		_, _, _ = actions.SincronizarCarteirasEmLote(ctx, 500)
		return nil
	}).DailyAt("03:30").WithoutOverlappingFor(30 * time.Minute)

	s.Call("gerar-relatorios-processos", func(ctx context.Context) error {
		_, _, _ = actions.ExecutarRelatoriosAgendados(ctx)
		return nil
	}).Hourly()

	s.Call("monitorar-webhooks-juridicos", func(ctx context.Context) error {
		_, _, _ = actions.ExecutarMonitoramentoWebhooks(ctx)
		return nil
	}).Hourly()
}
