package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlanosTable(ctx context.Context) error {
	return schema.Create(ctx, "planos", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(60).Unique()
		table.String("nome").Length(120)
		table.Text("descricao").Nullable()
		table.String("perfil_padrao").Length(20).Default("api")
		table.Integer("valor_mensal_centavos").Default(0)
		table.Integer("limite_mensal").Default(1000)
		table.Integer("limite_por_minuto").Default(60)
		table.Boolean("ativo").Default(true)
		table.Integer("ordem").Default(0)
		table.Timestamps()
	})
}
