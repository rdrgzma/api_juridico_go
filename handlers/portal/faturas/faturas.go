package faturas

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
)

type gerarFaturaPortalInput struct {
	Competencia    string `json:"competencia"`
	Provider       string `json:"provider"`
	FormaPagamento string `json:"forma_pagamento"`
	CpfCnpj        string `json:"cpf_cnpj"`
}

func resolveValorPlanoCliente(r *web.Request, cli models.Cliente) int64 {
	if cli.ValorMensalCentavos > 0 {
		return cli.ValorMensalCentavos
	}
	if p, err := actions.BuscarPlanoPorSlug(r, string(cli.Plano)); err == nil && p != nil && p.ValorMensalCentavos > 0 {
		return p.ValorMensalCentavos
	}
	return 0
}

func hostBaseURL(r *web.Request) string {
	scheme := "https"
	if strings.HasPrefix(r.Request.Host, "localhost") || strings.HasPrefix(r.Request.Host, "127.0.0.1") || strings.HasSuffix(r.Request.Host, ".test") {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Request.Host)
}

func Index(r *web.Request) *web.Response {
	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return fail
	}
	user := models.CurrentUser(r)
	podeGerar := cli.FaturamentoClienteHabilitado || (user != nil && user.IsAdmin())

	faturas, err := model.Query[models.Fatura]().
		WhereEq("cliente_id", cli.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var totalPago, totalAberto int64
	for _, f := range faturas {
		switch f.Status {
		case "pago":
			totalPago += f.ValorCentavos
		case "pendente", "vencida":
			totalAberto += f.ValorCentavos
		}
	}

	cfg := actions.ObterConfiguracaoBilling(r)
	asaasOK := cfg.Ativo && strings.TrimSpace(cfg.AsaasAPIKey) != ""
	stripeOK := cfg.Ativo && strings.TrimSpace(cfg.StripeSecretKey) != ""
	agoraLocal := actions.AgoraAdmin(r)

	return inertia.Render("Portal/Faturas", inertia.Props{
		"faturas": faturas,
		"resumo": map[string]any{
			"plano":                 cli.Plano,
			"valor_mensal_centavos": resolveValorPlanoCliente(r, cli),
			"billing_status":        cli.BillingStatus,
			"total_pago_centavos":   totalPago,
			"total_aberto_centavos": totalAberto,
			"pode_gerar_fatura":     podeGerar,
			"gateway_ativo":         asaasOK || stripeOK,
			"asaas_disponivel":      asaasOK,
			"stripe_disponivel":     stripeOK,
			"provedor_padrao":       cfg.ProvedorPadrao,
			"competencia_sugerida":  agoraLocal.Format("2006-01"),
		},
	})
}

func Gerar(r *web.Request) *web.Response {
	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return fail
	}
	user := models.CurrentUser(r)
	if !cli.FaturamentoClienteHabilitado && (user == nil || !user.IsAdmin()) {
		r.Session().Flash("erro", "A geração e pagamento de faturas pelo portal não está ativada para a sua conta.")
		return web.RedirectRoute("portal.faturas.index")
	}

	input, err := r.Bind[gerarFaturaPortalInput]()
	if err != nil {
		return web.Fail(err)
	}

	valor := resolveValorPlanoCliente(r, cli)
	if valor <= 0 {
		r.Session().Flash("erro", "Seu plano atual não possui valor mensal cobrável configurado.")
		return web.RedirectRoute("portal.faturas.index")
	}

	agoraLocal := actions.AgoraAdmin(r)
	comp := strings.TrimSpace(input.Competencia)
	if comp == "" {
		comp = agoraLocal.Format("2006-01")
	}

	// Evita duplicidade se já houver fatura em aberto para a mesma competência
	existente, exErr := model.Query[models.Fatura]().
		WhereEq("cliente_id", cli.ID).
		WhereEq("competencia", comp).
		WhereEq("status", "pendente").
		OrderByDesc("id").
		First(r)
	if exErr == nil && existente.ID > 0 {
		if strings.TrimSpace(existente.InvoiceURL) != "" || strings.TrimSpace(existente.PixCopiaCola) != "" || strings.TrimSpace(existente.BoletoURL) != "" {
			r.Session().Flash("toast", fmt.Sprintf("Já existe uma fatura em aberto para %s (#%d). Utilize os botões de pagamento na lista abaixo.", comp, existente.ID))
			return web.RedirectRoute("portal.faturas.index")
		}
		// Caso a fatura pendente anterior seja manual/sem link, gera o pagamento nela mesma!
		return processarGatewayParaFatura(r, cli, &existente, input.Provider, input.FormaPagamento, input.CpfCnpj)
	}

	venc := time.Date(agoraLocal.Year(), agoraLocal.Month(), agoraLocal.Day(), 23, 59, 59, 0, time.UTC).AddDate(0, 0, 5)
	desc := fmt.Sprintf("Assinatura Robô Jurídico — Plano %s (%s)", cli.Plano, comp)

	fatura := models.Fatura{
		ClienteID:     cli.ID,
		PlanoSlug:     string(cli.Plano),
		Provider:      "manual",
		ValorCentavos: valor,
		Status:        "pendente",
		Competencia:   comp,
		Descricao:     desc,
		VencimentoEm:  &venc,
	}
	if err := model.Create(r, &fatura); err != nil {
		return web.Fail(err)
	}

	return processarGatewayParaFatura(r, cli, &fatura, input.Provider, input.FormaPagamento, input.CpfCnpj)
}

