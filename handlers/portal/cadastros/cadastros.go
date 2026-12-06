package cadastros

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/juridico/cnj"
	"app/models"
	"app/services"
)

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func resolveCadastrosAccess(r *web.Request) (*models.User, models.Cliente, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Cliente{}, web.Abort(http.StatusUnauthorized)
	}
	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return nil, models.Cliente{}, fail
	}
	if !cli.CadastrosJuridicosHabilitado && !user.IsAdmin() {
		return nil, models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return user, cli, nil
}

// ---------- CLIENTES DO ESCRITÓRIO ----------

type clienteAdvRow struct {
	ID              int64  `json:"id" db:"id"`
	ClienteID       int64  `json:"cliente_id" db:"cliente_id"`
	Nome            string `json:"nome" db:"nome"`
	CpfCnpj         string `json:"cpf_cnpj" db:"cpf_cnpj"`
	CpfCnpjLimpo    string `json:"cpf_cnpj_limpo" db:"cpf_cnpj_limpo"`
	TipoPessoa      string `json:"tipo_pessoa" db:"tipo_pessoa"`
	Email           string `json:"email" db:"email"`
	Telefone        string `json:"telefone" db:"telefone"`
	Observacoes     string `json:"observacoes" db:"observacoes"`
	Ativo           bool   `json:"ativo" db:"ativo"`
	TotalProcessos  int64  `json:"total_processos" db:"total_processos"`
}

type clienteAdvInput struct {
	Nome        string `json:"nome"`
	CpfCnpj     string `json:"cpf_cnpj"`
	TipoPessoa  string `json:"tipo_pessoa"`
	Email       string `json:"email"`
	Telefone    string `json:"telefone"`
	Observacoes string `json:"observacoes"`
	Ativo       bool   `json:"ativo"`
}

func ClientesIndex(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	rows, err := db.Select[clienteAdvRow](r, `
		SELECT ca.id, ca.cliente_id, ca.nome, ca.cpf_cnpj, ca.cpf_cnpj_limpo,
		       ca.tipo_pessoa, ca.email, ca.telefone, ca.observacoes, ca.ativo,
		       (SELECT COUNT(*) FROM processos_juridicos pj WHERE pj.cliente_advogado_id = ca.id) AS total_processos
		FROM clientes_advogado ca
		WHERE ca.cliente_id = ?
		ORDER BY ca.id DESC
	`, cli.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/ClientesAdv", inertia.Props{
		"clientesAdv": rows,
	})
}

func ClientesStore(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[clienteAdvInput]()
	if err != nil {
		return web.Fail(err)
	}

	nome := strings.TrimSpace(input.Nome)
	if nome == "" {
		r.Session().Flash("erro", "O nome do cliente do escritório é obrigatório.")
		return web.RedirectRoute("portal.clientes_adv.index")
	}

	docRaw := strings.TrimSpace(input.CpfCnpj)
	docLimpo := onlyDigits(docRaw)
	tipo := strings.ToUpper(strings.TrimSpace(input.TipoPessoa))
	if tipo != "PJ" && tipo != "PF" {
		if len(docLimpo) > 11 {
			tipo = "PJ"
		} else {
			tipo = "PF"
		}
	}

	reg := models.ClienteAdvogado{
		ClienteID:    cli.ID,
		Nome:         nome,
		CpfCnpj:      docRaw,
		CpfCnpjLimpo: docLimpo,
		TipoPessoa:   tipo,
		Email:        strings.TrimSpace(input.Email),
		Telefone:     strings.TrimSpace(input.Telefone),
		Observacoes:  strings.TrimSpace(input.Observacoes),
		Ativo:        true,
	}
	if err := model.Create(r, &reg); err != nil {
		return web.Fail(err)
	}

	// Vincula automaticamente processos já cadastrados com este CPF/CNPJ
	var vinculados int64
	if docLimpo != "" {
		res, err := db.Exec(r, `
			UPDATE processos_juridicos
			SET cliente_advogado_id = ?
			WHERE cliente_id = ? AND (cliente_advogado_id IS NULL OR cliente_advogado_id = 0)
			  AND REPLACE(REPLACE(REPLACE(REPLACE(cpf_cnpj_vinculado, '.', ''), '-', ''), '/', ''), ' ', '') = ?
		`, reg.ID, cli.ID, docLimpo)
		if err == nil {
			vinculados, _ = res.RowsAffected()
		}
	}

	msg := fmt.Sprintf("Cliente '%s' cadastrado com sucesso.", reg.Nome)
	if vinculados > 0 {
		msg = fmt.Sprintf("Cliente '%s' cadastrado e vinculado automaticamente a %d processo(s) pelo CPF/CNPJ.", reg.Nome, vinculados)
	}
	r.Session().Flash("toast", msg)
	return web.RedirectRoute("portal.clientes_adv.index")
}

