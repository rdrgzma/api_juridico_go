package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/actions"
)

type VerificarWebhooks struct{}

func (*VerificarWebhooks) Name() string { return "juridico:verificar-webhooks" }
func (*VerificarWebhooks) Description() string {
	return "Verifica processos e OABs monitorados e dispara webhooks HMAC-SHA256"
}

func (*VerificarWebhooks) Run(ctx context.Context, c *console.Console) error {
	c.Info("Verificando webhooks ativos...")
	verificados, disparados, errs := actions.ExecutarMonitoramentoWebhooks(ctx)
	c.Line(fmt.Sprintf("Concluído: %d verificado(s), %d disparado(s).", verificados, disparados))
	for _, msg := range errs {
		c.Warn(msg)
	}
	return nil
}
