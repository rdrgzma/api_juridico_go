package financeiro

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type faturaAdminRow struct {
	ID            int64      `json:"id" db:"id"`
	ClienteID     int64      `json:"cliente_id" db:"cliente_id"`
	ClienteNome   string     `json:"cliente_nome" db:"cliente_nome"`
	ClienteEmail  string     `json:"cliente_email" db:"cliente_email"`
	PlanoSlug     string     `json:"plano_slug" db:"plano_slug"`
	Provider      string     `json:"provider" db:"provider"`
	ExternalID    string     `json:"external_id" db:"external_id"`
	InvoiceURL    string     `json:"invoice_url" db:"invoice_url"`
	BoletoURL     string     `json:"boleto_url" db:"boleto_url"`
	ValorCentavos int64      `json:"valor_centavos" db:"valor_centavos"`
	Status        string     `json:"status" db:"status"`
	Competencia   string     `json:"competencia" db:"competencia"`
	Descricao     string     `json:"descricao" db:"descricao"`
	VencimentoEm  *time.Time `json:"vencimento_em" db:"vencimento_em"`
	PagoEm        *time.Time `json:"pago_em" db:"pago_em"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

type StoreFaturaInput struct {
	ClienteID     int64  `json:"cliente_id"`
	Provider      string `json:"provider"`
	ValorCentavos int64  `json:"valor_centavos"`
	Competencia   string `json:"competencia"`
	VencimentoEm  string `json:"vencimento_em"`
	Descricao     string `json:"descricao"`
}

func Index(r *web.Request) *web.Response {
	faturas, err := db.Select[faturaAdminRow](r, `
		SELECT f.id, f.cliente_id, c.nome AS cliente_nome, c.email AS cliente_email,
		       f.plano_slug, f.provider, f.external_id, f.invoice_url, f.boleto_url,
		       f.valor_centavos, f.status, f.competencia, f.descricao,
		       f.vencimento_em, f.pago_em, f.created_at
		FROM faturas f
		INNER JOIN clientes c ON c.id = f.cliente_id
		ORDER BY f.id DESC
		LIMIT 200
	`)
	if err != nil {
		return web.Fail(err)
	}

	clientes, err := db.Select[struct {
		ID                  int64  `json:"id" db:"id"`
		Nome                string `json:"nome" db:"nome"`
		Email               string `json:"email" db:"email"`
		Plano               string `json:"plano" db:"plano"`
		ValorMensalCentavos int64  `json:"valor_mensal_centavos" db:"valor_mensal_centavos"`
		Ativo               bool   `json:"ativo" db:"ativo"`
	}](r, `SELECT id, nome, email, plano, valor_mensal_centavos, ativo FROM clientes ORDER BY nome ASC`)
	if err != nil {
		return web.Fail(err)
	}

	var mrrCentavos int64
	for _, c := range clientes {
		if c.Ativo {
			mrrCentavos += c.ValorMensalCentavos
		}
	}

	now := date.Now(r).UTC()
	inicioMes := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	var recebidoMesCentavos, pendenteCentavos, vencidoCentavos int64
	for _, f := range faturas {
		switch f.Status {
		case "pago":
			if f.PagoEm != nil && !f.PagoEm.Before(inicioMes) {
				recebidoMesCentavos += f.ValorCentavos
			}
		case "pendente":
			pendenteCentavos += f.ValorCentavos
		case "vencida":
			vencidoCentavos += f.ValorCentavos
		}
	}

	cfg := actions.ObterConfiguracaoBilling(r)

	return inertia.Render("Admin/Financeiro", inertia.Props{
		"faturas":  faturas,
		"clientes": clientes,
		"resumo": map[string]any{
			"mrr_centavos":          mrrCentavos,
			"recebido_mes_centavos": recebidoMesCentavos,
			"pendente_centavos":     pendenteCentavos,
			"vencido_centavos":      vencidoCentavos,
			"provedor_padrao":       cfg.ProvedorPadrao,
		},
	})
}

func StoreFatura(r *web.Request) *web.Response {
	input, err := r.Bind[StoreFaturaInput]()
	if err != nil {
		return web.Fail(err)
	}

	cli, err := model.Find[models.Cliente](r, input.ClienteID)
	if err != nil {
		r.Session().Flash("erro", "Cliente não encontrado.")
		return web.RedirectRoute("admin.financeiro.index")
	}

	valor := input.ValorCentavos
	if valor <= 0 {
		valor = cli.ValorMensalCentavos
	}
	if valor <= 0 {
		r.Session().Flash("erro", "Informe um valor maior que zero para a fatura.")
		return web.RedirectRoute("admin.financeiro.index")
	}

	venc := time.Now().AddDate(0, 0, 5)
	if strings.TrimSpace(input.VencimentoEm) != "" {
		if parsed, pErr := time.Parse("2006-01-02", strings.TrimSpace(input.VencimentoEm)); pErr == nil {
			venc = parsed
		}
	}

	comp := strings.TrimSpace(input.Competencia)
	if comp == "" {
		comp = venc.Format("2006-01")
	}

	desc := strings.TrimSpace(input.Descricao)
	if desc == "" {
		desc = fmt.Sprintf("Assinatura Robô Jurídico — Plano %s (%s)", cli.Plano, comp)
	}

	prov := strings.ToLower(strings.TrimSpace(input.Provider))
	if prov != "asaas" && prov != "stripe" && prov != "manual" {
		prov = "manual"
	}

	cfg := actions.ObterConfiguracaoBilling(r)
	var gwRes actions.GatewayChargeResult
	var gwErr error

	if prov == "asaas" && cfg.AsaasAPIKey != "" {
		gwRes, gwErr = actions.GerarCobrancaAsaas(r, cfg, &cli, valor, venc, desc)
	} else if prov == "stripe" && cfg.StripeSecretKey != "" {
		scheme := "https"
		if strings.HasPrefix(r.Request.Host, "localhost") || strings.HasPrefix(r.Request.Host, "127.0.0.1") || strings.HasSuffix(r.Request.Host, ".test") {
			scheme = "http"
		}
		base := fmt.Sprintf("%s://%s", scheme, r.Request.Host)
		gwRes, gwErr = actions.GerarCheckoutStripe(r, cfg, &cli, valor, desc, base+"/portal/faturas?pago=1", base+"/portal/faturas")
	}

	if gwErr != nil {
		r.Session().Flash("erro", "Fatura salva localmente, mas gateway retornou aviso: "+gwErr.Error())
		prov = "manual"
	}

	fatura := models.Fatura{
		ClienteID:     cli.ID,
		PlanoSlug:     string(cli.Plano),
		Provider:      prov,
		ExternalID:    gwRes.ExternalID,
		InvoiceURL:    gwRes.InvoiceURL,
		BoletoURL:     gwRes.BoletoURL,
		PixCopiaCola:  gwRes.PixCopiaCola,
		ValorCentavos: valor,
		Status:        "pendente",
		Competencia:   comp,
		Descricao:     desc,
		VencimentoEm:  &venc,
	}
	if err := model.Create(r, &fatura); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"fatura_gerada",
		fmt.Sprintf("fatura:%d", fatura.ID),
		fmt.Sprintf("Fatura #%d gerada para %s (%s, R$ %.2f)", fatura.ID, cli.Nome, prov, float64(valor)/100),
		r.IP(),
	)

	if gwErr == nil {
		r.Session().Flash("toast", fmt.Sprintf("Fatura #%d gerada com sucesso (%s).", fatura.ID, prov))
	}
	return web.RedirectRoute("admin.financeiro.index")
}

func MarcarPago(r *web.Request) *web.Response {
	id, err := r.PathInt("fatura")
	if err != nil {
		return web.Fail(err)
	}

	fatura, err := model.Find[models.Fatura](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	now := time.Now().UTC()
	fatura.Status = "pago"
	fatura.PagoEm = &now
	if err := model.Save(r, &fatura); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", fmt.Sprintf("Fatura #%d marcada como paga.", fatura.ID))
	return web.RedirectRoute("admin.financeiro.index")
}

func Cancelar(r *web.Request) *web.Response {
	id, err := r.PathInt("fatura")
	if err != nil {
		return web.Fail(err)
	}

	fatura, err := model.Find[models.Fatura](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	fatura.Status = "cancelada"
	if err := model.Save(r, &fatura); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", fmt.Sprintf("Fatura #%d cancelada.", fatura.ID))
	return web.RedirectRoute("admin.financeiro.index")
}

func DestroyFatura(r *web.Request) *web.Response {
	id, err := r.PathInt("fatura")
	if err != nil {
		return web.Fail(err)
	}

	fatura, err := model.Find[models.Fatura](r, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &fatura); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Fatura removida.")
	return web.RedirectRoute("admin.financeiro.index")
}
