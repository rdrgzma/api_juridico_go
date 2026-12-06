package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleAndClienteToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Length(30).Default("cliente").Index()
		table.Boolean("ativo").Default(true)
		table.ForeignID("cliente_id").Nullable().References("clientes").NullOnDelete()
		table.Timestamp("ultimo_login").Nullable()
	})
}
