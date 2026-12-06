package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGedDocumentos(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_ged").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("ged_habilitado").Default(false)
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "ged_documentos", func(table *schema.Blueprint) {
		table.ID()
		table.String("uuid").Length(64).Unique()
		table.String("escopo_tenant").Length(20).Default("portal").Index() // portal | admin_saas
		table.ForeignID("cliente_id").Nullable().References("clientes").CascadeOnDelete()
		table.ForeignID("owner_user_id").References("users").CascadeOnDelete()
		table.ForeignID("cliente_advogado_id").Nullable().References("clientes_advogado").NullOnDelete()
		table.ForeignID("processo_juridico_id").Nullable().References("processos_juridicos").NullOnDelete()
		table.String("visibilidade").Length(20).Default("escritorio").Index() // privado | escritorio
		table.String("titulo").Length(200)
		table.String("categoria").Length(60).Default("outros")
		table.String("tags").Length(255).Default("")
		table.String("descricao").Length(500).Default("")
		table.String("nome_original").Length(255)
		table.String("caminho_storage").Length(500)
		table.String("mime_type").Length(120).Default("application/octet-stream")
		table.String("extensao").Length(20).Default("")
		table.Integer("tamanho_bytes").Default(0)
		table.String("sha256").Length(64).Default("")
		table.Timestamps()
	})
}
