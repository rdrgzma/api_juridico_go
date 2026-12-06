package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAgendaTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_agenda").Default(false)
		table.Boolean("agenda_multiplos_colaboradores").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("agenda_habilitada").Default(false)
		table.Boolean("agenda_multiplos_colaboradores").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "agenda_eventos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").Nullable().References("clientes").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("responsavel_user_id").Nullable().References("users").NullOnDelete()
		table.String("titulo").Length(200)
		table.String("tipo").Length(30).Default("audiencia")
		table.String("numero_processo").Length(40).Default("")
		table.String("tribunal").Length(30).Default("")
		table.String("local_ou_link").Length(255).Default("")
		table.Text("descricao").Default("")
		table.Timestamp("inicio_em").Index()
		table.Timestamp("fim_em")
		table.String("status").Length(30).Default("agendado")
		table.String("origem").Length(30).Default("manual")
		table.String("google_event_id").Length(200).Default("")
		table.String("outlook_event_id").Length(200).Default("")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "agenda_conexoes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("provedor").Length(30)
		table.String("email_conectado").Length(180).Default("")
		table.Text("access_token").Default("")
		table.Text("refresh_token").Default("")
		table.Timestamp("expira_em").Nullable()
		table.String("calendario_id").Length(200).Default("primary")
		table.Boolean("ativo").Default(true)
		table.Timestamps()
	})
}
