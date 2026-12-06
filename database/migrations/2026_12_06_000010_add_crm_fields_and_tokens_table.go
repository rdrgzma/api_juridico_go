package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCRMFieldsAndTokensTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "calculos_salvos", func(table *schema.Blueprint) {
		table.String("origem").Length(40).Default("calculadora").Index()
		table.String("tags").Length(255).Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "crm_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.String("nome").Length(120)
		table.String("prefixo").Length(24).Index()
		table.String("hash").Length(64).Unique()
		table.Timestamp("ultimo_uso").Nullable()
		table.Timestamp("revogado_em").Nullable()
		table.Timestamps()
	})
}
