package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/services"
)

type ColetarIndices struct{}

func (*ColetarIndices) Name() string { return "juridico:coletar-indices" }
func (*ColetarIndices) Description() string {
	return "Coleta e atualiza índices econômicos e tabelas de tribunais (Bacen SGS, IBGE SIDRA e Tribunais)"
}

func (*ColetarIndices) Run(ctx context.Context, c *console.Console) error {
	c.Info("Iniciando coleta de índices econômicos...")

	rel := services.From(ctx).Coletor.Executar(ctx)
	c.Line(fmt.Sprintf("Coleta concluída: %d pontos atualizados em %d fontes.",
		rel.TotalPontosAtualizados, len(rel.FontesProcessadas)))

	for fonte, msg := range rel.Erros {
		c.Warn(fmt.Sprintf("Aviso (%s): %s", fonte, msg))
	}

	return nil
}
