package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions"
)

type SincronizarCNJ struct{}

func (*SincronizarCNJ) Name() string { return "juridico:sincronizar-cnj" }
func (*SincronizarCNJ) Description() string {
	return "Processa a fila de re-tentativas 429/timeout do DataJud e pré-aquece carteiras ativas em lote por tribunal"
}

func (*SincronizarCNJ) Run(ctx context.Context, c *console.Console) error {
	c.Info("1/2 Processando fila de re-tentativas assíncronas do DataJud/CNJ...")
	verif, sinc, reag := actions.ProcessarFilaSincronizacaoCNJ(ctx, 150)
	c.Line(fmt.Sprintf("    Fila CNJ: %d verificado(s), %d sincronizado(s), %d reagendado(s).", verif, sinc, reag))

	c.Info("2/2 Sincronizando carteiras ativas em lote por tribunal (terms query)...")
	total, okCount, novasMovs := actions.SincronizarCarteirasEmLote(ctx, 300)
	c.Line(fmt.Sprintf("    Carteiras: %d CNJ distinto(s), %d obtido(s) no DataJud, +%d nova(s) movimentação(ões).", total, okCount, novasMovs))

	return nil
}
