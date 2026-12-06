package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEventosTable(ctx context.Context) error {
	return schema.Create(ctx, "eventos", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("momento").Index()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("user_email").Default("")
		table.String("acao").Length(100)
		table.String("alvo").Default("")
		table.Text("detalhe").Default("")
		table.String("ip").Length(64).Default("")
	})
}
