package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCadastrosJuridicos(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_cadastros_juridicos").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("cadastros_juridicos_habilitado").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "clientes_advogado", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.String("nome").Length(180)
		table.String("cpf_cnpj").Length(24).Default("").Index()
		table.String("cpf_cnpj_limpo").Length(20).Default("").Index()
		table.String("tipo_pessoa").Length(10).Default("PF")
		table.String("email").Length(180).Default("")
		table.String("telefone").Length(40).Default("")
		table.Text("observacoes").Default("")
		table.Boolean("ativo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "processos_juridicos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.ForeignID("cliente_advogado_id").Nullable().References("clientes_advogado").NullOnDelete()
		table.String("cpf_cnpj_vinculado").Length(24).Default("").Index()
		table.String("numero_cnj").Length(40).Index()
		table.String("tribunal").Length(30).Default("")
		table.String("titulo").Length(200).Default("")
		table.String("fase").Length(40).Default("conhecimento")
		table.Integer("valor_causa_centavos").Default(0)
		table.Text("observacoes").Default("")
		table.Timestamp("ultimo_sincronizado_em").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "processo_movimentacoes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("processo_juridico_id").References("processos_juridicos").CascadeOnDelete()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.Timestamp("data_movimento").Nullable()
		table.String("data_formatada").Length(30).Default("")
		table.String("tipo").Length(40).Default("andamento")
		table.String("descricao").Length(255)
		table.Text("complemento").Default("")
		table.String("orgao").Length(180).Default("")
		table.String("fonte").Length(30).Default("manual")
		table.String("id_externo").Length(120).Default("").Index()
		table.ForeignID("agendado_evento_id").Nullable().References("agenda_eventos").NullOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "processo_comentarios", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("processo_juridico_id").References("processos_juridicos").CascadeOnDelete()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.ForeignID("movimentacao_id").Nullable().References("processo_movimentacoes").NullOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("autor_nome").Length(150)
		table.String("autor_email").Length(180).Default("")
		table.Text("comentario")
		table.Timestamps()
	})
}
