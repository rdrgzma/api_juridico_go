package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

func addAcompanhamentoFlag(ctx context.Context) error {
	stmts := []string{
		`ALTER TABLE planos ADD COLUMN inclui_acompanhamento BOOLEAN NOT NULL DEFAULT 0`,
		`ALTER TABLE clientes ADD COLUMN acompanhamento_habilitado BOOLEAN NOT NULL DEFAULT 0`,
		`UPDATE planos SET inclui_acompanhamento = 1 WHERE slug IN ('pro', 'enterprise')`,
		`UPDATE clientes SET acompanhamento_habilitado = 1 WHERE plano IN ('pro', 'enterprise') OR alertas_habilitados = 1`,
	}
	for _, sql := range stmts {
		if _, err := db.Exec(ctx, sql); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
				continue
			}
			return err
		}
	}
	return nil
}
