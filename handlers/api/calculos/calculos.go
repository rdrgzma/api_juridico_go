package calculos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/api/apierr"
	"app/juridico/calculator"
	"app/services"
)

type importarUploadForm struct {
	Planilha *web.Upload `json:"planilha"`
	Arquivo  *web.Upload `json:"arquivo"`
}

type importarQuery struct {
	Arquivo string `json:"arquivo"`
}

type exportarQuery struct {
	Formato string `json:"formato"`
}

func Indices(r *web.Request) *web.Response {
	indices := services.From(r).CalcEngine.Repositorio().ListarIndices()
	return web.JSON(map[string]any{
		"ok":      true,
		"indices": indices,
	})
}

func SerieIndice(r *web.Request) *web.Response {
	codigo := r.PathValue("codigo")
	serie, err := services.From(r).CalcEngine.Repositorio().ObterSerieCompleta(strings.ToUpper(codigo))
	if err != nil {
		return apierr.JSON(r, http.StatusNotFound, "indice_nao_encontrado",
			fmt.Sprintf("Índice '%s' não encontrado.", codigo))
	}

	return web.JSON(map[string]any{
		"ok":     true,
		"codigo": strings.ToUpper(codigo),
		"serie":  serie,
	})
}

func Judicial(r *web.Request) *web.Response {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil || len(bodyBytes) == 0 {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida",
			"Corpo da requisição JSON inválido ou malformado.")
	}

	var req calculator.CalculoJudicialRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida",
			"Corpo da requisição JSON inválido ou malformado.")
	}

	resp, err := services.From(r).CalcEngine.Executar(req)
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "erro_calculo", err.Error())
	}

	return web.JSON(resp)
}

func Financiamento(r *web.Request) *web.Response {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil || len(bodyBytes) == 0 {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida",
			"Corpo da requisição JSON inválido ou malformado.")
	}

	var req calculator.CalculoFinanciamentoRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida",
			"Corpo da requisição JSON inválido ou malformado.")
	}

	resp, err := calculator.CalcularRevisaoFinanciamento(req)
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "erro_calculo_financiamento", err.Error())
	}

	return web.JSON(resp)
}

func ImportarPlanilha(r *web.Request) *web.Response {
	nomeArquivo := "planilha.csv"
	var conteudo []byte

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		var form importarUploadForm
		if err := r.BindInto(&form); err == nil {
			upload := form.Planilha
			if upload == nil {
				upload = form.Arquivo
			}
			if upload != nil {
				if upload.Name != "" {
					nomeArquivo = upload.Name
				}
				if file, err := upload.Open(); err == nil {
					defer file.Close()
					conteudo, _ = io.ReadAll(file)
				}
			}
		}
	}

	if len(conteudo) == 0 {
		if fn := r.Header.Get("X-Filename"); fn != "" {
			nomeArquivo = fn
		} else if q, err := r.Query[importarQuery](); err == nil && q.Arquivo != "" {
			nomeArquivo = q.Arquivo
		}
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil || len(bodyBytes) == 0 {
			return apierr.JSON(r, http.StatusBadRequest, "arquivo_vazio",
				"Nenhum arquivo ou texto enviado para importação.")
		}
		conteudo = bodyBytes
	}

	parcelas, err := calculator.ImportarPlanilha(nomeArquivo, conteudo)
	if err != nil {
		return apierr.JSON(r, http.StatusUnprocessableEntity, "erro_importacao", err.Error())
	}

	return web.JSON(map[string]any{
		"ok":             true,
		"total_parcelas": len(parcelas),
		"arquivo":        nomeArquivo,
		"parcelas":       parcelas,
	})
}

func ExportarPlanilha(r *web.Request) *web.Response {
	formato := "xlsx"
	if q, err := r.Query[exportarQuery](); err == nil && strings.TrimSpace(q.Formato) != "" {
		formato = strings.ToLower(strings.TrimSpace(q.Formato))
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil || len(bodyBytes) == 0 {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida",
			"Envie o JSON do cálculo judicial ou os parâmetros das parcelas.")
	}

	var respCalculo *calculator.CalculoJudicialResponse
	var jaCalculado calculator.CalculoJudicialResponse
	if err := json.Unmarshal(bodyBytes, &jaCalculado); err == nil && (len(jaCalculado.ItensLiquidados) > 0 || len(jaCalculado.Itens) > 0) {
		respCalculo = &jaCalculado
	} else {
		var reqCalculo calculator.CalculoJudicialRequest
		if err := json.Unmarshal(bodyBytes, &reqCalculo); err != nil {
			return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida",
				"JSON inválido para exportação de planilha.")
		}
		calculado, err := services.From(r).CalcEngine.Executar(reqCalculo)
		if err != nil {
			return apierr.JSON(r, http.StatusUnprocessableEntity, "erro_calculo", err.Error())
		}
		respCalculo = calculado
	}

	if formato == "csv" {
		csvBytes, err := calculator.ExportarMemoriaCSV(respCalculo)
		if err != nil {
			return apierr.JSON(r, http.StatusInternalServerError, "erro_exportacao", err.Error())
		}
		return web.Attachment("memoria-calculo-judicial.csv", bytes.NewReader(csvBytes)).
			WithHeader("Content-Type", "text/csv; charset=utf-8")
	}

	xlsxBytes, err := calculator.ExportarMemoriaXLSX(respCalculo)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_exportacao", err.Error())
	}

	return web.Attachment("memoria-calculo-judicial.xlsx", bytes.NewReader(xlsxBytes)).
		WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
}

func Coletar(r *web.Request) *web.Response {
	worker := services.From(r).Coletor
	if worker == nil {
		return apierr.JSON(r, http.StatusServiceUnavailable, "worker_nao_disponivel",
			"Worker de coleta não configurado.")
	}

	rel := worker.Executar(r)
	return web.JSON(map[string]any{
		"ok":        true,
		"relatorio": rel,
	})
}

func StatusColeta(r *web.Request) *web.Response {
	worker := services.From(r).Coletor
	if worker == nil {
		return apierr.JSON(r, http.StatusServiceUnavailable, "worker_nao_disponivel",
			"Worker de coleta não configurado.")
	}

	rel, ultima, emExec := worker.UltimoRelatorio()
	var ultimaStr string
	if !ultima.IsZero() {
		ultimaStr = ultima.Format(time.RFC3339)
	}

	return web.JSON(map[string]any{
		"ok":               true,
		"em_execucao":      emExec,
		"ultima_execucao":  ultimaStr,
		"ultimo_relatorio": rel,
	})
}