func ClientesUpdate(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("clienteAdv")
	if err != nil {
		return web.Fail(err)
	}

	reg, err := model.Query[models.ClienteAdvogado]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Bind[clienteAdvInput]()
	if err != nil {
		return web.Fail(err)
	}

	if n := strings.TrimSpace(input.Nome); n != "" {
		reg.Nome = n
	}
	reg.CpfCnpj = strings.TrimSpace(input.CpfCnpj)
	reg.CpfCnpjLimpo = onlyDigits(reg.CpfCnpj)
	tipo := strings.ToUpper(strings.TrimSpace(input.TipoPessoa))
	if tipo == "PF" || tipo == "PJ" {
		reg.TipoPessoa = tipo
	}
	reg.Email = strings.TrimSpace(input.Email)
	reg.Telefone = strings.TrimSpace(input.Telefone)
	reg.Observacoes = strings.TrimSpace(input.Observacoes)
	reg.Ativo = input.Ativo

	if err := model.Save(r, &reg); err != nil {
		return web.Fail(err)
	}

	if reg.CpfCnpjLimpo != "" {
		_, _ = db.Exec(r, `
			UPDATE processos_juridicos
			SET cliente_advogado_id = ?
			WHERE cliente_id = ? AND (cliente_advogado_id IS NULL OR cliente_advogado_id = 0)
			  AND REPLACE(REPLACE(REPLACE(REPLACE(cpf_cnpj_vinculado, '.', ''), '-', ''), '/', ''), ' ', '') = ?
		`, reg.ID, cli.ID, reg.CpfCnpjLimpo)
	}

	r.Session().Flash("toast", "Dados do cliente atualizados.")
	return web.RedirectRoute("portal.clientes_adv.index")
}

func ClientesDestroy(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("clienteAdv")
	if err != nil {
		return web.Fail(err)
	}

	reg, err := model.Query[models.ClienteAdvogado]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &reg); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Cliente removido do cadastro.")
	return web.RedirectRoute("portal.clientes_adv.index")
}

// ---------- CARTEIRA DE PROCESSOS, MOVIMENTAÇÕES E COMENTÁRIOS ----------

type processoRow struct {
	ID                   int64      `json:"id" db:"id"`
	ClienteID            int64      `json:"cliente_id" db:"cliente_id"`
	ClienteAdvogadoID    *int64     `json:"cliente_advogado_id" db:"cliente_advogado_id"`
	ClienteAdvNome       string     `json:"cliente_adv_nome" db:"cliente_adv_nome"`
	ClienteAdvDoc        string     `json:"cliente_adv_doc" db:"cliente_adv_doc"`
	CpfCnpjVinculado     string     `json:"cpf_cnpj_vinculado" db:"cpf_cnpj_vinculado"`
	NumeroCNJ            string     `json:"numero_cnj" db:"numero_cnj"`
	Tribunal             string     `json:"tribunal" db:"tribunal"`
	Titulo               string     `json:"titulo" db:"titulo"`
	Fase                 string     `json:"fase" db:"fase"`
	ValorCausaCentavos   int64      `json:"valor_causa_centavos" db:"valor_causa_centavos"`
	Observacoes          string     `json:"observacoes" db:"observacoes"`
	UltimoSincronizadoEm *time.Time `json:"ultimo_sincronizado_em" db:"ultimo_sincronizado_em"`
	TotalMovimentacoes   int64      `json:"total_movimentacoes" db:"total_movimentacoes"`
	TotalComentarios     int64      `json:"total_comentarios" db:"total_comentarios"`
}

