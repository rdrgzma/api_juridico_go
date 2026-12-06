package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
	"app/services"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("coletar-indices-economicos", func(ctx context.Context) error {
		services.From(ctx).Coletor.Executar(ctx)
		return nil
	}).DailyAt("06:00")

	s.Call("gerar-relatorios-processos", func(ctx context.Context) error {
		_, _, _ = actions.ExecutarRelatoriosAgendados(ctx)
		return nil
	}).Hourly()

	s.Call("monitorar-webhooks-juridicos", func(ctx context.Context) error {
		_, _, _ = actions.ExecutarMonitoramentoWebhooks(ctx)
		return nil
	}).Hourly()
}
