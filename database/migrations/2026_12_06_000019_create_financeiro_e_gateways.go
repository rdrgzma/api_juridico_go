package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFinanceiroEGateways(ctx context.Context) error {
	if err := schema.Create(ctx, "configuracoes_billing", func(table *schema.Blueprint) {
		table.ID()
		table.String("provedor_padrao").Length(30).Default("asaas")
		table.String("asaas_ambiente").Length(20).Default("sandbox")
		table.Text("asaas_api_key").Default("")
		table.String("asaas_webhook_token").Length(255).Default("")
		table.String("stripe_public_key").Length(255).Default("")
		table.Text("stripe_secret_key").Default("")
		table.String("stripe_webhook_secret").Length(255).Default("")
		table.String("webhook_url_base").Length(255).Default("")
		table.Boolean("ativo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "faturas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.ForeignID("assinatura_id").Nullable().References("assinaturas").NullOnDelete()
		table.String("plano_slug").Length(60).Default("")
		table.String("provider").Length(30).Default("manual")
		table.String("external_id").Length(150).Default("").Index()
		table.String("invoice_url").Length(500).Default("")
		table.String("boleto_url").Length(500).Default("")
		table.Text("pix_copia_cola").Default("")
		table.Integer("valor_centavos").Default(0)
		table.String("status").Length(30).Default("pendente").Index()
		table.String("competencia").Length(20).Default("")
		table.String("descricao").Length(255).Default("")
		table.Timestamp("vencimento_em").Nullable()
		table.Timestamp("pago_em").Nullable()
		table.Timestamps()
	})
}
