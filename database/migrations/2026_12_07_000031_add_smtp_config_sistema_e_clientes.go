package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSmtpConfigSistemaEClientes(ctx context.Context) error {
	if err := schema.Alter(ctx, "configuracoes_sistema", func(table *schema.Blueprint) {
		table.Boolean("smtp_ativo").Default(false)
		table.String("smtp_host").Default("")
		table.Integer("smtp_port").Default(587)
		table.String("smtp_usuario").Default("")
		table.Text("smtp_senha_cifrada").Default("")
		table.String("smtp_criptografia").Default("starttls")
		table.String("smtp_remetente_email").Default("")
		table.String("smtp_remetente_nome").Default("Robô Jurídico")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("alerta_smtp_proprio").Default(false)
		table.String("alerta_smtp_host").Default("")
		table.Integer("alerta_smtp_port").Default(587)
		table.String("alerta_smtp_usuario").Default("")
		table.Text("alerta_smtp_senha_cifrada").Default("")
		table.String("alerta_smtp_criptografia").Default("starttls")
		table.String("alerta_smtp_remetente_email").Default("")
		table.String("alerta_smtp_remetente_nome").Default("")
	}); err != nil {
		return err
	}

	return nil
}
