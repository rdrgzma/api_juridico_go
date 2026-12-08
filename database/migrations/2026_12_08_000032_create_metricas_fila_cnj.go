package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createMetricasFilaCNJ(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS execucoes_fila_cnj (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			origem TEXT NOT NULL DEFAULT 'scheduler',
			iniciada_em DATETIME NOT NULL,
			finalizada_em DATETIME NOT NULL,
			duracao_ms INTEGER NOT NULL DEFAULT 0,
			itens_processados INTEGER NOT NULL DEFAULT 0,
			itens_concluidos INTEGER NOT NULL DEFAULT 0,
			itens_reagendados INTEGER NOT NULL DEFAULT 0,
			itens_com_erro INTEGER NOT NULL DEFAULT 0,
			pendentes_restantes INTEGER NOT NULL DEFAULT 0,
			idade_mais_antigo_seg INTEGER NOT NULL DEFAULT 0,
			ultimo_erro TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_execucoes_fila_cnj_fin ON execucoes_fila_cnj (finalizada_em DESC)`,
	}
	for _, sql := range stmts {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
