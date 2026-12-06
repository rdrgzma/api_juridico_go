package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addProcessoToCalculosSalvos(ctx context.Context) error {
	if err := schema.Alter(ctx, "calculos_salvos", func(table *schema.Blueprint) {
		table.ForeignID("processo_juridico_id").Nullable().References("processos_juridicos").NullOnDelete()
	}); err != nil {
		return err
	}

	// Vincula automaticamente cálculos salvos existentes cujo cliente e CNJ correspondam a um processo cadastrado
	_, _ = db.Exec(ctx, `
		UPDATE calculos_salvos
		SET processo_juridico_id = (
			SELECT pj.id
			FROM processos_juridicos pj
			WHERE pj.cliente_id = calculos_salvos.cliente_id
			  AND pj.numero_cnj = calculos_salvos.numero_processo
			LIMIT 1
		)
		WHERE processo_juridico_id IS NULL
		  AND cliente_id IS NOT NULL
		  AND numero_processo IS NOT NULL
		  AND TRIM(numero_processo) != ''
	`)

	return nil
}
