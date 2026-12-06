package webarea

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/juridico/calculator"
	"app/services"
)

func FinanceiroPage(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	svc := services.From(r)
	indices := svc.CalcEngine.Repositorio().ListarIndices()

	var statusColeta map[string]any
	if svc.Coletor != nil {
		rel, ultima, emExec := svc.Coletor.UltimoRelatorio()
		ultimaStr := ""
		if !ultima.IsZero() {
			ultimaStr = ultima.Format(time.RFC3339)
		}
		statusColeta = map[string]any{
			"em_execucao":      emExec,
			"ultima_execucao":  ultimaStr,
			"ultimo_relatorio": rel,
		}
	}

	return inertia.Render("Portal/Web/Financeiro", inertia.Props{
		"cliente":      cliente,
		"indices":      indices,
		"statusColeta": statusColeta,
	})
}

func CalcularFinanciamento(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil || len(bodyBytes) == 0 {
		return erroJSON(http.StatusBadRequest, "requisicao_invalida", "Informe os dados do financiamento bancário.")
	}

	var req calculator.CalculoFinanciamentoRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		return erroJSON(http.StatusBadRequest, "requisicao_invalida", "Formato JSON inválido para revisão de financiamento.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:calculos.financiamento", "/portal/web/financeiro/financiamento", false, func() *web.Response {
		resp, err := calculator.CalcularRevisaoFinanciamento(req)
		if err != nil {
			return erroJSON(http.StatusUnprocessableEntity, "erro_calculo_financiamento", err.Error())
		}
		return web.JSON(resp)
	})
}

func SerieIndice(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	codigo := strings.ToUpper(strings.TrimSpace(r.PathValue("codigo")))
	return portalctx.ExecutarComCota(r, cliente, "web:calculos.indice_serie", "/portal/web/financeiro/indices/"+codigo, false, func() *web.Response {
		serie, err := services.From(r).CalcEngine.Repositorio().ObterSerieCompleta(codigo)
		if err != nil {
			return erroJSON(http.StatusNotFound, "indice_nao_encontrado", fmt.Sprintf("Índice '%s' não encontrado.", codigo))
		}

		return web.JSON(map[string]any{
			"ok":     true,
			"codigo": codigo,
			"serie":  serie,
		})
	})
}

func ColetarIndices(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	worker := services.From(r).Coletor
	if worker == nil {
		return erroJSON(http.StatusServiceUnavailable, "worker_nao_disponivel", "Worker de coleta não configurado.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:calculos.coletar", "/portal/web/financeiro/coletar", false, func() *web.Response {
		rel := worker.Executar(r)
		return web.JSON(map[string]any{
			"ok":        true,
			"relatorio": rel,
			"indices":   services.From(r).CalcEngine.Repositorio().ListarIndices(),
		})
	})
}
