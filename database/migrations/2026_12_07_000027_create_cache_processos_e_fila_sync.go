package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCacheProcessosEFilaSync(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS cache_processos_cnj (
			numero_digitos TEXT PRIMARY KEY,
			numero_formatado TEXT NOT NULL,
			tribunal TEXT NOT NULL DEFAULT '',
			payload_json TEXT NOT NULL,
			tem_datajud INTEGER NOT NULL DEFAULT 0,
			atualizado_em DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_cache_processos_cnj_trib_atual ON cache_processos_cnj (tribunal, atualizado_em)`,
		`CREATE TABLE IF NOT EXISTS fila_sincronizacao_cnj (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			numero_digitos TEXT NOT NULL UNIQUE,
			numero_formatado TEXT NOT NULL,
			tribunal TEXT NOT NULL DEFAULT '',
			tentativas INTEGER NOT NULL DEFAULT 0,
			proxima_tentativa_em DATETIME NOT NULL,
			ultimo_erro TEXT NOT NULL DEFAULT '',
			criado_em DATETIME NOT NULL,
			atualizado_em DATETIME NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_fila_sync_cnj_proxima ON fila_sincronizacao_cnj (proxima_tentativa_em)`,
	}
	for _, sql := range stmts {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