type processoInput struct {
	NumeroCNJ          string `json:"numero_cnj"`
	Tribunal           string `json:"tribunal"`
	Titulo             string `json:"titulo"`
	Fase               string `json:"fase"`
	ClienteAdvogadoID  *int64 `json:"cliente_advogado_id"`
	CpfCnpjVinculado   string `json:"cpf_cnpj_vinculado"`
	ValorCausaCentavos int64  `json:"valor_causa_centavos"`
	Observacoes        string `json:"observacoes"`
	SincronizarAgora   bool   `json:"sincronizar_agora"`
}

func resolveClientePorDocOuID(r *web.Request, cliID int64, explicitID *int64, docRaw string) (*int64, string) {
	if explicitID != nil && *explicitID > 0 {
		if ca, err := model.Query[models.ClienteAdvogado]().
			WhereEq("id", *explicitID).
			WhereEq("cliente_id", cliID).
			First(r); err == nil {
			doc := strings.TrimSpace(docRaw)
			if doc == "" {
				doc = ca.CpfCnpj
			}
			return &ca.ID, doc
		}
	}
	limpo := onlyDigits(docRaw)
	if limpo != "" {
		if ca, err := model.Query[models.ClienteAdvogado]().
			WhereEq("cliente_id", cliID).
			WhereEq("cpf_cnpj_limpo", limpo).
			First(r); err == nil {
			return &ca.ID, strings.TrimSpace(docRaw)
		}
	}
	return nil, strings.TrimSpace(docRaw)
}

func ProcessosIndex(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	rows, err := db.Select[processoRow](r, `
		SELECT pj.id, pj.cliente_id, pj.cliente_advogado_id,
		       COALESCE(ca.nome, '') AS cliente_adv_nome,
		       COALESCE(ca.cpf_cnpj, '') AS cliente_adv_doc,
		       pj.cpf_cnpj_vinculado, pj.numero_cnj, pj.tribunal, pj.titulo, pj.fase,
		       pj.valor_causa_centavos, pj.observacoes, pj.ultimo_sincronizado_em,
		       (SELECT COUNT(*) FROM processo_movimentacoes pm WHERE pm.processo_juridico_id = pj.id) AS total_movimentacoes,
		       (SELECT COUNT(*) FROM processo_comentarios pc WHERE pc.processo_juridico_id = pj.id) AS total_comentarios
		FROM processos_juridicos pj
		LEFT JOIN clientes_advogado ca ON ca.id = pj.cliente_advogado_id
		WHERE pj.cliente_id = ?
		ORDER BY pj.id DESC
	`, cli.ID)
	if err != nil {
		return web.Fail(err)
	}

	clientesOpts, _ := db.Select[struct {
		ID      int64  `json:"id" db:"id"`
		Nome    string `json:"nome" db:"nome"`
		CpfCnpj string `json:"cpf_cnpj" db:"cpf_cnpj"`
	}](r, `SELECT id, nome, cpf_cnpj FROM clientes_advogado WHERE cliente_id = ? AND ativo = 1 ORDER BY nome ASC`, cli.ID)

	return inertia.Render("Portal/Processos", inertia.Props{
		"processos":    rows,
		"clientesOpts": clientesOpts,
	})
}

