package relatorios

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/api/apierr"
	appmw "app/middleware"
	"app/models"
)

type gerarPayload struct {
	Titulo             string   `json:"titulo"`
	Numeros            []string `json:"numeros"`
	OABUF              string   `json:"oab_uf"`
	OABNumero          string   `json:"oab_numero"`
	DiasOAB            int      `json:"dias_oab"`
	Modo               string   `json:"modo"`
	IncluirPublicacoes *bool    `json:"incluir_publicacoes"`
}

type configPayload struct {
	Periodicidade       string   `json:"periodicidade"`
	Horario             string   `json:"horario"`
	ProcessosMonitorados []string `json:"processos_monitorados"`
}

func resolveClienteAPI(r *web.Request) (models.Cliente, *web.Response) {
	id := appmw.IdentidadeFrom(r)
	if id == nil || id.ClienteID <= 0 {
		return models.Cliente{}, apierr.JSON(r, http.StatusForbidden, "cliente_nao_identificado",
			"Este endpoint requer uma chave de API vinculada a um cliente.")
	}
	cli, err := model.Find[models.Cliente](r, id.ClienteID)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Cliente{}, apierr.JSON(r, http.StatusNotFound, "cliente_nao_encontrado", "Cliente não encontrado.")
		}
		return models.Cliente{}, apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao carregar dados do cliente.")
	}
	return cli, nil
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	cota, err := actions.ObterCotaRelatoriosMes(r, cliente)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao consultar cota de relatórios.")
	}

	lista, err := model.Query[models.RelatorioProcesso]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao listar relatórios.")
	}

	return web.JSON(map[string]any{
		"ok":                    true,
		"cota":                  cota,
		"processos_monitorados": actions.ParseProcessosMonitorados(cliente.RelatorioProcessosMonitorados),
		"total":                 len(lista),
		"relatorios":            lista,
	})
}

func Store(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	var body gerarPayload
	_ = r.BindInto(&body)

	record, snap, err := actions.GerarRelatorioProcessos(r, cliente, actions.GerarRelatorioInput{
		Titulo:             body.Titulo,
		Numeros:            body.Numeros,
		OABUF:              body.OABUF,
		OABNumero:          body.OABNumero,
		DiasOAB:            body.DiasOAB,
		Modo:               body.Modo,
		IncluirPublicacoes: body.IncluirPublicacoes,
		Origem:             "api",
		Periodicidade:      string(models.PeriodicidadeSobDemanda),
	})
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrRelatoriosDesabilitados):
			return apierr.JSON(r, http.StatusForbidden, "relatorios_nao_habilitados",
				"Relatórios de processos não estão incluídos no seu plano atual. Solicite upgrade ao administrador.")
		case errors.Is(err, actions.ErrLimiteRelatoriosAtingido):
			return apierr.JSON(r, http.StatusPaymentRequired, "limite_relatorios_atingido",
				fmt.Sprintf("Limite mensal de %d relatório(s) atingido. A cota renova no dia 1º.", cliente.LimiteRelatoriosMes))
		case errors.Is(err, actions.ErrSemProcessosRelatorio):
			return apierr.JSON(r, http.StatusUnprocessableEntity, "entrada_invalida", err.Error())
		default:
			return apierr.JSON(r, http.StatusInternalServerError, "erro_gerar_relatorio", err.Error())
		}
	}

	cota, _ := actions.ObterCotaRelatoriosMes(r, cliente)

	return web.Created(map[string]any{
		"ok":        true,
		"uuid":      record.UUID,
		"url_pdf":   fmt.Sprintf("%s/v1/relatorios/%s/pdf", r.Root(), record.UUID),
		"cota":      cota,
		"relatorio": snap,
	})
}

func Show(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	record, err := model.Query[models.RelatorioProcesso]().
		WhereEq("uuid", strings.TrimSpace(r.PathValue("uuid"))).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return apierr.JSON(r, http.StatusNotFound, "relatorio_nao_encontrado", "Relatório não encontrado.")
		}
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao carregar relatório.")
	}

	snap, err := actions.ParseRelatorioSnapshot(record)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao ler conteúdo do relatório.")
	}
	snap.GeradoEmFormatado = actions.FormatarDataHoraAdmin(r, record.GeradoEm)

	return web.JSON(map[string]any{
		"ok":        true,
		"uuid":      record.UUID,
		"url_pdf":   fmt.Sprintf("%s/v1/relatorios/%s/pdf", r.Root(), record.UUID),
		"relatorio": snap,
	})
}

func PDF(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	record, err := model.Query[models.RelatorioProcesso]().
		WhereEq("uuid", strings.TrimSpace(r.PathValue("uuid"))).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return apierr.JSON(r, http.StatusNotFound, "relatorio_nao_encontrado", "Relatório não encontrado.")
		}
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao carregar relatório.")
	}

	snap, err := actions.ParseRelatorioSnapshot(record)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao ler conteúdo do relatório.")
	}
	snap.GeradoEmFormatado = actions.FormatarDataHoraAdmin(r, record.GeradoEm)

	pdfBytes := actions.RenderRelatorioPDF(r, record, snap)
	filename := fmt.Sprintf("relatorio-processos-%s.pdf", record.UUID[:8])

	return web.Attachment(filename, bytes.NewReader(pdfBytes)).
		WithHeader("Content-Type", "application/pdf")
}

func GetConfig(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	cota, err := actions.ObterCotaRelatoriosMes(r, cliente)
	if err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao consultar configuração.")
	}

	return web.JSON(map[string]any{
		"ok":                    true,
		"cota":                  cota,
		"processos_monitorados": actions.ParseProcessosMonitorados(cliente.RelatorioProcessosMonitorados),
	})
}

func UpdateConfig(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAPI(r)
	if fail != nil {
		return fail
	}

	body, err := r.Bind[configPayload]()
	if err != nil {
		return apierr.JSON(r, http.StatusBadRequest, "requisicao_invalida", "Corpo JSON inválido.")
	}

	if strings.TrimSpace(body.Periodicidade) != "" {
		cliente.RelatorioPeriodicidade = models.NormalizarPeriodicidade(strings.ToLower(strings.TrimSpace(body.Periodicidade)))
	}
	if h := strings.TrimSpace(body.Horario); h != "" && len(h) <= 10 {
		cliente.RelatorioHorario = h
	}
	if body.ProcessosMonitorados != nil {
		cliente.RelatorioProcessosMonitorados = actions.SerializeProcessosMonitorados(body.ProcessosMonitorados)
	}

	if err := model.Save(r, &cliente); err != nil {
		return apierr.JSON(r, http.StatusInternalServerError, "erro_interno", "Erro ao salvar configuração de relatórios.")
	}

	cota, _ := actions.ObterCotaRelatoriosMes(r, cliente)

	return web.JSON(map[string]any{
		"ok":                    true,
		"cota":                  cota,
		"processos_monitorados": actions.ParseProcessosMonitorados(cliente.RelatorioProcessosMonitorados),
	})
}
