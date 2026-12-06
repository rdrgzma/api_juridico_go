package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebhooksTable(ctx context.Context) error {
	return schema.Create(ctx, "webhooks", func(table *schema.Blueprint) {
		table.ID()
		table.String("public_id").Length(64).Unique()
		table.ForeignID("cliente_id").Nullable().References("clientes").CascadeOnDelete()
		table.String("tipo_alvo").Length(20)
		table.String("alvo").Length(120)
		table.String("url_destino")
		table.String("segredo").Default("")
		table.JSON("eventos").Default("[]")
		table.Boolean("ativo").Default(true)
		table.Timestamps()

		table.Index("cliente_id", "ativo")
	})
}
