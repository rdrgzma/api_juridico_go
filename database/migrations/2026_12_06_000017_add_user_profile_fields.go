package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserProfileFields(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("avatar_url").Length(500).Default("")
		table.String("whatsapp").Length(40).Default("")
		table.String("endereco_escritorio").Length(255).Default("")
	})
}
