package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func enhanceClientesPFPJAndProcessoPolos(ctx context.Context) error {
	if err := schema.Alter(ctx, "clientes_advogado", func(table *schema.Blueprint) {
		table.String("cpf").Length(20).Default("").Index()
		table.String("cpf_limpo").Length(14).Default("").Index()
		table.String("cnpj").Length(24).Default("").Index()
		table.String("cnpj_limpo").Length(18).Default("").Index()
		table.String("razao_social").Length(180).Default("")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "processos_juridicos", func(table *schema.Blueprint) {
		table.String("vinculo_tipo").Length(10).Default("PF")
		table.String("polo_cliente").Length(20).Default("")
		table.Text("partes_json").Default("[]")
	})
}
