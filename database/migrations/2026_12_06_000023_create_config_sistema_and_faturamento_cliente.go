package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConfigSistemaAndFaturamentoCliente(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_faturamento_cliente").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("faturamento_cliente_habilitado").Default(false)
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "configuracoes_sistema", func(table *schema.Blueprint) {
		table.ID()
		table.String("timezone").Length(80).Default("America/Sao_Paulo")
		table.String("formato_data").Length(32).Default("02/01/2006")
		table.String("formato_hora").Length(32).Default("15:04")
		table.Boolean("exibir_sigla_fuso").Default(true)
		table.Integer("offset_minutos_ajuste").Default(0)
		table.Timestamps()
	})
}
