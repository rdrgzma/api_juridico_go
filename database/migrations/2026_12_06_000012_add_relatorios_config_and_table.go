package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRelatoriosConfigAndTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_relatorios").Default(false)
		table.Integer("limite_relatorios_mes").Default(0)
		table.String("periodicidade_relatorio_padrao").Length(20).Default("diario")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("relatorios_habilitados").Default(false)
		table.Integer("limite_relatorios_mes").Default(0)
		table.String("relatorio_periodicidade").Length(20).Default("diario")
		table.String("relatorio_horario").Length(10).Default("08:00")
		table.Text("relatorio_processos_monitorados").Default("[]")
		table.Timestamp("relatorio_ultimo_gerado_em").Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "relatorios_processos", func(table *schema.Blueprint) {
		table.ID()
		table.String("uuid").Length(36).Unique()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.String("titulo").Length(180)
		table.String("origem").Length(30).Default("web")
		table.String("periodicidade").Length(20).Default("sob_demanda")
		table.Integer("total_processos").Default(0)
		table.Integer("total_movimentacoes").Default(0)
		table.Integer("total_publicacoes").Default(0)
		table.Text("processos_json")
		table.Timestamp("gerado_em").Index()
		table.Timestamps()

		table.Index("cliente_id", "gerado_em")
	})
}
