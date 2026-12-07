package migrations

import (
	"context"

	"go.laravel.com/db"
)

func createCredenciaisTribunais(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS credenciais_tribunais (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cliente_id INTEGER NOT NULL,
			tribunal TEXT NOT NULL,
			sistema TEXT NOT NULL DEFAULT 'eproc',
			endpoint_wsdl TEXT NOT NULL DEFAULT '',
			modo_autenticacao TEXT NOT NULL DEFAULT 'senha',
			id_consultante TEXT NOT NULL DEFAULT '',
			senha_cifrada TEXT NOT NULL DEFAULT '',
			pfx_cifrado TEXT NOT NULL DEFAULT '',
			pfx_senha_cifrada TEXT NOT NULL DEFAULT '',
			cert_titular TEXT NOT NULL DEFAULT '',
			cert_emissor TEXT NOT NULL DEFAULT '',
			cert_valido_ate DATETIME,
			ativo INTEGER NOT NULL DEFAULT 1,
			ultimo_teste_em DATETIME,
			ultimo_teste_ok INTEGER NOT NULL DEFAULT 0,
			ultimo_teste_msg TEXT NOT NULL DEFAULT '',
			created_at DATETIME,
			updated_at DATETIME
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_cred_trib_cliente_tribunal ON credenciais_tribunais (cliente_id, tribunal)`,
		`CREATE INDEX IF NOT EXISTS idx_cred_trib_cliente_ativo ON credenciais_tribunais (cliente_id, ativo)`,
	}
	for _, sql := range stmts {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
