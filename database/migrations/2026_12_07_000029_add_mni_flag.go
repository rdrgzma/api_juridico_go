package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addMNIFlag(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_mni").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("mni_habilitado").Default(false)
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, "UPDATE planos SET inclui_mni = 1 WHERE slug IN ('pro', 'enterprise')")
	_, _ = db.Exec(ctx, `UPDATE clientes SET mni_habilitado = 1
		WHERE plano IN ('pro', 'enterprise')
		   OR id IN (SELECT cliente_id FROM credenciais_tribunais)`)
	return nil
}
