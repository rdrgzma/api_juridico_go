package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCalculosSalvosTable(ctx context.Context) error {
	return schema.Create(ctx, "calculos_salvos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").Nullable().References("clientes").NullOnDelete()
		table.String("uuid").Length(36).Unique()
		table.String("hash_validacao").Length(64).Index()
		table.String("numero_processo").Length(40).Nullable().Index()
		table.String("data_atualizacao").Length(20)
		table.String("indexador_codigo").Length(50)
		table.Decimal("total_geral", 14, 2)
		table.Text("payload_requisicao")
		table.Text("resultado_json")
		table.String("lead_nome").Nullable()
		table.String("lead_email").Nullable().Index()
		table.String("lead_whatsapp").Length(40).Nullable()
		table.String("lead_oab").Length(40).Nullable()
		table.String("status_lead").Length(30).Default("novo").Index()
		table.Text("observacoes_crm").Nullable()
		table.String("ip_origem").Length(64).Nullable()
		table.Timestamps()

		table.Index("cliente_id", "created_at")
	})
}
