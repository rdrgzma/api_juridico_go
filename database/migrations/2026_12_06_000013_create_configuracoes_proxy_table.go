package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConfiguracoesProxyTable(ctx context.Context) error {
	return schema.Create(ctx, "configuracoes_proxy", func(table *schema.Blueprint) {
		table.ID()
		table.String("provedor").Length(40).Default("dataimpulse")
		table.Boolean("ativo").Default(false)
		table.String("modo").Length(20).Default("rotativo") // "rotativo" (porta 823) ou "sticky" (faixa 10000+)
		table.String("host").Length(150).Default("gw.dataimpulse.com")
		table.Integer("porta_rotativa").Default(823)
		table.Integer("porta_inicial").Default(10000)
		table.Integer("quantidade_portas").Default(8)
		table.String("login").Length(180).Default("")
		table.String("senha").Length(180).Default("")
		table.String("pais").Length(10).Default("br")
		table.String("parametros_extra").Length(180).Default("")
		table.Integer("paralelo").Default(2)
		table.Text("proxies_extras").Default("")
		table.Timestamps()
	})
}
