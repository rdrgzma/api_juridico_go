package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFase2Tables(ctx context.Context) error {
	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.String("whitelabel_nome").Length(150).Default("")
		table.String("whitelabel_cabecalho").Length(255).Default("")
		table.Text("whitelabel_logo_url").Default("")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "processos_favoritos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.String("numero_processo").Length(40).Index()
		table.String("apelido").Length(120).Default("")
		table.String("tribunal").Length(30).Default("")
		table.String("ultima_movimentacao").Length(120).Default("")
		table.Timestamps()

		table.Unique("cliente_id", "numero_processo")
	})
}
