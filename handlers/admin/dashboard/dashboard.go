package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/juridico/apikey"
	"app/juridico/orquestrador"
	"app/models"
)

type diaConsumo struct {
	Dia      string `json:"dia"`
	Label    string `json:"label"`
	Cobradas int64  `json:"cobradas"`
	Total    int64  `json:"total"`
}

type topCliente struct {
	ID           int64  `json:"id" db:"id"`
	Nome         string `json:"nome" db:"nome"`
	Empresa      string `json:"empresa" db:"empresa"`
	Plano        string `json:"plano" db:"plano"`
	LimiteMensal int64  `json:"limite_mensal" db:"limite_mensal"`
	UsadoMes     int64  `json:"usado_mes" db:"usado_mes"`
}

func Show(r *web.Request) *web.Response {
	now := date.Now(r).UTC()
	inicioMes := apikey.InicioDoMesBrasil(now)

	clientesAtivos, err := model.Query[models.Cliente]().WhereEq("ativo", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalClientes, err := model.Query[models.Cliente]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	mrrCentavos, err := db.SelectOne[int64](r, `
		SELECT COALESCE(SUM(valor_mensal_centavos), 0) FROM clientes WHERE ativo = 1
	`)
	if err != nil {
		return web.Fail(err)
	}

	consultasMes, err := db.SelectOne[int64](r, `
		SELECT COUNT(*) FROM usos WHERE cobrado = 1 AND momento >= ?
	`, inicioMes)
	if err != nil {
		return web.Fail(err)
	}

	chavesAtivas, err := model.Query[models.Chave]().WhereNull("revogada_em").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	leadsNovos, err := model.Query[models.CalculoSalvo]().WhereEq("status_lead", models.StatusLeadNovo).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalLeads, err := model.Query[models.CalculoSalvo]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	topClientes, err := db.Select[topCliente](r, `
		SELECT c.id, c.nome, c.empresa, c.plano, c.limite_mensal,
		       COUNT(u.id) AS usado_mes
		FROM clientes c
		LEFT JOIN usos u ON u.cliente_id = c.id AND u.cobrado = 1 AND u.momento >= ?
		GROUP BY c.id, c.nome, c.empresa, c.plano, c.limite_mensal
		ORDER BY usado_mes DESC, c.id ASC
		LIMIT 5
	`, inicioMes)
	if err != nil {
		return web.Fail(err)
	}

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
		WHERE momento >= ?
		GROUP BY substr(momento, 1, 10)
		ORDER BY dia ASC
	`, inicioDia)
	if err != nil {
		return web.Fail(err)
	}

	porDia := make(map[string]rawDiaRow, len(rows))
	for _, row := range rows {
		porDia[row.Dia] = row
	}

	consumo14Dias := make([]diaConsumo, 0, 14)
	for i := 0; i < 14; i++ {
		d := inicioDia.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		item := diaConsumo{Dia: key, Label: d.Format("02/01")}
		if row, ok := porDia[key]; ok {
			item.Total = row.Total
			item.Cobradas = row.Cobradas
		}
		consumo14Dias = append(consumo14Dias, item)
	}

	eventosRecentes, err := model.Query[models.Evento]().OrderByDesc("id").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats": map[string]any{
			"clientes_ativos": clientesAtivos,
			"total_clientes":  totalClientes,
			"mrr_centavos":    mrrCentavos,
			"consultas_mes":   consultasMes,
			"chaves_ativas":   chavesAtivas,
			"leads_novos":     leadsNovos,
			"total_leads":     totalLeads,
		},
		"topClientes":     topClientes,
		"consumo14Dias":   consumo14Dias,
		"eventosRecentes": eventosRecentes,
		"filaCNJMetricas": orquestrador.ObterResumoFilaCNJAdmin(r),
	})
}
