package laudos

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/juridico/calculator"
	"app/models"
	"app/services"
	"app/support/qrcode"
)

type emitirLaudoPayload struct {
	Nome               string                            `json:"nome"`
	Email              string                            `json:"email"`
	Whatsapp           string                            `json:"whatsapp"`
	OAB                string                            `json:"oab"`
	ProcessoJuridicoID *int64                            `json:"processo_juridico_id"`
	DadosCalculo       calculator.CalculoJudicialRequest `json:"dados_calculo"`
}

type exportQuery struct {
	Formato string `json:"formato"`
}

func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(r.Body)
	if err != nil || len(body) == 0 {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": "Dados do laudo não enviados.",
		}).WithStatus(http.StatusBadRequest)
	}

	var payload emitirLaudoPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": "Formato JSON inválido para emissão do laudo.",
		}).WithStatus(http.StatusBadRequest)
	}

	nome := strings.TrimSpace(payload.Nome)
	email := strings.TrimSpace(payload.Email)
	whatsapp := strings.TrimSpace(payload.Whatsapp)
	if nome == "" || email == "" || !strings.Contains(email, "@") || whatsapp == "" {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": "Informe nome completo, e-mail válido e WhatsApp para emitir o laudo certificado.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	// Recalcula no servidor para garantir integridade pericial antes de certificar...
	resultado, err := services.From(r).CalcEngine.Executar(payload.DadosCalculo)
	if err != nil {
		return web.JSON(map[string]any{
			"ok":       false,
			"mensagem": err.Error(),
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	var clienteID *int64
	if user := models.CurrentUser(r); user != nil && user.ClienteID != nil {
		clienteID = user.ClienteID
	}

	calculo, err := actions.SalvarCalculoComProcesso(
		r,
		payload.DadosCalculo,
		resultado,
		actions.LeadInput{
			Nome:     nome,
			Email:    email,
			Whatsapp: whatsapp,
			OAB:      strings.TrimSpace(payload.OAB),
		},
		r.IP(),
		clienteID,
		payload.ProcessoJuridicoID,
	)
	if err != nil {
		return web.Fail(err)
	}

	urlLaudo := "/laudo/" + calculo.UUID + "/imprimir"
	urlValidacao := "/validar/" + calculo.UUID

	return web.JSON(map[string]any{
		"ok":            true,
		"uuid":          calculo.UUID,
		"hash":          calculo.HashValidacao,
		"url_laudo":     urlLaudo,
		"url_validacao": urlValidacao,
	})
}

func Show(r *web.Request) *web.Response {
	id := r.PathValue("uuid")
	calculo, err := model.Query[models.CalculoSalvo]().WhereEq("uuid", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	urlValidacao, err := urls.Route(r, "laudos.verify", "uuid", calculo.UUID)
	if err != nil || urlValidacao == "" {
		urlValidacao = r.Root() + "/validar/" + calculo.UUID
	}
	if strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") && strings.HasPrefix(urlValidacao, "http://") {
		urlValidacao = "https://" + strings.TrimPrefix(urlValidacao, "http://")
	}

	var requisicao map[string]any
	_ = json.Unmarshal([]byte(calculo.PayloadRequisicao), &requisicao)

	var resultado map[string]any
	_ = json.Unmarshal([]byte(calculo.ResultadoJSON), &resultado)

	return inertia.Render("Public/LaudoImprimir", inertia.Props{
		"calculo":              calculo,
		"urlValidacao":         urlValidacao,
		"qrCodeDataUri":        qrcode.RenderDataURI(urlValidacao, 160),
		"requisicao":           requisicao,
		"resultado":            resultado,
		"dataEmissaoFormatada": actions.FormatarDataHoraAdmin(r, calculo.CreatedAt),
	})
}

func Export(r *web.Request) *web.Response {
	id := r.PathValue("uuid")
	calculo, err := model.Query[models.CalculoSalvo]().WhereEq("uuid", id).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	var respCalculo calculator.CalculoJudicialResponse
	if err := json.Unmarshal([]byte(calculo.ResultadoJSON), &respCalculo); err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	formato := "xlsx"
	if q, err := r.Query[exportQuery](); err == nil && strings.TrimSpace(q.Formato) != "" {
		formato = strings.ToLower(strings.TrimSpace(q.Formato))
	}

	prefixo := calculo.UUID
	if len(prefixo) > 8 {
		prefixo = prefixo[:8]
	}

	if formato == "csv" {
		csvBytes, err := calculator.ExportarMemoriaCSV(&respCalculo)
		if err != nil {
			return web.Fail(err)
		}
		return web.Attachment("laudo-"+prefixo+".csv", bytes.NewReader(csvBytes)).
			WithHeader("Content-Type", "text/csv; charset=utf-8")
	}

	xlsxBytes, err := calculator.ExportarMemoriaXLSX(&respCalculo)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment("laudo-"+prefixo+".xlsx", bytes.NewReader(xlsxBytes)).
		WithHeader("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
}

func Verify(r *web.Request) *web.Response {
	id := r.PathValue("uuid")
	res, err := actions.VerificarAutenticidade(r, id)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Public/ValidarLaudo", inertia.Props{
		"valido":        res.Valido,
		"motivo":        res.Motivo,
		"calculo":       res.Calculo,
		"hashValidacao": res.HashValidacao,
		"dataEmissao":   res.DataEmissao,
		"uuidBuscado":   id,
	})
}