func ProcessosStore(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[processoInput]()
	if err != nil {
		return web.Fail(err)
	}

	num := strings.TrimSpace(input.NumeroCNJ)
	if num == "" {
		r.Session().Flash("erro", "Informe o número do processo.")
		return web.RedirectRoute("portal.processos.index")
	}

	tribunal := strings.TrimSpace(input.Tribunal)
	if parsed := cnj.Parse(num); parsed.Valido {
		num = parsed.Formatado
		if tribunal == "" {
			tribunal = parsed.Tribunal
		}
	}

	clienteAdvID, docVinc := resolveClientePorDocOuID(r, cli.ID, input.ClienteAdvogadoID, input.CpfCnpjVinculado)

	fase := strings.ToLower(strings.TrimSpace(input.Fase))
	switch fase {
	case "conhecimento", "recursal", "execucao", "arquivado", "outro":
	default:
		fase = "conhecimento"
	}

	proc := models.ProcessoJuridico{
		ClienteID:          cli.ID,
		ClienteAdvogadoID:  clienteAdvID,
		CpfCnpjVinculado:   docVinc,
		NumeroCNJ:          num,
		Tribunal:           tribunal,
		Titulo:             strings.TrimSpace(input.Titulo),
		Fase:               fase,
		ValorCausaCentavos: max(int64(0), input.ValorCausaCentavos),
		Observacoes:        strings.TrimSpace(input.Observacoes),
	}
	if err := model.Create(r, &proc); err != nil {
		return web.Fail(err)
	}

	if input.SincronizarAgora {
		novas, tempoMs, _ := sincronizarProcessoInterno(r, &proc)
		r.Session().Flash("toast", fmt.Sprintf("Processo cadastrado e sincronizado em %d ms (%d movimentação(ões) importada(s)).", tempoMs, novas))
		return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
	}

	msg := fmt.Sprintf("Processo %s cadastrado na carteira.", proc.NumeroCNJ)
	if clienteAdvID != nil {
		msg = fmt.Sprintf("Processo %s cadastrado e vinculado ao cliente com sucesso.", proc.NumeroCNJ)
	}
	r.Session().Flash("toast", msg)
	return web.RedirectRoute("portal.processos.index")
}

