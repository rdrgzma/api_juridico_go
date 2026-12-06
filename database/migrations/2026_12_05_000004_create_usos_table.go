package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsosTable(ctx context.Context) error {
	return schema.Create(ctx, "usos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").Nullable().References("clientes").CascadeOnDelete()
		table.ForeignID("chave_id").Nullable().References("chaves").NullOnDelete()
		table.Timestamp("momento").Index()
		table.String("metodo").Length(10).Default("GET")
		table.String("rota").Default("")
		table.String("caminho").Default("")
		table.Integer("status").Nullable()
		table.Integer("ms").Nullable()
		table.String("ip").Length(64).Default("")
		table.Boolean("cobravel").Default(false)
		table.Boolean("cobrado").Default(false)

		table.Index("cliente_id", "momento")
		table.Index("cliente_id", "cobrado", "momento")
	})
}
