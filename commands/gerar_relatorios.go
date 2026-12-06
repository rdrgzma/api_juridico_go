package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions"
)

type GerarRelatorios struct{}

func (*GerarRelatorios) Name() string { return "juridico:gerar-relatorios" }
func (*GerarRelatorios) Description() string {
	return "Gera relatórios periódicos (diários, semanais, quinzenais ou mensais) de processos para clientes habilitados"
}

func (*GerarRelatorios) Run(ctx context.Context, c *console.Console) error {
	c.Info("Verificando agendamentos de relatórios de processos...")

	gerados, ignorados, erros := actions.ExecutarRelatoriosAgendados(ctx)
	c.Line(fmt.Sprintf("Execução concluída: %d relatório(s) gerado(s), %d cliente(s) fora da janela.", gerados, ignorados))

	for _, msg := range erros {
		c.Warn(msg)
	}

	return nil
}
