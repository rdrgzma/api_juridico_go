package relatorios

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
)

type gerarPortalInput struct {
	Titulo             string `json:"titulo"`
	NumerosTexto       string `json:"numeros_texto"`
	OABUF              string `json:"oab_uf"`
	OABNumero          string `json:"oab_numero"`
	Modo               string `json:"modo"`
	IncluirPublicacoes bool   `json:"incluir_publicacoes"`
	IncluirCalculos    bool   `json:"incluir_calculos"`
}

type configPortalInput struct {
	Periodicidade      string `json:"periodicidade"`
	Horario            string `json:"horario"`
	ProcessosTexto     string `json:"processos_texto"`
}

func resolveRelatoriosAccess(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}
	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}
	if !cliente.RelatoriosHabilitados {
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return cliente, nil
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveRelatoriosAccess(r)
	if fail != nil {
		return fail
	}

	cota, err := actions.ObterCotaRelatoriosMes(r, cliente)
	if err != nil {
		return web.Fail(err)
	}

	lista, err := model.Query[models.RelatorioProcesso]().
		WhereEq("cliente_id", cliente.ID).
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type relatorioItemView struct {
		models.RelatorioProcesso
		GeradoEmFormatado string `json:"gerado_em_formatado"`
	}
	views := make([]relatorioItemView, 0, len(lista))
	for _, item := range lista {
		views = append(views, relatorioItemView{
			RelatorioProcesso: item,
			GeradoEmFormatado: actions.FormatarDataHoraAdmin(r, item.GeradoEm),
		})
	}

	type processoOptRelatorio struct {
		ID           int64  `json:"id" db:"id"`
		NumeroCNJ    string `json:"numero_cnj" db:"numero_cnj"`
		Titulo       string `json:"titulo" db:"titulo"`
		Tribunal     string `json:"tribunal" db:"tribunal"`
		TotalCalculo int64  `json:"total_calculos" db:"total_calculos"`
	}
	processosCarteira, _ := db.Select[processoOptRelatorio](r, `
		SELECT pj.id, pj.numero_cnj, pj.titulo, pj.tribunal,
		       (SELECT COUNT(*) FROM calculos_salvos cs WHERE cs.cliente_id = pj.cliente_id AND (cs.processo_juridico_id = pj.id OR (cs.processo_juridico_id IS NULL AND cs.numero_processo = pj.numero_cnj))) AS total_calculos
		FROM processos_juridicos pj
		WHERE pj.cliente_id = ?
		ORDER BY pj.id DESC
		LIMIT 200
	`, cliente.ID)

	return inertia.Render("Portal/Relatorios", inertia.Props{
		"cliente":              cliente,
		"cota":                 cota,
		"processosMonitorados": actions.ParseProcessosMonitorados(cliente.RelatorioProcessosMonitorados),
		"relatorios":           views,
		"processosCarteira":    processosCarteira,
		"prefillCNJ":           strings.TrimSpace(r.URL.Query().Get("cnj")),
	})
}

func Store(r *web.Request) *web.Response {
	cliente, fail := resolveRelatoriosAccess(r)
	if fail != nil {
		return fail
	}

	var input gerarPortalInput
	_ = r.BindInto(&input)

	numeros := strings.FieldsFunc(input.NumerosTexto, func(ch rune) bool {
		return ch == '\n' || ch == '\r' || ch == ',' || ch == ';'
	})
	incluirPubs := input.IncluirPublicacoes
	incluirCalcs := input.IncluirCalculos

	user := models.CurrentUser(r)
	autorNome, autorEmail := "", ""
	if user != nil {
		autorNome = user.Name
		autorEmail = user.Email
	}

	record, _, err := actions.GerarRelatorioProcessos(r, cliente, actions.GerarRelatorioInput{
		Titulo:              input.Titulo,
		Numeros:             numeros,
		OABUF:               input.OABUF,
		OABNumero:           input.OABNumero,
		Modo:                input.Modo,
		IncluirPublicacoes:  &incluirPubs,
		IncluirCalculos:     &incluirCalcs,
		Origem:              "web",
		Periodicidade:       string(models.PeriodicidadeSobDemanda),
		GeradoPorNome:       autorNome,
		GeradoPorEmail:      autorEmail,
		EscritorioNome:      cliente.WhitelabelNome,
		EscritorioCabecalho: cliente.WhitelabelCabecalho,
	})
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrRelatoriosDesabilitados):
			r.Session().Flash("erro", "Relatórios de processos não estão habilitados no seu plano atual. Solicite ao administrador o upgrade do plano.")
		case errors.Is(err, actions.ErrLimiteRelatoriosAtingido):
			r.Session().Flash("erro", fmt.Sprintf("Você atingiu o limite mensal de %d relatório(s) do seu plano.", cliente.LimiteRelatoriosMes))
		default:
			r.Session().Flash("erro", err.Error())
		}
		return web.RedirectRoute("portal.relatorios.index")
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"relatorio_gerado",
		fmt.Sprintf("relatorio:%s", record.UUID[:8]),
		fmt.Sprintf("Relatório '%s' gerado com %d processo(s)", record.Titulo, record.TotalProcessos),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Relatório '%s' gerado com sucesso (%d processo(s)).", record.Titulo, record.TotalProcessos))
	return web.RedirectRoute("portal.relatorios.index")
}

