package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

func addAcompanhadoDesdeEmProcessos(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE processos_juridicos ADD COLUMN acompanhado_desde_em DATETIME NULL`)
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column") {
		return err
	}
	return nil
}
