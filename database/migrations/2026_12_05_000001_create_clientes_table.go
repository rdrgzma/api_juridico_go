package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createClientesTable(ctx context.Context) error {
	return schema.Create(ctx, "clientes", func(table *schema.Blueprint) {
		table.ID()
		table.String("nome")
		table.String("email").Index()
		table.String("empresa").Default("")
		table.String("plano").Length(50).Default("basico")
		table.Integer("valor_mensal_centavos").Default(0)
		table.Integer("limite_mensal").Default(1000)
		table.Integer("limite_por_minuto").Default(60)
		table.Boolean("ativo").Default(true)
		table.Text("observacoes").Nullable()
		table.Timestamps()
	})
}