func UpdateConfig(r *web.Request) *web.Response {
	cliente, fail := resolveRelatoriosAccess(r)
	if fail != nil {
		return fail
	}

	var input configPortalInput
	_ = r.BindInto(&input)

	cliente.RelatorioPeriodicidade = models.NormalizarPeriodicidade(strings.ToLower(strings.TrimSpace(input.Periodicidade)))
	if h := strings.TrimSpace(input.Horario); h != "" && len(h) <= 10 {
		cliente.RelatorioHorario = h
	}

	lista := strings.FieldsFunc(input.ProcessosTexto, func(ch rune) bool {
		return ch == '\n' || ch == '\r' || ch == ',' || ch == ';'
	})
	cliente.RelatorioProcessosMonitorados = actions.SerializeProcessosMonitorados(lista)

	if err := model.Save(r, &cliente); err != nil {
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"relatorio_config_atualizada",
		fmt.Sprintf("cliente:%d", cliente.ID),
		fmt.Sprintf("Periodicidade de relatórios atualizada para '%s' às %s", cliente.RelatorioPeriodicidade, cliente.RelatorioHorario),
		r.IP(),
	)

	r.Session().Flash("toast", "Configuração de periodicidade e processos monitorados salva com sucesso.")
	return web.RedirectRoute("portal.relatorios.index")
}

func ShowJSON(r *web.Request) *web.Response {
	cliente, fail := resolveRelatoriosAccess(r)
	if fail != nil {
		return fail
	}

	record, err := model.Query[models.RelatorioProcesso]().
		WhereEq("uuid", strings.TrimSpace(r.PathValue("uuid"))).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	snap, err := actions.ParseRelatorioSnapshot(record)
	if err != nil {
		return web.Fail(err)
	}
	snap.GeradoEmFormatado = actions.FormatarDataHoraAdmin(r, record.GeradoEm)
	if snap.EscritorioNome == "" {
		if strings.TrimSpace(cliente.WhitelabelNome) != "" {
			snap.EscritorioNome = cliente.WhitelabelNome
		} else if strings.TrimSpace(cliente.Empresa) != "" {
			snap.EscritorioNome = cliente.Empresa
		} else {
			snap.EscritorioNome = cliente.Nome
		}
	}
	if snap.EscritorioCabecalho == "" && strings.TrimSpace(cliente.WhitelabelCabecalho) != "" {
		snap.EscritorioCabecalho = cliente.WhitelabelCabecalho
	}
	if snap.GeradoPorNome == "" || snap.GeradoPorEmail == "" {
		if user := models.CurrentUser(r); user != nil {
			if snap.GeradoPorNome == "" {
				snap.GeradoPorNome = user.Name
			}
			if snap.GeradoPorEmail == "" {
				snap.GeradoPorEmail = user.Email
			}
		}
	}

	return web.JSON(map[string]any{
		"ok":        true,
		"uuid":      record.UUID,
		"relatorio": snap,
	})
}

func ExportPDF(r *web.Request) *web.Response {
	cliente, fail := resolveRelatoriosAccess(r)
	if fail != nil {
		return fail
	}

	record, err := model.Query[models.RelatorioProcesso]().
		WhereEq("uuid", strings.TrimSpace(r.PathValue("uuid"))).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	snap, err := actions.ParseRelatorioSnapshot(record)
	if err != nil {
		return web.Fail(err)
	}
	snap.GeradoEmFormatado = actions.FormatarDataHoraAdmin(r, record.GeradoEm)
	if snap.EscritorioNome == "" {
		if strings.TrimSpace(cliente.WhitelabelNome) != "" {
			snap.EscritorioNome = cliente.WhitelabelNome
		} else if strings.TrimSpace(cliente.Empresa) != "" {
			snap.EscritorioNome = cliente.Empresa
		} else {
			snap.EscritorioNome = cliente.Nome
		}
	}
	if snap.EscritorioCabecalho == "" && strings.TrimSpace(cliente.WhitelabelCabecalho) != "" {
		snap.EscritorioCabecalho = cliente.WhitelabelCabecalho
	}
	if snap.GeradoPorNome == "" || snap.GeradoPorEmail == "" {
		if user := models.CurrentUser(r); user != nil {
			if snap.GeradoPorNome == "" {
				snap.GeradoPorNome = user.Name
			}
			if snap.GeradoPorEmail == "" {
				snap.GeradoPorEmail = user.Email
			}
		}
	}

	pdfBytes := actions.RenderRelatorioPDF(r, record, snap)
	filename := fmt.Sprintf("relatorio-processos-%s.pdf", record.UUID[:8])

	return web.Attachment(filename, bytes.NewReader(pdfBytes)).
		WithHeader("Content-Type", "application/pdf")
}

func Destroy(r *web.Request) *web.Response {
	cliente, fail := resolveRelatoriosAccess(r)
	if fail != nil {
		return fail
	}

	record, err := model.Query[models.RelatorioProcesso]().
		WhereEq("uuid", strings.TrimSpace(r.PathValue("uuid"))).
		WhereEq("cliente_id", cliente.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if err := model.Delete(r, &record); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Relatório removido do histórico.")
	return web.RedirectRoute("portal.relatorios.index")
}
