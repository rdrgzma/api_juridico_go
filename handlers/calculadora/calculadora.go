package calculadora

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/juridico/calculator"
	"app/services"
)

type identifyInput struct {
	NumeroProcesso string `json:"numero_processo"`
}

type importForm struct {
	Planilha *web.Upload `json:"planilha"`
	Texto    string      `json:"texto"`
}

type exportQuery struct {
	Formato string `json:"formato"`
}

func Index(r *web.Request) *web.Response {
	indices := services.From(r).CalcEngine.Repositorio().ListarIndices()

	return inertia.Render("Public/Calculadora", inertia.Props{
		"indices": indices,
		"hoje":    date.Now(r).Format("2006-01-02"),
	})
}

func Calculate(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil || len(body) == 0 {
		return web.JSON(map[string]any{
			"sucesso":  false,
			"mensagem": "Dados do cálculo inválidos ou vazios.",
		}).WithStatus(http.StatusBadRequest)
	}

	var req calculator.CalculoJudicialRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return web.JSON(map[string]any{
			"sucesso":  false,
			"mensagem": "JSON de cálculo malformado.",
		}).WithStatus(http.StatusBadRequest)
	}

	resp, err := services.From(r).CalcEngine.Executar(req)
	if err != nil {
		return web.JSON(map[string]any{
			"sucesso":  false,
			"mensagem": err.Error(),
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(resp)
}

func IdentifyProcess(r *web.Request) *web.Response {
	input, err := r.Bind[identifyInput]()
	if err != nil || len(strings.TrimSpace(input.NumeroProcesso)) < 15 {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": "Informe um número de processo CNJ válido (mínimo 15 caracteres).",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	info := actions.AutocompletarPorProcesso(r, input.NumeroProcesso)
	status := http.StatusOK
	if !info.OK {
		status = http.StatusUnprocessableEntity
	}

	return web.JSON(info).WithStatus(status)
}

func ImportSpreadsheet(r *web.Request) *web.Response {
	nomeArquivo := "dados_colados.csv"
	var conteudo []byte

	var form importForm
	if err := r.BindInto(&form); err == nil {
		if form.Planilha != nil {
			if form.Planilha.Name != "" {
				nomeArquivo = form.Planilha.Name
			}
			if file, err := form.Planilha.Open(); err == nil {
				defer file.Close()
				conteudo, _ = io.ReadAll(file)
			}
		} else if strings.TrimSpace(form.Texto) != "" {
			conteudo = []byte(form.Texto)
		}
	}

	if len(conteudo) == 0 {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": "Nenhum arquivo (.xlsx/.csv) ou texto colado foi fornecido.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	parcelas, err := calculator.ImportarPlanilha(nomeArquivo, conteudo)
	if err != nil {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": err.Error(),
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	return web.JSON(map[string]any{
		"ok":             true,
		"total_parcelas": len(parcelas),
		"arquivo":        nomeArquivo,
		"parcelas":       parcelas,
	})
}

func ExportSpreadsheet(r *web.Request) *web.Response {
	formato := "xlsx"
	if q, err := r.Query[exportQuery](); err == nil && strings.TrimSpace(q.Formato) != "" {
		formato = strings.ToLower(strings.TrimSpace(q.Formato))
	}

	body, err := io.ReadAll(r.Body)
	if err != nil || len(body) == 0 {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	var respCalculo *calculator.CalculoJudicialResponse
	var jaCalculado calculator.CalculoJudicialResponse
	if err := json.Unmarshal(body, &jaCalculado); err == nil && (len(jaCalculado.ItensLiquidados) > 0 || len(jaCalculado.Itens) > 0) {
		respCalculo = &jaCalculado
	} else {
		var reqCalculo calculator.CalculoJudicialRequest
		if err := json.Unmarshal(body, &reqCalculo); err != nil {
			return web.Abort(http.StatusUnprocessableEntity)
		}
		calculado, err := services.From(r).CalcEngine.Executar(reqCalculo)
		if err != nil {
			return web.Abort(http.StatusUnprocessableEntity)
		}
		respCalculo = calculado
	}

	if formato == "csv" {
		csvBytes, err := calculator.ExportarMemoriaCSV(respCalculo)
		if err != nil {
			return web.Fail(err)
		}
		return web.Attachment("memoria-calculo-judicial.csv", bytes.NewReader(csvBytes)).
			WithHeader("Content-Type", "text/csv; charset=utf-8")
	}

	xlsxBytes, err := calculator.ExportarMemoriaXLSX(respCalculo)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment("memoria-calculo-judicial.xlsx", bytes.NewReader(xlsxBytes)).
		WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
}
