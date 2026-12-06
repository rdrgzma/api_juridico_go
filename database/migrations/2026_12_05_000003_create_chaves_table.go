package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChavesTable(ctx context.Context) error {
	return schema.Create(ctx, "chaves", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.String("nome").Default("")
		table.String("prefixo").Length(40)
		table.String("hash").Length(64).Unique()
		table.Timestamp("revogada_em").Nullable()
		table.Timestamp("ultimo_uso").Nullable()
		table.Timestamps()

		table.Index("cliente_id", "revogada_em")
	})
}
