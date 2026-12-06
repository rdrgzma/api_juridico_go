package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCRMEtapasTable(ctx context.Context) error {
	return schema.Create(ctx, "crm_etapas", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Length(50).Unique()
		table.String("nome").Length(80)
		table.String("cor").Length(24).Default("slate")
		table.Integer("ordem").Default(0).Index()
		table.Boolean("padrao_inicial").Default(false)
		table.Boolean("eh_convertido").Default(false)
		table.Timestamps()
	})
}
