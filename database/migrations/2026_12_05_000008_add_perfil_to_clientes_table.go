package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPerfilToClientesTable(ctx context.Context) error {
	return schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.String("perfil").Length(20).Default("api").Index()
	})
}
