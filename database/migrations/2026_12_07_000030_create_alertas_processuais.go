package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAlertasProcessuais(ctx context.Context) error {
	if err := schema.Alter(ctx, "planos", func(table *schema.Blueprint) {
		table.Boolean("inclui_alertas").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Boolean("alertas_habilitados").Default(false)
		table.Boolean("alerta_email_ativo").Default(true)
		table.String("alerta_email_destino").Default("")
		table.String("alerta_janela_inicio").Default("08:00")
		table.String("alerta_janela_fim").Default("20:00")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "processos_juridicos", func(table *schema.Blueprint) {
		table.Boolean("notificar_advogado").Default(true)
		table.Boolean("notificar_cliente").Default(false)
	}); err != nil {
		return err
	}

	stmts := []string{
		`CREATE TABLE IF NOT EXISTS fila_alertas_processos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cliente_id INTEGER NOT NULL,
			processo_juridico_id INTEGER NOT NULL,
			canal TEXT NOT NULL DEFAULT 'email',
			destinatario_tipo TEXT NOT NULL DEFAULT 'advogado',
			destinatario_nome TEXT NOT NULL DEFAULT '',
			destinatario_contato TEXT NOT NULL DEFAULT '',
			movimentacao_id INTEGER NOT NULL,
			resumo TEXT NOT NULL DEFAULT '',
			data_movimentacao TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pendente',
			tentativas INTEGER NOT NULL DEFAULT 0,
			agendado_para DATETIME NOT NULL,
			enviado_em DATETIME,
			erro_msg TEXT NOT NULL DEFAULT '',
			created_at DATETIME,
			updated_at DATETIME
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_alerta_dedup ON fila_alertas_processos (processo_juridico_id, canal, destinatario_tipo, destinatario_contato, movimentacao_id)`,
		`CREATE INDEX IF NOT EXISTS idx_alerta_status_agendado ON fila_alertas_processos (status, agendado_para)`,
		`CREATE INDEX IF NOT EXISTS idx_alerta_cliente_created ON fila_alertas_processos (cliente_id, created_at)`,
		`UPDATE planos SET inclui_alertas = 1 WHERE slug IN ('pro', 'enterprise')`,
		`UPDATE clientes SET alertas_habilitados = 1 WHERE plano IN ('pro', 'enterprise')`,
	}
	for _, sql := range stmts {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