func GerarPagamento(r *web.Request) *web.Response {
	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return fail
	}
	user := models.CurrentUser(r)
	if !cli.FaturamentoClienteHabilitado && (user == nil || !user.IsAdmin()) {
		r.Session().Flash("erro", "O autoatendimento de faturas não está ativado para a sua conta.")
		return web.RedirectRoute("portal.faturas.index")
	}

	id, err := r.PathInt("fatura")
	if err != nil {
		return web.Fail(err)
	}

	fatura, err := model.Query[models.Fatura]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if fatura.Status == "pago" || fatura.Status == "cancelada" {
		r.Session().Flash("erro", "Esta fatura já foi liquidada ou cancelada.")
		return web.RedirectRoute("portal.faturas.index")
	}

	input, _ := r.Bind[gerarFaturaPortalInput]()
	return processarGatewayParaFatura(r, cli, &fatura, input.Provider, input.FormaPagamento, input.CpfCnpj)
}

func processarGatewayParaFatura(
	r *web.Request,
	cli models.Cliente,
	fatura *models.Fatura,
	providerRaw string,
	formaPagamento string,
	cpfCnpj string,
) *web.Response {
	cfg := actions.ObterConfiguracaoBilling(r)
	asaasOK := cfg.Ativo && strings.TrimSpace(cfg.AsaasAPIKey) != ""
	stripeOK := cfg.Ativo && strings.TrimSpace(cfg.StripeSecretKey) != ""

	prov := strings.ToLower(strings.TrimSpace(providerRaw))
	if prov == "" {
		prov = strings.ToLower(strings.TrimSpace(cfg.ProvedorPadrao))
	}
	if prov == "asaas" && !asaasOK && stripeOK {
		prov = "stripe"
	} else if prov == "stripe" && !stripeOK && asaasOK {
		prov = "asaas"
	}

	venc := time.Now().UTC().AddDate(0, 0, 5)
	if fatura.VencimentoEm != nil {
		venc = *fatura.VencimentoEm
	}

	var (
		gwRes actions.GatewayChargeResult
		gwErr error
	)

	switch {
	case prov == "asaas" && asaasOK:
		gwRes, gwErr = actions.GerarCobrancaAsaasDetalhada(r, cfg, &cli, fatura.ValorCentavos, venc, fatura.Descricao, formaPagamento, cpfCnpj)
	case prov == "stripe" && stripeOK:
		base := hostBaseURL(r)
		gwRes, gwErr = actions.GerarCheckoutStripe(r, cfg, &cli, fatura.ValorCentavos, fatura.Descricao, base+"/portal/faturas?pago=1", base+"/portal/faturas")
	default:
		prov = "manual"
		fatura.Provider = "manual"
		_ = model.Save(r, fatura)
		r.Session().Flash("toast", fmt.Sprintf("Fatura #%d gerada! Nenhum gateway online (Asaas/Stripe) está ativo no momento; solicite o pagamento ao administrador.", fatura.ID))
		return web.RedirectRoute("portal.faturas.index")
	}

	if gwErr != nil {
		r.Session().Flash("erro", "Fatura #"+fmt.Sprintf("%d", fatura.ID)+" registrada, mas o gateway retornou aviso: "+gwErr.Error())
		return web.RedirectRoute("portal.faturas.index")
	}

	fatura.Provider = prov
	fatura.ExternalID = gwRes.ExternalID
	fatura.InvoiceURL = gwRes.InvoiceURL
	fatura.BoletoURL = gwRes.BoletoURL
	if gwRes.PixCopiaCola != "" {
		fatura.PixCopiaCola = gwRes.PixCopiaCola
	}
	if err := model.Save(r, fatura); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"fatura_gerada_portal",
		fmt.Sprintf("fatura:%d", fatura.ID),
		fmt.Sprintf("Cliente '%s' gerou pagamento #%d via %s (R$ %.2f)", cli.Nome, fatura.ID, prov, float64(fatura.ValorCentavos)/100),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Fatura #%d pronta para pagamento via %s!", fatura.ID, strings.ToUpper(prov)))
	return web.RedirectRoute("portal.faturas.index")
}
