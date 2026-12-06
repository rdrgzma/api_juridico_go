package commands

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

type LimparRegistros struct{}

func (*LimparRegistros) Name() string { return "juridico:limpar-registros" }
func (*LimparRegistros) Description() string {
	return "Remove registros de usos e eventos com mais de 180 dias para manter o SQLite compacto"
}

func (*LimparRegistros) Run(ctx context.Context, c *console.Console) error {
	corte := date.Now(ctx).UTC().AddDate(0, 0, -180)
	resUsos, err := db.Exec(ctx, "DELETE FROM usos WHERE momento < ?", corte)
	if err != nil {
		return err
	}
	resEvts, err := db.Exec(ctx, "DELETE FROM eventos WHERE created_at < ?", corte)
	if err != nil {
		return err
	}
	uDel, _ := resUsos.RowsAffected()
	eDel, _ := resEvts.RowsAffected()

	c.Line(fmt.Sprintf("Retenção aplicada (%s): %d uso(s) e %d evento(s) removidos.",
		corte.Format(time.DateOnly), uDel, eDel))
	return nil
}
