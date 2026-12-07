package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/api/calculos"
	"app/handlers/api/billing"
	"app/handlers/api/cnj"
	"app/handlers/api/conta"
	"app/handlers/api/crm"
	"app/handlers/api/oab"
	"app/handlers/api/prazos"
	"app/handlers/api/processos"
	"app/handlers/api/relatorios"
	"app/handlers/api/webhooks"
	appmw "app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	semCusto := route.Middleware(appmw.APIKey{Cobravel: false})

	semCusto.Get("/cnj/{numero}", cnj.Show).Name("api.cnj.show")
	semCusto.Get("/processos/{numero}/existe", processos.Exists).Name("api.processos.exists")
	semCusto.Get("/conta", conta.Show).Name("api.conta.show")

	// Motor de Cálculos Judiciais, Financiamento, Planilhas e Coletores
	semCusto.Get("/calculos/indices", calculos.Indices).Name("api.calculos.indices")
	semCusto.Get("/calculos/indices/{codigo}/serie", calculos.SerieIndice).Name("api.calculos.serie")
	semCusto.Post("/calculos/judicial", calculos.Judicial).Name("api.calculos.judicial")
	semCusto.Post("/calculos/financiamento", calculos.Financiamento).Name("api.calculos.financiamento")
	semCusto.Post("/calculos/importar-planilha", calculos.ImportarPlanilha).
		Limits(web.Limits{Uploads: 16 << 20}).
		Name("api.calculos.importar")
	semCusto.Post("/calculos/exportar-planilha", calculos.ExportarPlanilha).Name("api.calculos.exportar")
	semCusto.Post("/calculos/coletar", calculos.Coletar).Timeout(2 * time.Minute).Name("api.calculos.coletar")
	semCusto.Get("/calculos/coletar/status", calculos.StatusColeta).Name("api.calculos.coletar.status")

	// Prazos Processuais Fatais (CPC/2015 e CLT)
	semCusto.Post("/prazos/calcular", prazos.Store).Name("api.prazos.calcular")
	semCusto.Get("/prazos/feriados", prazos.Feriados).Name("api.prazos.feriados")

	// Webhooks Push (OAB / Processos)
	semCusto.Get("/webhooks", webhooks.Index).Name("api.webhooks.index")
	semCusto.Post("/webhooks", webhooks.Store).Name("api.webhooks.store")
	semCusto.Delete("/webhooks/{id}", webhooks.Destroy).Name("api.webhooks.destroy")
	semCusto.Post("/webhooks/testar", webhooks.Testar).Name("api.webhooks.testar")

	// Relatórios de Processos (JSON + PDF + Periodicidade por plano/cliente)
	semCusto.Get("/relatorios", relatorios.Index).Name("api.relatorios.index")
	semCusto.Get("/relatorios/configuracao", relatorios.GetConfig).Name("api.relatorios.config.show")
	semCusto.Put("/relatorios/configuracao", relatorios.UpdateConfig).Name("api.relatorios.config.update")
	semCusto.Post("/relatorios/processos", relatorios.Store).Name("api.relatorios.store")
	semCusto.Get("/relatorios/{uuid}", relatorios.Show).Name("api.relatorios.show")
	semCusto.Get("/relatorios/{uuid}/pdf", relatorios.PDF).Name("api.relatorios.pdf")

	// Rotas com dedução atômica de cota mensal
	cobravel := route.Middleware(appmw.APIKey{Cobravel: true})
	cobravel.Get("/processos/{numero}", processos.Show).Timeout(30 * time.Second).Name("api.processos.show")
	cobravel.Post("/processos/consultar", processos.Store).Timeout(30 * time.Second).Name("api.processos.store")
	cobravel.Get("/oab/{uf}/{numero}/processos", oab.Processos).Name("api.oab.processos")
	cobravel.Get("/oab/{uf}/{numero}/publicacoes", oab.Publicacoes).Name("api.oab.publicacoes")

	// API de Automações do CRM (autenticada via X-CRM-Token rj_crm_* ou chave interna)
	crmGroup := route.Prefix("/crm").Middleware(appmw.CRMToken{})
	crmGroup.Get("/leads", crm.Index).Name("api.crm.leads.index")
	crmGroup.Post("/leads", crm.Store).Name("api.crm.leads.store")
	crmGroup.Get("/leads/{id}", crm.Show).Name("api.crm.leads.show")
	crmGroup.Patch("/leads/{id}", crm.Update).Name("api.crm.leads.update")
	crmGroup.Post("/leads/{id}/converter", crm.Convert).Name("api.crm.leads.convert")
	crmGroup.Delete("/leads/{id}", crm.Destroy).Name("api.crm.leads.destroy")
	crmGroup.Get("/planos", crm.Planos).Name("api.crm.planos.index")
	crmGroup.Get("/etapas", crm.Etapas).Name("api.crm.etapas.index")

	// Webhooks de Gateways de Pagamento (Asaas & Stripe)
	route.Post("/webhooks/asaas", billing.AsaasWebhook).Name("api.billing.asaas")
	route.Post("/webhooks/stripe", billing.StripeWebhook).Name("api.billing.stripe")
}
