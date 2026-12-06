package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addPerformanceIndexes(ctx context.Context) error {
	stmts := []string{
		`CREATE INDEX IF NOT EXISTS idx_processos_juridicos_cliente_cnj ON processos_juridicos (cliente_id, numero_cnj)`,
		`CREATE INDEX IF NOT EXISTS idx_proc_mov_proc_id_ext ON processo_movimentacoes (processo_juridico_id, id_externo)`,
		`CREATE INDEX IF NOT EXISTS idx_proc_mov_cliente_proc ON processo_movimentacoes (cliente_id, processo_juridico_id)`,
		`CREATE INDEX IF NOT EXISTS idx_calculos_salvos_cliente_proc ON calculos_salvos (cliente_id, processo_juridico_id)`,
		`CREATE INDEX IF NOT EXISTS idx_calculos_salvos_cliente_num ON calculos_salvos (cliente_id, numero_processo)`,
		`CREATE INDEX IF NOT EXISTS idx_clientes_adv_cliente_ativo ON clientes_advogado (cliente_id, ativo)`,
		`CREATE INDEX IF NOT EXISTS idx_ged_docs_cliente_proc ON ged_documentos (cliente_id, processo_juridico_id)`,
	}
	for _, sql := range stmts {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
