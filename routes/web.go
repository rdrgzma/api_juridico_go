package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	adminadmins "app/handlers/admin/admins"
	adminchaves "app/handlers/admin/chaves"
	adminclientes "app/handlers/admin/clientes"
	adminconfig "app/handlers/admin/configuracoes"
	admindashboard "app/handlers/admin/dashboard"
	admineventos "app/handlers/admin/eventos"
	adminfinanceiro "app/handlers/admin/financeiro"
	adminged "app/handlers/admin/ged"
	adminintegracoes "app/handlers/admin/integracoes"
	adminleads "app/handlers/admin/leads"
	adminplanos "app/handlers/admin/planos"
	adminproxy "app/handlers/admin/proxy"
	adminusos "app/handlers/admin/usos"
	"app/handlers/api/saude"
	"app/handlers/calculadora"
	"app/handlers/laudos"
	portalcalculos "app/handlers/portal/calculos"
	portalcadastros "app/handlers/portal/cadastros"
	portalagenda "app/handlers/portal/agenda"
	portalalertas "app/handlers/portal/alertas"
	portalchaves "app/handlers/portal/chaves"
	portaldashboard "app/handlers/portal/dashboard"
	portaldocs "app/handlers/portal/docs"
	portalequipe "app/handlers/portal/equipe"
	portalfaturas "app/handlers/portal/faturas"
	portalged "app/handlers/portal/ged"
	portalmni "app/handlers/portal/mni"
	portalperfil "app/handlers/portal/perfil"
	portalrelatorios "app/handlers/portal/relatorios"
	portalusos "app/handlers/portal/usos"
	portalweb "app/handlers/portal/webarea"
	"app/handlers/sessions"
	appmw "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Calculadora Judicial Pública (Lead Magnet)
	route.Get("/", calculadora.Index).Name("home")
	route.Get("/calculadora", calculadora.Index).Name("calculadora.index")
	route.Post("/calculadora/calcular", calculadora.Calculate).Name("calculadora.calcular")
	route.Post("/calculadora/identificar-processo", calculadora.IdentifyProcess).Name("calculadora.identificar")
	route.Post("/calculadora/importar-planilha", calculadora.ImportSpreadsheet).
		Limits(web.Limits{Uploads: 16 << 20}).
		Name("calculadora.importar")
	route.Post("/calculadora/exportar-planilha", calculadora.ExportSpreadsheet).Name("calculadora.exportar")

	// Emissão, Impressão A4, Exportação e Validação Pública de Laudos Certificados
	route.Post("/calculadora/emitir-laudo", laudos.Store).Name("laudos.store")
	route.Get("/laudo/{uuid}/imprimir", laudos.Show).Name("laudos.show")
	route.Get("/laudo/{uuid}/exportar", laudos.Export).Name("laudos.export")
	route.Get("/validar/{uuid}", laudos.Verify).Name("laudos.verify")

	// Autenticação Web
	guest := route.Middleware(auth.RedirectIfAuthenticated{})
	guest.Get("/login", sessions.Create).Name("login")
	guest.Post("/login", sessions.Store).Name("login.store")
	guest.Get("/forgot-password", sessions.ForgotForm).Name("password.forgot")
	guest.Post("/forgot-password", sessions.SendResetLink).Name("password.email")
	guest.Get("/reset-password/{token}", sessions.ResetForm).Name("password.reset")
	guest.Post("/reset-password", sessions.ResetPassword).Name("password.update")

	authed := route.Middleware(auth.Authenticate{})
	authed.Post("/logout", sessions.Destroy).Name("logout")

	// Documentação Swagger / OpenAPI (restrita a Admins e clientes com perfil API ou Web+API)
	authed.Get("/openapi.json", saude.OpenAPI).Name("api.openapi")
	authed.Get("/docs", saude.Docs).Name("api.docs")

	// Portal do Cliente (/portal)
	portal := authed.Prefix("/portal")
	portal.Get("", portaldashboard.Show).Name("portal.dashboard")
	portal.Get("/meu-plano", portaldashboard.Show).Name("portal.plano")
	portal.Get("/chaves", portalchaves.Index).Name("portal.chaves.index")
	portal.Post("/chaves", portalchaves.Store).Name("portal.chaves.store")
	portal.Delete("/chaves/{chave}", portalchaves.Destroy).Name("portal.chaves.destroy")
	portal.Get("/usos", portalusos.Index).Name("portal.usos.index")
	portal.Get("/calculadora", portalcalculos.Calculadora).Name("portal.calculadora.index")
	portal.Get("/calculos", portalcalculos.Index).Name("portal.calculos.index")
	portal.Post("/calculos/{calculo}/atualizar", portalcalculos.Refresh).Name("portal.calculos.refresh")
	portal.Post("/calculos/{calculo}/vincular-processo", portalcalculos.VincularProcesso).Name("portal.calculos.vincular")
	portal.Get("/relatorios", portalrelatorios.Index).Name("portal.relatorios.index")
	portal.Post("/relatorios", portalrelatorios.Store).Name("portal.relatorios.store")
	portal.Put("/relatorios/configuracao", portalrelatorios.UpdateConfig).Name("portal.relatorios.config")
	portal.Get("/relatorios/{uuid}/json", portalrelatorios.ShowJSON).Name("portal.relatorios.json")
	portal.Get("/relatorios/{uuid}/pdf", portalrelatorios.ExportPDF).Name("portal.relatorios.pdf")
	portal.Delete("/relatorios/{uuid}", portalrelatorios.Destroy).Name("portal.relatorios.destroy")
	portal.Get("/equipe", portalequipe.Index).Name("portal.equipe.index")
	portal.Post("/equipe", portalequipe.Store).Name("portal.equipe.store")
	portal.Patch("/equipe/{membro}", portalequipe.Toggle).Name("portal.equipe.toggle")
	portal.Put("/equipe/whitelabel", portalequipe.SaveWhiteLabel).Name("portal.equipe.whitelabel")
	portal.Get("/agenda", portalagenda.Index).Name("portal.agenda.index")
	portal.Post("/agenda", portalagenda.Store).Name("portal.agenda.store")
	portal.Put("/agenda/{evento}", portalagenda.Update).Name("portal.agenda.update")
	portal.Delete("/agenda/{evento}", portalagenda.Destroy).Name("portal.agenda.destroy")
	portal.Get("/agenda/{evento}/ics", portalagenda.ExportICS).Name("portal.agenda.ics")
	portal.Get("/agenda/oauth/{provedor}/connect", portalagenda.OAuthConnect).Name("portal.agenda.oauth.connect")
	portal.Get("/agenda/oauth/{provedor}/callback", portalagenda.OAuthCallback).Name("portal.agenda.oauth.callback")
	portal.Delete("/agenda/oauth/{provedor}", portalagenda.OAuthDisconnect).Name("portal.agenda.oauth.disconnect")
	portal.Get("/perfil", portalperfil.Show).Name("portal.perfil.show")
	portal.Put("/perfil", portalperfil.Update).Name("portal.perfil.update")
	portal.Get("/credenciais-tribunais", portalmni.Index).Name("portal.mni.index")
	portal.Post("/credenciais-tribunais", portalmni.Store).Limits(web.Limits{Uploads: 4 << 20}).Timeout(25 * time.Second).Name("portal.mni.store")
	portal.Post("/credenciais-tribunais/{credencial}/testar", portalmni.Test).Timeout(20 * time.Second).Name("portal.mni.test")
	portal.Patch("/credenciais-tribunais/{credencial}/alternar", portalmni.Toggle).Name("portal.mni.toggle")
	portal.Delete("/credenciais-tribunais/{credencial}", portalmni.Destroy).Name("portal.mni.destroy")
	portal.Get("/alertas", portalalertas.Index).Name("portal.alertas.index")
	portal.Put("/alertas/config", portalalertas.UpdateConfig).Name("portal.alertas.config")
	portal.Post("/alertas/processos/{processo}", portalalertas.UpdateProcesso).Name("portal.alertas.processo")
	portal.Post("/alertas/processos/{processo}/disparar", portalalertas.DispararManual).Timeout(25 * time.Second).Name("portal.alertas.disparar")
	portal.Post("/alertas/testar-email", portalalertas.TestarEmail).Name("portal.alertas.testar")
	portal.Post("/alertas/processar-agora", portalalertas.ProcessarAgora).Name("portal.alertas.processar")
	portal.Get("/faturas", portalfaturas.Index).Name("portal.faturas.index")
	portal.Post("/faturas/gerar", portalfaturas.Gerar).Name("portal.faturas.gerar")
	portal.Post("/faturas/{fatura}/pagar", portalfaturas.GerarPagamento).Name("portal.faturas.pagar")
	portal.Get("/clientes-adv", portalcadastros.ClientesIndex).Name("portal.clientes_adv.index")
	portal.Post("/clientes-adv", portalcadastros.ClientesStore).Name("portal.clientes_adv.store")
	portal.Put("/clientes-adv/{clienteAdv}", portalcadastros.ClientesUpdate).Name("portal.clientes_adv.update")
	portal.Delete("/clientes-adv/{clienteAdv}", portalcadastros.ClientesDestroy).Name("portal.clientes_adv.destroy")
	portal.Get("/processos", portalcadastros.ProcessosIndex).Name("portal.processos.index")
	portal.Post("/processos/prever-cnj", portalcadastros.PreverCNJ).Timeout(25 * time.Second).Name("portal.processos.prever")
	portal.Post("/processos", portalcadastros.ProcessosStore).Timeout(25 * time.Second).Name("portal.processos.store")
	portal.Get("/processos/{processo}", portalcadastros.ProcessosShow).Name("portal.processos.show")
	portal.Put("/processos/{processo}", portalcadastros.ProcessosUpdate).Name("portal.processos.update")
	portal.Post("/processos/{processo}/vincular-parte", portalcadastros.VincularParte).Name("portal.processos.vincular_parte")
	portal.Delete("/processos/{processo}", portalcadastros.ProcessosDestroy).Name("portal.processos.destroy")
	portal.Post("/processos/{processo}/sincronizar", portalcadastros.SincronizarMovimentacoes).Timeout(25 * time.Second).Name("portal.processos.sincronizar")
	portal.Post("/processos/{processo}/movimentacoes", portalcadastros.StoreMovimentacao).Name("portal.processos.movimentacoes.store")
	portal.Post("/processos/{processo}/comentarios", portalcadastros.StoreComentario).Name("portal.processos.comentarios.store")
	portal.Delete("/processos/comentarios/{comentario}", portalcadastros.DestroyComentario).Name("portal.processos.comentarios.destroy")
	portal.Get("/ged", portalged.Index).Name("portal.ged.index")
	portal.Post("/ged", portalged.Store).Limits(web.Limits{Uploads: 25 << 20}).Name("portal.ged.store")
	portal.Post("/ged/importar-url", portalged.ImportarURL).Timeout(25 * time.Second).Name("portal.ged.importar_url")
	portal.Get("/ged/{uuid}/download", portalged.Download).Name("portal.ged.download")
	portal.Put("/ged/{uuid}", portalged.UpdateMeta).Name("portal.ged.update")
	portal.Delete("/ged/{uuid}", portalged.Destroy).Name("portal.ged.destroy")
	portal.Get("/documentacao", portaldocs.Show).Name("portal.docs.show")

	// Área Web do Cliente (/portal/web) — todos os recursos da API integrados no painel visual
	webArea := portal.Prefix("/web")
	webArea.Get("", portalweb.Index).Name("portal.web.index")
	webArea.Get("/processos", portalweb.ProcessosPage).Name("portal.web.processos")
	webArea.Post("/processos/validar-cnj", portalweb.ValidarCNJ).Name("portal.web.processos.validar")
	webArea.Post("/processos/existe", portalweb.VerificarExiste).Name("portal.web.processos.existe")
	webArea.Post("/processos/consultar", portalweb.ConsultarProcesso).Timeout(30 * time.Second).Name("portal.web.processos.consultar")
	webArea.Post("/processos/acompanhar", portalweb.AcompanharProcesso).Name("portal.web.processos.acompanhar")
	webArea.Post("/processos/parar-acompanhar", portalweb.PararAcompanhamentoProcesso).Name("portal.web.processos.parar_acompanhar")
	webArea.Get("/oab", portalweb.OABPage).Name("portal.web.oab")
	webArea.Post("/oab/processos", portalweb.BuscarProcessosOAB).Name("portal.web.oab.processos")
	webArea.Post("/oab/publicacoes", portalweb.BuscarPublicacoesOAB).Name("portal.web.oab.publicacoes")
	webArea.Get("/prazos", portalweb.PrazosPage).Name("portal.web.prazos")
	webArea.Post("/prazos/calcular", portalweb.CalcularPrazo).Name("portal.web.prazos.calcular")
	webArea.Get("/prazos/feriados", portalweb.ListarFeriados).Name("portal.web.prazos.feriados")
	webArea.Get("/financeiro", portalweb.FinanceiroPage).Name("portal.web.financeiro")
	webArea.Post("/financeiro/financiamento", portalweb.CalcularFinanciamento).Name("portal.web.financeiro.financiamento")
	webArea.Get("/financeiro/indices/{codigo}", portalweb.SerieIndice).Name("portal.web.financeiro.serie")
	webArea.Post("/financeiro/coletar", portalweb.ColetarIndices).Timeout(2 * time.Minute).Name("portal.web.financeiro.coletar")
	webArea.Get("/webhooks", portalweb.WebhooksPage).Name("portal.web.webhooks")
	webArea.Post("/webhooks", portalweb.StoreWebhook).Name("portal.web.webhooks.store")
	webArea.Delete("/webhooks/{id}", portalweb.DestroyWebhook).Name("portal.web.webhooks.destroy")
	webArea.Post("/webhooks/testar", portalweb.TestarWebhook).Name("portal.web.webhooks.testar")

	// Painel Administrativo (/admin)
	admin := authed.Prefix("/admin").Middleware(appmw.RequireAdmin{})
	admin.Get("", admindashboard.Show).Name("admin.dashboard")
	admin.Get("/clientes", adminclientes.Index).Name("admin.clientes.index")
	admin.Post("/clientes", adminclientes.Store).Name("admin.clientes.store")
	admin.Put("/clientes/{cliente}", adminclientes.Update).Name("admin.clientes.update")
	admin.Post("/clientes/{cliente}/transferir-plano", adminclientes.TransferPlan).Name("admin.clientes.transfer_plan")
	admin.Delete("/clientes/{cliente}", adminclientes.Destroy).Name("admin.clientes.destroy")
	admin.Get("/planos", adminplanos.Index).Name("admin.planos.index")
	admin.Post("/planos", adminplanos.Store).Name("admin.planos.store")
	admin.Put("/planos/{plano}", adminplanos.Update).Name("admin.planos.update")
	admin.Post("/planos/{plano}/transferir", adminplanos.Transfer).Name("admin.planos.transfer")
	admin.Delete("/planos/{plano}", adminplanos.Destroy).Name("admin.planos.destroy")
	admin.Get("/chaves", adminchaves.Index).Name("admin.chaves.index")
	admin.Post("/chaves", adminchaves.Store).Name("admin.chaves.store")
	admin.Delete("/chaves/{chave}", adminchaves.Destroy).Name("admin.chaves.destroy")
	admin.Get("/leads", adminleads.Index).Name("admin.leads.index")
	admin.Post("/leads", adminleads.Store).Name("admin.leads.store")
	admin.Get("/leads/exportar", adminleads.ExportCSV).Name("admin.leads.export")
	admin.Post("/leads/tokens", adminleads.StoreToken).Name("admin.leads.tokens.store")
	admin.Delete("/leads/tokens/{token}", adminleads.DestroyToken).Name("admin.leads.tokens.destroy")
	admin.Post("/leads/etapas", adminleads.StoreEtapa).Name("admin.leads.etapas.store")
	admin.Put("/leads/etapas/{etapa}", adminleads.UpdateEtapa).Name("admin.leads.etapas.update")
	admin.Delete("/leads/etapas/{etapa}", adminleads.DestroyEtapa).Name("admin.leads.etapas.destroy")
	admin.Get("/calculos-salvos", adminleads.Index).Name("admin.calculos.index")
	admin.Put("/leads/{calculo}", adminleads.Update).Name("admin.leads.update")
	admin.Post("/leads/{calculo}/converter", adminleads.Convert).Name("admin.leads.convert")
	admin.Delete("/leads/{calculo}", adminleads.Destroy).Name("admin.leads.destroy")
	admin.Get("/usos", adminusos.Index).Name("admin.usos.index")
	admin.Get("/eventos", admineventos.Index).Name("admin.eventos.index")
	admin.Get("/admins", adminadmins.Index).Name("admin.admins.index")
	admin.Post("/admins", adminadmins.Store).Name("admin.admins.store")
	admin.Put("/admins/{admin}", adminadmins.Update).Name("admin.admins.update")
	admin.Patch("/admins/{admin}", adminadmins.Toggle).Name("admin.admins.toggle")
	admin.Get("/proxy", adminproxy.Show).Name("admin.proxy.show")
	admin.Put("/proxy", adminproxy.Update).Name("admin.proxy.update")
	admin.Post("/proxy/testar", adminproxy.Test).Timeout(30 * time.Second).Name("admin.proxy.test")
	admin.Get("/configuracoes", adminconfig.Show).Name("admin.configuracoes.show")
	admin.Put("/configuracoes", adminconfig.Update).Name("admin.configuracoes.update")
	admin.Put("/configuracoes/smtp", adminconfig.UpdateSMTP).Name("admin.configuracoes.smtp")
	admin.Post("/configuracoes/testar-smtp", adminconfig.TestarSMTP).Timeout(25 * time.Second).Name("admin.configuracoes.testar_smtp")
	admin.Get("/financeiro", adminfinanceiro.Index).Name("admin.financeiro.index")
	admin.Post("/financeiro/faturas", adminfinanceiro.StoreFatura).Name("admin.financeiro.faturas.store")
	admin.Patch("/financeiro/faturas/{fatura}/pagar", adminfinanceiro.MarcarPago).Name("admin.financeiro.faturas.pagar")
	admin.Patch("/financeiro/faturas/{fatura}/cancelar", adminfinanceiro.Cancelar).Name("admin.financeiro.faturas.cancelar")
	admin.Delete("/financeiro/faturas/{fatura}", adminfinanceiro.DestroyFatura).Name("admin.financeiro.faturas.destroy")
	admin.Get("/integracoes", adminintegracoes.Show).Name("admin.integracoes.show")
	admin.Put("/integracoes", adminintegracoes.Update).Name("admin.integracoes.update")
	admin.Post("/integracoes/testar-asaas", adminintegracoes.TestAsaas).Timeout(15 * time.Second).Name("admin.integracoes.test_asaas")
	admin.Post("/integracoes/testar-stripe", adminintegracoes.TestStripe).Timeout(15 * time.Second).Name("admin.integracoes.test_stripe")
	admin.Get("/ged", adminged.Index).Name("admin.ged.index")
	admin.Post("/ged", adminged.Store).Limits(web.Limits{Uploads: 25 << 20}).Name("admin.ged.store")
	admin.Get("/ged/{uuid}/download", adminged.Download).Name("admin.ged.download")
	admin.Delete("/ged/{uuid}", adminged.Destroy).Name("admin.ged.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