func ProcessosShow(r *web.Request) *web.Response {
	user, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("processo")
	if err != nil {
		return web.Fail(err)
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	var clienteVinculado *models.ClienteAdvogado
	if proc.ClienteAdvogadoID != nil {
		if ca, err := model.Find[models.ClienteAdvogado](r, *proc.ClienteAdvogadoID); err == nil {
			clienteVinculado = &ca
		}
	}

	movs, _ := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		OrderByDesc("data_movimento").
		OrderByDesc("id").
		Get(r)

	comentarios, _ := model.Query[models.ProcessoComentario]().
		WhereEq("processo_juridico_id", proc.ID).
		OrderByDesc("id").
		Get(r)

	clientesOpts, _ := db.Select[struct {
		ID      int64  `json:"id" db:"id"`
		Nome    string `json:"nome" db:"nome"`
		CpfCnpj string `json:"cpf_cnpj" db:"cpf_cnpj"`
	}](r, `SELECT id, nome, cpf_cnpj FROM clientes_advogado WHERE cliente_id = ? AND ativo = 1 ORDER BY nome ASC`, cli.ID)

	return inertia.Render("Portal/ProcessoDetalhe", inertia.Props{
		"processo":         proc,
		"clienteVinculado": clienteVinculado,
		"movimentacoes":    movs,
		"comentarios":      comentarios,
		"clientesOpts":     clientesOpts,
		"permiteAgenda":    cli.AgendaHabilitada || user.IsAdmin(),
	})
}

func ProcessosUpdate(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("processo")
	if err != nil {
		return web.Fail(err)
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Bind[processoInput]()
	if err != nil {
		return web.Fail(err)
	}

	if num := strings.TrimSpace(input.NumeroCNJ); num != "" {
		if parsed := cnj.Parse(num); parsed.Valido {
			proc.NumeroCNJ = parsed.Formatado
		} else {
			proc.NumeroCNJ = num
		}
	}
	if t := strings.TrimSpace(input.Tribunal); t != "" {
		proc.Tribunal = t
	}
	proc.Titulo = strings.TrimSpace(input.Titulo)
	if f := strings.ToLower(strings.TrimSpace(input.Fase)); f != "" {
		proc.Fase = f
	}
	proc.ValorCausaCentavos = max(int64(0), input.ValorCausaCentavos)
	proc.Observacoes = strings.TrimSpace(input.Observacoes)

	clienteAdvID, docVinc := resolveClientePorDocOuID(r, cli.ID, input.ClienteAdvogadoID, input.CpfCnpjVinculado)
	proc.ClienteAdvogadoID = clienteAdvID
	proc.CpfCnpjVinculado = docVinc

	if err := model.Save(r, &proc); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Processo atualizado e vínculo salvo.")
	if strings.Contains(r.Request.Header.Get("Referer"), fmt.Sprintf("/portal/processos/%d", proc.ID)) {
		return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
	}
	return web.RedirectRoute("portal.processos.index")
}

func ProcessosDestroy(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("processo")
	if err != nil {
		return web.Fail(err)
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &proc); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Processo removido da carteira.")
	return web.RedirectRoute("portal.processos.index")
}

func SincronizarMovimentacoes(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("processo")
	if err != nil {
		return web.Fail(err)
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	novas, tempoMs, avisos := sincronizarProcessoInterno(r, &proc)
	msg := fmt.Sprintf("Sincronização concluída em %d ms · %d nova(s) movimentação(ões) salva(s).", tempoMs, novas)
	if len(avisos) > 0 {
		msg += " " + strings.Join(avisos, " ")
	}
	r.Session().Flash("toast", msg)
	return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
}

func sincronizarProcessoInterno(r *web.Request, proc *models.ProcessoJuridico) (int, int64, []string) {
	inicio := time.Now()
	svcs := services.From(r)
	if svcs == nil || svcs.Orquestrador == nil {
		return 0, 0, []string{"Orquestrador indisponível."}
	}

	apiProc, avisos, err := svcs.Orquestrador.ConsultarProcessoDetalhado(r, proc.NumeroCNJ, true, "completo")
	elapsed := time.Since(inicio).Milliseconds()
	if err != nil || apiProc == nil {
		return 0, elapsed, avisos
	}

	if proc.Titulo == "" && apiProc.Titulo != "" {
		proc.Titulo = apiProc.Titulo
	}
	if proc.Tribunal == "" && apiProc.Tribunal != "" {
		proc.Tribunal = apiProc.Tribunal
	}
	if proc.ValorCausaCentavos == 0 && apiProc.ValorCausa != nil && *apiProc.ValorCausa > 0 {
		proc.ValorCausaCentavos = int64(*apiProc.ValorCausa * 100)
	}

	now := time.Now().UTC()
	proc.UltimoSincronizadoEm = &now
	_ = model.Save(r, proc)

	existentes, _ := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		Get(r)

	jaExiste := make(map[string]bool, len(existentes)*2)
	for _, ex := range existentes {
		if ex.IDExterno != "" {
			jaExiste["id:"+ex.IDExterno] = true
		}
		jaExiste["k:"+ex.DataFormatada+"|"+strings.ToLower(strings.TrimSpace(ex.Descricao))] = true
	}

	novas := 0
	for _, m := range apiProc.Movimentacoes {
		k1 := ""
		if m.IDExterno != "" {
			k1 = "id:" + m.IDExterno
			if jaExiste[k1] {
				continue
			}
		}
		k2 := "k:" + m.DataFormatada + "|" + strings.ToLower(strings.TrimSpace(m.Descricao))
		if jaExiste[k2] {
			continue
		}

		var dtPtr *time.Time
		if !m.Data.IsZero() {
			tCopy := m.Data
			dtPtr = &tCopy
		}
		desc := strings.TrimSpace(m.Descricao)
		if len(desc) > 250 {
			desc = desc[:250]
		}
		mov := models.ProcessoMovimentacao{
			ProcessoJuridicoID: proc.ID,
			ClienteID:          proc.ClienteID,
			DataMovimento:      dtPtr,
			DataFormatada:      m.DataFormatada,
			Tipo:               m.Tipo,
			Descricao:          desc,
			Complemento:        m.Complemento,
			Orgao:              m.Orgao,
			Fonte:              m.Fonte,
			IDExterno:          m.IDExterno,
		}
		if err := model.Create(r, &mov); err == nil {
			novas++
			if k1 != "" {
				jaExiste[k1] = true
			}
			jaExiste[k2] = true
		}
	}

	return novas, elapsed, avisos
}

type movimentacaoInput struct {
	DataFormatada string `json:"data_formatada"`
	Tipo          string `json:"tipo"`
	Descricao     string `json:"descricao"`
	Complemento   string `json:"complemento"`
	Orgao         string `json:"orgao"`
}

func StoreMovimentacao(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("processo")
	if err != nil {
		return web.Fail(err)
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Bind[movimentacaoInput]()
	if err != nil || strings.TrimSpace(input.Descricao) == "" {
		r.Session().Flash("erro", "Informe a descrição da movimentação.")
		return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
	}

	now := time.Now().UTC()
	df := strings.TrimSpace(input.DataFormatada)
	if df == "" {
		df = now.Format("02/01/2006")
	} else if t, pErr := time.Parse("2006-01-02", df); pErr == nil {
		now = t
		df = t.Format("02/01/2006")
	}

	mov := models.ProcessoMovimentacao{
		ProcessoJuridicoID: proc.ID,
		ClienteID:          cli.ID,
		DataMovimento:      &now,
		DataFormatada:      df,
		Tipo:               strings.TrimSpace(input.Tipo),
		Descricao:          strings.TrimSpace(input.Descricao),
		Complemento:        strings.TrimSpace(input.Complemento),
		Orgao:              strings.TrimSpace(input.Orgao),
		Fonte:              "manual",
	}
	if mov.Tipo == "" {
		mov.Tipo = "andamento"
	}
	if err := model.Create(r, &mov); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Movimentação adicionada ao histórico do processo.")
	return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
}

type comentarioInput struct {
	MovimentacaoID *int64 `json:"movimentacao_id"`
	Comentario     string `json:"comentario"`
}

func StoreComentario(r *web.Request) *web.Response {
	user, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("processo")
	if err != nil {
		return web.Fail(err)
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Bind[comentarioInput]()
	if err != nil || strings.TrimSpace(input.Comentario) == "" {
		r.Session().Flash("erro", "Escreva o comentário antes de enviar.")
		return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
	}

	var movID *int64
	if input.MovimentacaoID != nil && *input.MovimentacaoID > 0 {
		movID = input.MovimentacaoID
	}

	com := models.ProcessoComentario{
		ProcessoJuridicoID: proc.ID,
		ClienteID:          cli.ID,
		MovimentacaoID:     movID,
		UserID:             user.ID,
		AutorNome:          user.Name,
		AutorEmail:         user.Email,
		Comentario:         strings.TrimSpace(input.Comentario),
	}
	if err := model.Create(r, &com); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Comentário registrado no processo.")
	return web.RedirectRoute("portal.processos.show", map[string]any{"processo": proc.ID})
}

func DestroyComentario(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("comentario")
	if err != nil {
		return web.Fail(err)
	}

	com, err := model.Query[models.ProcessoComentario]().
		WhereEq("id", id).
		WhereEq("cliente_id", cli.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	procID := com.ProcessoJuridicoID
	if err := model.Delete(r, &com); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Comentário removido.")
	return web.RedirectRoute("portal.processos.show", map[string]any{"processo": procID})
}
