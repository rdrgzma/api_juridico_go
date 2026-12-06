package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEquipeWhitelabelFlags(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_equipe_whitelabel").Default(false)
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("equipe_whitelabel_habilitado").Default(false)
	})
}
