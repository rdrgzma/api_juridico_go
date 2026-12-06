package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addCalculadoraFlag(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_calculadora").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("calculadora_habilitada").Default(false)
	}); err != nil {
		return err
	}

	_, _ = db.Exec(ctx, "UPDATE planos SET inclui_calculadora = 1 WHERE slug IN ('pro', 'enterprise')")
	_, _ = db.Exec(ctx, "UPDATE clientes SET calculadora_habilitada = 1 WHERE perfil IN ('web', 'ambos')")
	return nil
}
