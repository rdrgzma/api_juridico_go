package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/juridico/apikey"
	"app/models"
	"app/services"
)

type diaConsumo struct {
	Dia      string `json:"dia"`
	Label    string `json:"label"`
	Cobradas int64  `json:"cobradas"`
	Total    int64  `json:"total"`
}

func Show(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return fail
	}

	usadoMes, err := services.From(r).APIKeys.ObterConsumoMes(r, cliente.ID)
	if err != nil {
		return web.Fail(err)
	}

	chavesAtivas, err := model.Query[models.Chave]().
		WhereEq("cliente_id", cliente.ID).
		WhereNull("revogada_em").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalCalculos, err := model.Query[models.CalculoSalvo]().
		WhereEq("cliente_id", cliente.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	webhooksAtivos, err := model.Query[models.Webhook]().
		WhereEq("cliente_id", cliente.ID).
		WhereEq("ativo", true).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r).UTC()
	inicio14 := now.AddDate(0, 0, -13)
	inicioDia := time.Date(inicio14.Year(), inicio14.Month(), inicio14.Day(), 0, 0, 0, 0, time.UTC)

	type rawDiaRow struct {
		Dia      string `db:"dia"`
		Total    int64  `db:"total"`
		Cobradas int64  `db:"cobradas"`
	}
	rows, err := db.Select[rawDiaRow](r, `
		SELECT substr(momento, 1, 10) AS dia,
		       COUNT(*) AS total,
		       SUM(CASE WHEN cobrado = 1 THEN 1 ELSE 0 END) AS cobradas
		FROM usos
		WHERE cliente_id = ? AND momento >= ?
		GROUP BY substr(momento, 1, 10)
		ORDER BY dia ASC
	`, cliente.ID, inicioDia)
	if err != nil {
		return web.Fail(err)
	}

	porDia := make(map[string]rawDiaRow, len(rows))
	for _, row := range rows {
		porDia[row.Dia] = row
	}

	serie14Dias := make([]diaConsumo, 0, 14)
	for i := 0; i < 14; i++ {
		d := inicioDia.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		item := diaConsumo{
			Dia:   key,
			Label: d.Format("02/01"),
		}
		if row, ok := porDia[key]; ok {
			item.Total = row.Total
			item.Cobradas = row.Cobradas
		}
		serie14Dias = append(serie14Dias, item)
	}

	restante := max(int64(0), cliente.LimiteMensal-usadoMes)
	reiniciaEm := apikey.InicioDoProximoMesBrasil(now).Format("02/01/2006")

	return inertia.Render("Portal/Dashboard", inertia.Props{
		"cliente": cliente,
		"stats": map[string]any{
			"usado_mes":       usadoMes,
			"limite_mensal":   cliente.LimiteMensal,
			"restante":        restante,
			"chaves_ativas":   chavesAtivas,
			"total_calculos":  totalCalculos,
			"webhooks_ativos": webhooksAtivos,
			"reinicia_em":     reiniciaEm,
		},
		"consumo14Dias": serie14Dias,
	})
}
