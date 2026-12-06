package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFase1Tables(ctx context.Context) error {
	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.String("relatorio_email_destino").Length(180).Default("")
		table.String("relatorio_webhook_destino").Length(255).Default("")
		table.String("billing_provider").Length(30).Default("")
		table.String("billing_customer_id").Length(120).Default("")
		table.String("billing_subscription_id").Length(120).Default("")
		table.String("billing_status").Length(30).Default("ativo")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "assinaturas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.String("plano_slug").Length(60)
		table.String("provider").Length(30).Default("manual") // asaas, stripe, mercadopago, manual
		table.String("external_id").Length(120).Index()
		table.String("checkout_url").Length(500).Default("")
		table.String("status").Length(30).Default("pendente").Index()
		table.Integer("valor_centavos").Default(0)
		table.Timestamp("pago_em").Nullable()
		table.Timestamps()
	})
}
