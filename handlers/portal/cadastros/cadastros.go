package cadastros

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"golang.org/x/text/unicode/norm"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/juridico/cnj"
	"app/juridico/domain"
	"app/juridico/orquestrador"
	"app/models"
	"app/services"
)

var (
	reCPF     = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b`)
	reCNPJ    = regexp.MustCompile(`\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}\b`)
	rePJSufix = regexp.MustCompile(`(?i)\b(LTDA|S/?A|S\.A\.|EIRELI|ME|EPP|SLU|BANCO|CAIXA|MUNICIPIO|ESTADO|UNIAO|FAZENDA|INSS|INSTITUTO|FUNDACAO|CONDOMINIO|ASSOCIACAO|COOPERATIVA|COMERCIO|INDUSTRIA|SERVICOS|HOLDING|CONSTRUTORA)\b`)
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

func normalizeCompare(s string) string {
	t := norm.NFD.String(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	lastSpace := false
	for _, r := range t {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func inferirTipoPessoa(nome, docLimpo string) string {
	if len(docLimpo) >= 14 {
		return "PJ"
	}
	if len(docLimpo) == 11 {
		return "PF"
	}
	if rePJSufix.MatchString(nome) {
		return "PJ"
	}
	return "PF"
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

// ---------- CLIENTES DO ESCRITÓRIO (PF, PJ ou PF+PJ) ----------

type clienteAdvRow struct {
	ID             int64  `json:"id" db:"id"`
	ClienteID      int64  `json:"cliente_id" db:"cliente_id"`
	Nome           string `json:"nome" db:"nome"`
	RazaoSocial    string `json:"razao_social" db:"razao_social"`
	CpfCnpj        string `json:"cpf_cnpj" db:"cpf_cnpj"`
	CpfCnpjLimpo   string `json:"cpf_cnpj_limpo" db:"cpf_cnpj_limpo"`
	CPF            string `json:"cpf" db:"cpf"`
	CPFLimpo       string `json:"cpf_limpo" db:"cpf_limpo"`
	CNPJ           string `json:"cnpj" db:"cnpj"`
	CNPJLimpo      string `json:"cnpj_limpo" db:"cnpj_limpo"`
	TipoPessoa     string `json:"tipo_pessoa" db:"tipo_pessoa"`
	Email          string `json:"email" db:"email"`
	Telefone       string `json:"telefone" db:"telefone"`
	Observacoes    string `json:"observacoes" db:"observacoes"`
	Ativo          bool   `json:"ativo" db:"ativo"`
	TotalProcessos int64  `json:"total_processos" db:"total_processos"`
}

type clienteAdvInput struct {
	Nome        string `json:"nome"`
	RazaoSocial string `json:"razao_social"`
	CPF         string `json:"cpf"`
	CNPJ        string `json:"cnpj"`
	CpfCnpj     string `json:"cpf_cnpj"`
	TipoPessoa  string `json:"tipo_pessoa"`
	Email       string `json:"email"`
	Telefone    string `json:"telefone"`
	Observacoes string `json:"observacoes"`
	Ativo       bool   `json:"ativo"`
}

func normalizarDocsCliente(input clienteAdvInput) (cpf, cpfLimpo, cnpj, cnpjLimpo, legacy, legacyLimpo, tipo string) {
	cpf = strings.TrimSpace(input.CPF)
	cnpj = strings.TrimSpace(input.CNPJ)
	raw := strings.TrimSpace(input.CpfCnpj)

	if cpf == "" && cnpj == "" && raw != "" {
		d := onlyDigits(raw)
		if len(d) >= 14 {
			cnpj = raw
		} else if d != "" {
			cpf = raw
		}
	}

	cpfLimpo = onlyDigits(cpf)
	cnpjLimpo = onlyDigits(cnpj)

	switch {
	case cpf != "" && cnpj != "":
		legacy = cpf + " / " + cnpj
		legacyLimpo = cpfLimpo
	case cnpj != "":
		legacy = cnpj
		legacyLimpo = cnpjLimpo
	default:
		legacy = cpf
		legacyLimpo = cpfLimpo
	}

	reqTipo := strings.ToUpper(strings.TrimSpace(input.TipoPessoa))
	switch {
	case cpfLimpo != "" && cnpjLimpo != "":
		tipo = "AMBOS"
	case reqTipo == "AMBOS":
		tipo = "AMBOS"
	case reqTipo == "PJ" || (reqTipo == "" && cnpjLimpo != ""):
		tipo = "PJ"
	case reqTipo == "PF" || (reqTipo == "" && cpfLimpo != ""):
		tipo = "PF"
	default:
		tipo = inferirTipoPessoa(input.Nome, legacyLimpo)
	}
	return
}

func autoVincularProcessosDoCliente(r *web.Request, reg models.ClienteAdvogado) int64 {
	var total int64
	if reg.CPFLimpo != "" {
		res, err := db.Exec(r, `
			UPDATE processos_juridicos
			SET cliente_advogado_id = ?, vinculo_tipo = 'PF'
			WHERE cliente_id = ? AND (cliente_advogado_id IS NULL OR cliente_advogado_id = 0)
			  AND REPLACE(REPLACE(REPLACE(REPLACE(cpf_cnpj_vinculado, '.', ''), '-', ''), '/', ''), ' ', '') = ?
		`, reg.ID, reg.ClienteID, reg.CPFLimpo)
		if err == nil {
			n, _ := res.RowsAffected()
			total += n
		}
	}
	if reg.CNPJLimpo != "" {
		res, err := db.Exec(r, `
			UPDATE processos_juridicos
			SET cliente_advogado_id = ?, vinculo_tipo = 'PJ'
			WHERE cliente_id = ? AND (cliente_advogado_id IS NULL OR cliente_advogado_id = 0)
			  AND REPLACE(REPLACE(REPLACE(REPLACE(cpf_cnpj_vinculado, '.', ''), '-', ''), '/', ''), ' ', '') = ?
		`, reg.ID, reg.ClienteID, reg.CNPJLimpo)
		if err == nil {
			n, _ := res.RowsAffected()
			total += n
		}
	}
	return total
}

func ClientesIndex(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	rows, err := db.Select[clienteAdvRow](r, `
		SELECT ca.id, ca.cliente_id, ca.nome, ca.razao_social,
		       ca.cpf_cnpj, ca.cpf_cnpj_limpo, ca.cpf, ca.cpf_limpo, ca.cnpj, ca.cnpj_limpo,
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

	cpf, cpfLimpo, cnpj, cnpjLimpo, legacy, legacyLimpo, tipo := normalizarDocsCliente(input)

	reg := models.ClienteAdvogado{
		ClienteID:    cli.ID,
		Nome:         nome,
		RazaoSocial:  strings.TrimSpace(input.RazaoSocial),
		CPF:          cpf,
		CPFLimpo:     cpfLimpo,
		CNPJ:         cnpj,
		CNPJLimpo:    cnpjLimpo,
		CpfCnpj:      legacy,
		CpfCnpjLimpo: legacyLimpo,
		TipoPessoa:   tipo,
		Email:        strings.TrimSpace(input.Email),
		Telefone:     strings.TrimSpace(input.Telefone),
		Observacoes:  strings.TrimSpace(input.Observacoes),
		Ativo:        true,
	}
	if err := model.Create(r, &reg); err != nil {
		return web.Fail(err)
	}

	vinculados := autoVincularProcessosDoCliente(r, reg)
	msg := fmt.Sprintf("Cliente '%s' cadastrado com sucesso.", reg.Nome)
	if vinculados > 0 {
		msg = fmt.Sprintf("Cliente '%s' cadastrado e vinculado automaticamente a %d processo(s).", reg.Nome, vinculados)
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
	cpf, cpfLimpo, cnpj, cnpjLimpo, legacy, legacyLimpo, tipo := normalizarDocsCliente(input)
	reg.RazaoSocial = strings.TrimSpace(input.RazaoSocial)
	reg.CPF = cpf
	reg.CPFLimpo = cpfLimpo
	reg.CNPJ = cnpj
	reg.CNPJLimpo = cnpjLimpo
	reg.CpfCnpj = legacy
	reg.CpfCnpjLimpo = legacyLimpo
	reg.TipoPessoa = tipo
	reg.Email = strings.TrimSpace(input.Email)
	reg.Telefone = strings.TrimSpace(input.Telefone)
	reg.Observacoes = strings.TrimSpace(input.Observacoes)
	reg.Ativo = input.Ativo

	if err := model.Save(r, &reg); err != nil {
		return web.Fail(err)
	}

	autoVincularProcessosDoCliente(r, reg)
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

// ---------- PARTES DETECTADAS & AUTO-VÍNCULO ----------

type ParteDetectada struct {
	Nome                  string `json:"nome"`
	Polo                  string `json:"polo"` // ATIVO | PASSIVO | TERCEIRO
	TipoSugerido          string `json:"tipo_sugerido"`
	Documento             string `json:"documento,omitempty"`
	ClienteExistenteID    *int64 `json:"cliente_existente_id,omitempty"`
	ClienteExistenteNome  string `json:"cliente_existente_nome,omitempty"`
}

func extrairPartesDoProcesso(apiProc *domain.Processo) []ParteDetectada {
	if apiProc == nil {
		return nil
	}

	// Indexa possíveis CPFs/CNPJs próximos ao nome nas publicações
	var textosPub []string
	for _, pub := range apiProc.Publicacoes {
		if pub.Texto != "" {
			textosPub = append(textosPub, pub.Texto)
		}
	}
	textoUnico := strings.Join(textosPub, "\n")

	encontrarDoc := func(nome string) string {
		if textoUnico == "" || nome == "" {
			return ""
		}
		idx := strings.Index(strings.ToUpper(textoUnico), strings.ToUpper(nome))
		if idx < 0 {
			return ""
		}
		fim := idx + len(nome) + 120
		if fim > len(textoUnico) {
			fim = len(textoUnico)
		}
		trecho := textoUnico[idx:fim]
		if m := reCNPJ.FindString(trecho); m != "" {
			return m
		}
		if m := reCPF.FindString(trecho); m != "" {
			return m
		}
		return ""
	}

	seen := make(map[string]bool)
	var out []ParteDetectada
	addPolo := func(polo string, list []domain.Parte) {
		for _, pt := range list {
			nome := strings.TrimSpace(pt.Nome)
			if nome == "" {
				continue
			}
			key := polo + "|" + normalizeCompare(nome)
			if seen[key] {
				continue
			}
			seen[key] = true
			doc := encontrarDoc(nome)
			out = append(out, ParteDetectada{
				Nome:         nome,
				Polo:         polo,
				TipoSugerido: inferirTipoPessoa(nome, onlyDigits(doc)),
				Documento:    doc,
			})
		}
	}

	addPolo("ATIVO", apiProc.Polos.Ativo)
	addPolo("PASSIVO", apiProc.Polos.Passivo)
	addPolo("TERCEIRO", apiProc.Polos.Terceiros)
	return out
}

func associarClientesExistentesNasPartes(r *web.Request, cliID int64, partes []ParteDetectada) []ParteDetectada {
	clientes, err := model.Query[models.ClienteAdvogado]().WhereEq("cliente_id", cliID).Get(r)
	if err != nil || len(clientes) == 0 {
		return partes
	}
	for i := range partes {
		pDoc := onlyDigits(partes[i].Documento)
		pNorm := normalizeCompare(partes[i].Nome)
		for _, ca := range clientes {
			matchDoc := pDoc != "" && (pDoc == ca.CPFLimpo || pDoc == ca.CNPJLimpo || pDoc == ca.CpfCnpjLimpo)
			matchNome := pNorm != "" && (pNorm == normalizeCompare(ca.Nome) || (ca.RazaoSocial != "" && pNorm == normalizeCompare(ca.RazaoSocial)))
			if matchDoc || matchNome {
				idCopy := ca.ID
				partes[i].ClienteExistenteID = &idCopy
				partes[i].ClienteExistenteNome = ca.Nome
				break
			}
		}
	}
	return partes
}

// ---------- PREVIEW CNJ (AUTO-DETECÇÃO ANTES DE SALVAR) ----------

func PreverCNJ(r *web.Request) *web.Response {
	_, cli, fail := resolveCadastrosAccess(r)
	if fail != nil {
		return fail
	}

	var input struct {
		Numero string `json:"numero"`
	}
	if err := r.BindInto(&input); err != nil {
		return web.JSON(map[string]any{"ok": false, "erro": "Informe o número do processo."})
	}

	parsed := cnj.Parse(input.Numero)
	if !parsed.Valido {
		return web.JSON(map[string]any{"ok": false, "erro": "Número fora do padrão CNJ."})
	}

	inicio := time.Now()
	svcs := services.From(r)
	if svcs == nil || svcs.Orquestrador == nil {
		return web.JSON(map[string]any{"ok": false, "erro": "Orquestrador indisponível."})
	}

	apiProc, avisos, err := actions.ConsultarProcessoPriorizandoMNI(r, cli.ID, parsed.Formatado, true, "completo")
	elapsed := time.Since(inicio).Milliseconds()
	if err != nil || apiProc == nil {
		return web.JSON(map[string]any{
			"ok":         true,
			"encontrado": false,
			"numero_cnj": parsed.Formatado,
			"tribunal":   parsed.Tribunal,
			"tempo_ms":   elapsed,
			"avisos":     avisos,
			"partes":     []ParteDetectada{},
		})
	}

	partes := associarClientesExistentesNasPartes(r, cli.ID, extrairPartesDoProcesso(apiProc))
	var valorCentavos int64
	if apiProc.ValorCausa != nil && *apiProc.ValorCausa > 0 {
		valorCentavos = int64(*apiProc.ValorCausa * 100)
	}

	return web.JSON(map[string]any{
		"ok":                   true,
		"encontrado":           true,
		"numero_cnj":           apiProc.Numero,
		"tribunal":             apiProc.Tribunal,
		"titulo":               apiProc.Titulo,
		"valor_causa_centavos": valorCentavos,
		"partes":               partes,
		"total_movimentacoes":  len(apiProc.Movimentacoes),
		"tempo_ms":             elapsed,
		"avisos":               avisos,
	})
}

// ---------- CARTEIRA DE PROCESSOS ----------

type processoRow struct {
	ID                   int64      `json:"id" db:"id"`
	ClienteID            int64      `json:"cliente_id" db:"cliente_id"`
	ClienteAdvogadoID    *int64     `json:"cliente_advogado_id" db:"cliente_advogado_id"`
	ClienteAdvNome       string     `json:"cliente_adv_nome" db:"cliente_adv_nome"`
	ClienteAdvDoc        string     `json:"cliente_adv_doc" db:"cliente_adv_doc"`
	ClienteAdvTipo       string     `json:"cliente_adv_tipo" db:"cliente_adv_tipo"`
	CpfCnpjVinculado     string     `json:"cpf_cnpj_vinculado" db:"cpf_cnpj_vinculado"`
	VinculoTipo          string     `json:"vinculo_tipo" db:"vinculo_tipo"`
	PoloCliente          string     `json:"polo_cliente" db:"polo_cliente"`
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
	VinculoTipo        string `json:"vinculo_tipo"`
	PoloCliente        string `json:"polo_cliente"`
	ParteNomeAuto      string `json:"parte_nome_auto"`
	GerarClienteAuto   bool   `json:"gerar_cliente_auto"`
	ValorCausaCentavos int64  `json:"valor_causa_centavos"`
	Observacoes        string `json:"observacoes"`
	SincronizarAgora   bool   `json:"sincronizar_agora"`
}

type clienteOptRow struct {
	ID          int64  `json:"id" db:"id"`
	Nome        string `json:"nome" db:"nome"`
	RazaoSocial string `json:"razao_social" db:"razao_social"`
	CpfCnpj     string `json:"cpf_cnpj" db:"cpf_cnpj"`
	CPF         string `json:"cpf" db:"cpf"`
	CNPJ        string `json:"cnpj" db:"cnpj"`
	TipoPessoa  string `json:"tipo_pessoa" db:"tipo_pessoa"`
}

func resolveClientePorDocOuID(r *web.Request, cliID int64, explicitID *int64, docRaw, vinculoReq string) (*int64, string, string) {
	vinc := strings.ToUpper(strings.TrimSpace(vinculoReq))
	if vinc != "PF" && vinc != "PJ" {
		vinc = ""
	}

	if explicitID != nil && *explicitID > 0 {
		if ca, err := model.Query[models.ClienteAdvogado]().
			WhereEq("id", *explicitID).
			WhereEq("cliente_id", cliID).
			First(r); err == nil {
			if vinc == "" {
				if ca.TipoPessoa == "PJ" || (ca.CNPJ != "" && ca.CPF == "") {
					vinc = "PJ"
				} else {
					vinc = "PF"
				}
			}
			doc := strings.TrimSpace(docRaw)
			if doc == "" {
				if vinc == "PJ" && ca.CNPJ != "" {
					doc = ca.CNPJ
				} else if ca.CPF != "" {
					doc = ca.CPF
				} else {
					doc = ca.CpfCnpj
				}
			}
			return &ca.ID, doc, vinc
		}
	}

	limpo := onlyDigits(docRaw)
	if limpo != "" {
		if ca, err := db.SelectOne[models.ClienteAdvogado](r, `
			SELECT * FROM clientes_advogado
			WHERE cliente_id = ? AND (cpf_limpo = ? OR cnpj_limpo = ? OR cpf_cnpj_limpo = ?)
			LIMIT 1
		`, cliID, limpo, limpo, limpo); err == nil {
			if vinc == "" {
				if limpo == ca.CNPJLimpo || len(limpo) >= 14 {
					vinc = "PJ"
				} else {
					vinc = "PF"
				}
			}
			return &ca.ID, strings.TrimSpace(docRaw), vinc
		}
	}

	if vinc == "" {
		if len(limpo) >= 14 {
			vinc = "PJ"
		} else {
			vinc = "PF"
		}
	}
	return nil, strings.TrimSpace(docRaw), vinc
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
		       COALESCE(ca.tipo_pessoa, '') AS cliente_adv_tipo,
		       pj.cpf_cnpj_vinculado, pj.vinculo_tipo, pj.polo_cliente,
		       pj.numero_cnj, pj.tribunal, pj.titulo, pj.fase,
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

	clientesOpts, _ := db.Select[clienteOptRow](r, `
		SELECT id, nome, razao_social, cpf_cnpj, cpf, cnpj, tipo_pessoa
		FROM clientes_advogado
		WHERE cliente_id = ? AND ativo = 1
		ORDER BY nome ASC
	`, cli.ID)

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

	clienteAdvID, docVinc, vincTipo := resolveClientePorDocOuID(r, cli.ID, input.ClienteAdvogadoID, input.CpfCnpjVinculado, input.VinculoTipo)
	polo := normalizarPolo(input.PoloCliente)

	// Se o usuário escolheu diretamente uma parte detectada no preview antes de salvar e ainda não existe cliente, cria automaticamente
	if clienteAdvID == nil && strings.TrimSpace(input.ParteNomeAuto) != "" {
		novoCli, errCreate := encontrarOuCriarClienteDaParte(r, cli.ID, ParteDetectada{
			Nome:         strings.TrimSpace(input.ParteNomeAuto),
			Polo:         polo,
			Documento:    docVinc,
			TipoSugerido: vincTipo,
		})
		if errCreate == nil && novoCli != nil {
			clienteAdvID = &novoCli.ID
			if novoCli.TipoPessoa == "PJ" {
				vincTipo = "PJ"
			} else {
				vincTipo = "PF"
			}
		}
	}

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
		VinculoTipo:        vincTipo,
		PoloCliente:        polo,
		PartesJSON:         "[]",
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
	_, _ = db.Exec(r, `
		UPDATE calculos_salvos
		SET processo_juridico_id = ?
		WHERE cliente_id = ? AND numero_processo = ? AND processo_juridico_id IS NULL
	`, proc.ID, cli.ID, proc.NumeroCNJ)

	if input.SincronizarAgora {
		novas, tempoMs, autoMsg, _ := sincronizarProcessoInterno(r, &proc, input.GerarClienteAuto || clienteAdvID == nil, polo, "completo")
		msg := fmt.Sprintf("Processo cadastrado e sincronizado em %d ms (%d movimentação(ões)).", tempoMs, novas)
		if autoMsg != "" {
			msg += " " + autoMsg
		}
		r.Session().Flash("toast", msg)
		return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
	}

	msg := fmt.Sprintf("Processo %s cadastrado na carteira.", proc.NumeroCNJ)
	if clienteAdvID != nil {
		msg = fmt.Sprintf("Processo %s cadastrado e vinculado ao cliente (%s).", proc.NumeroCNJ, vincTipo)
	}
	r.Session().Flash("toast", msg)
	return web.RedirectRoute("portal.processos.index")
}

func normalizarPolo(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "ATIVO", "AUTOR", "REQUERENTE":
		return "ATIVO"
	case "PASSIVO", "REU", "RÉU", "REQUERIDO":
		return "PASSIVO"
	case "TERCEIRO", "INTERESSADO":
		return "TERCEIRO"
	default:
		return ""
	}
}

func encontrarOuCriarClienteDaParte(r *web.Request, cliID int64, parte ParteDetectada) (*models.ClienteAdvogado, error) {
	nome := strings.TrimSpace(parte.Nome)
	if nome == "" {
		return nil, fmt.Errorf("nome da parte vazio")
	}
	docLimpo := onlyDigits(parte.Documento)
	pNorm := normalizeCompare(nome)

	// 1. Procura cliente existente por documento ou nome
	existentes, _ := model.Query[models.ClienteAdvogado]().WhereEq("cliente_id", cliID).Get(r)
	for i := range existentes {
		ca := &existentes[i]
		matchDoc := docLimpo != "" && (docLimpo == ca.CPFLimpo || docLimpo == ca.CNPJLimpo || docLimpo == ca.CpfCnpjLimpo)
		matchNome := pNorm != "" && (pNorm == normalizeCompare(ca.Nome) || (ca.RazaoSocial != "" && pNorm == normalizeCompare(ca.RazaoSocial)))
		if matchDoc || matchNome {
			return ca, nil
		}
	}

	// 2. Gera automaticamente novo ClienteAdvogado com o nome da parte
	tipo := inferirTipoPessoa(nome, docLimpo)
	if parte.TipoSugerido == "PJ" || parte.TipoSugerido == "PF" {
		if docLimpo == "" {
			tipo = parte.TipoSugerido
		}
	}
	var cpf, cpfL, cnpj, cnpjL, razao string
	if tipo == "PJ" {
		cnpj = strings.TrimSpace(parte.Documento)
		cnpjL = docLimpo
		razao = nome
	} else {
		cpf = strings.TrimSpace(parte.Documento)
		cpfL = docLimpo
	}

	novo := models.ClienteAdvogado{
		ClienteID:    cliID,
		Nome:         nome,
		RazaoSocial:  razao,
		CPF:          cpf,
		CPFLimpo:     cpfL,
		CNPJ:         cnpj,
		CNPJLimpo:    cnpjL,
		CpfCnpj:      strings.TrimSpace(parte.Documento),
		CpfCnpjLimpo: docLimpo,
		TipoPessoa:   tipo,
		Observacoes:  "Cadastrado automaticamente a partir da parte do processo.",
		Ativo:        true,
	}
	if err := model.Create(r, &novo); err != nil {
		return nil, err
	}
	return &novo, nil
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

	var partes []ParteDetectada
	if strings.TrimSpace(proc.PartesJSON) != "" {
		_ = json.Unmarshal([]byte(proc.PartesJSON), &partes)
	}
	partes = associarClientesExistentesNasPartes(r, cli.ID, partes)

	movs, _ := model.Query[models.ProcessoMovimentacao]().
		WhereEq("processo_juridico_id", proc.ID).
		OrderByDesc("data_movimento").
		OrderByDesc("id").
		Get(r)

	comentarios, _ := model.Query[models.ProcessoComentario]().
		WhereEq("processo_juridico_id", proc.ID).
		OrderByDesc("id").
		Get(r)

	clientesOpts, _ := db.Select[clienteOptRow](r, `
		SELECT id, nome, razao_social, cpf_cnpj, cpf, cnpj, tipo_pessoa
		FROM clientes_advogado
		WHERE cliente_id = ? AND ativo = 1
		ORDER BY nome ASC
	`, cli.ID)

	permiteGED := cli.GedHabilitado || user.IsAdmin()
	var docsGed []struct {
		ID           int64     `json:"id" db:"id"`
		UUID         string    `json:"uuid" db:"uuid"`
		OwnerUserID  int64     `json:"owner_user_id" db:"owner_user_id"`
		OwnerNome    string    `json:"owner_nome" db:"owner_nome"`
		Visibilidade string    `json:"visibilidade" db:"visibilidade"`
		Titulo       string    `json:"titulo" db:"titulo"`
		Categoria    string    `json:"categoria" db:"categoria"`
		NomeOriginal string    `json:"nome_original" db:"nome_original"`
		TamanhoBytes int64     `json:"tamanho_bytes" db:"tamanho_bytes"`
		CreatedAt    time.Time `json:"created_at" db:"created_at"`
	}
	if permiteGED {
		docsGed, _ = db.Select[struct {
			ID           int64     `json:"id" db:"id"`
			UUID         string    `json:"uuid" db:"uuid"`
			OwnerUserID  int64     `json:"owner_user_id" db:"owner_user_id"`
			OwnerNome    string    `json:"owner_nome" db:"owner_nome"`
			Visibilidade string    `json:"visibilidade" db:"visibilidade"`
			Titulo       string    `json:"titulo" db:"titulo"`
			Categoria    string    `json:"categoria" db:"categoria"`
			NomeOriginal string    `json:"nome_original" db:"nome_original"`
			TamanhoBytes int64     `json:"tamanho_bytes" db:"tamanho_bytes"`
			CreatedAt    time.Time `json:"created_at" db:"created_at"`
		}](r, `
			SELECT gd.id, gd.uuid, gd.owner_user_id, COALESCE(u.name, '') AS owner_nome,
			       gd.visibilidade, gd.titulo, gd.categoria, gd.nome_original, gd.tamanho_bytes, gd.created_at
			FROM ged_documentos gd
			LEFT JOIN users u ON u.id = gd.owner_user_id
			WHERE gd.escopo_tenant = 'portal'
			  AND gd.cliente_id = ?
			  AND gd.processo_juridico_id = ?
			  AND (gd.visibilidade = 'escritorio' OR gd.owner_user_id = ?)
			ORDER BY gd.id DESC
		`, cli.ID, proc.ID, user.ID)
	}

	type calculoProcessoRow struct {
		ID                 int64   `json:"id"`
		UUID               string  `json:"uuid"`
		ProcessoJuridicoID *int64  `json:"processo_juridico_id"`
		NumeroProcesso     string  `json:"numero_processo"`
		IndexadorCodigo    string  `json:"indexador_codigo"`
		DataInicio         string  `json:"data_inicio"`
		DataAtualizacao    string  `json:"data_atualizacao"`
		ValorOriginal      float64 `json:"valor_original"`
		PrincipalCorrigido float64 `json:"principal_corrigido"`
		Juros              float64 `json:"juros"`
		Multa              float64 `json:"multa"`
		Honorarios         float64 `json:"honorarios"`
		TotalGeral         float64 `json:"total_geral"`
		HashValidacao      string  `json:"hash_validacao"`
		CriadoEmFormatado  string  `json:"criado_em_formatado"`
	}
	rawCalcs, _ := model.Query[models.CalculoSalvo]().
		WhereEq("cliente_id", cli.ID).
		OrderByDesc("id").
		Limit(200).
		Get(r)
	calculosVinculados := make([]calculoProcessoRow, 0)
	for _, c := range rawCalcs {
		belongs := c.ProcessoJuridicoID != nil && *c.ProcessoJuridicoID == proc.ID
		if !belongs && c.ProcessoJuridicoID == nil && c.NumeroProcesso != nil {
			belongs = strings.EqualFold(strings.TrimSpace(*c.NumeroProcesso), proc.NumeroCNJ)
		}
		if !belongs {
			continue
		}
		resumo := actions.ResumirCalculoSalvo(r, c)
		calculosVinculados = append(calculosVinculados, calculoProcessoRow{
			ID:                 c.ID,
			UUID:               resumo.UUID,
			ProcessoJuridicoID: c.ProcessoJuridicoID,
			NumeroProcesso:     resumo.NumeroProcesso,
			IndexadorCodigo:    resumo.IndexadorCodigo,
			DataInicio:         resumo.DataInicio,
			DataAtualizacao:    resumo.DataAtualizacao,
			ValorOriginal:      resumo.ValorOriginal,
			PrincipalCorrigido: resumo.PrincipalCorrigido,
			Juros:              resumo.Juros,
			Multa:              resumo.Multa,
			Honorarios:         resumo.Honorarios,
			TotalGeral:         resumo.TotalGeral,
			HashValidacao:      resumo.HashValidacao,
			CriadoEmFormatado:  resumo.EmitidoEm,
		})
	}

	fichaProcesso, rastroLocal := montarFichaLocalCarteira(r, proc, clienteVinculado, partes, movs)

	acompEstado := actions.ObterEstadoAcompanhamento(r, cli, proc.NumeroCNJ)
	if user.IsAdmin() {
		acompEstado.AcompanhamentoHabilitado = true
	}

	return inertia.Render("Portal/ProcessoDetalhe", inertia.Props{
		"processo":               proc,
		"clienteVinculado":       clienteVinculado,
		"partes":                 partes,
		"movimentacoes":          movs,
		"comentarios":            comentarios,
		"clientesOpts":           clientesOpts,
		"fichaProcesso":          fichaProcesso,
		"rastreabilidade":        rastroLocal,
		"acompanhamento":         acompEstado,
		"permiteAcompanhamento":  cli.AcompanhamentoHabilitado || user.IsAdmin(),
		"permiteAgenda":          cli.AgendaHabilitada || user.IsAdmin(),
		"permiteGED":         permiteGED,
		"documentosGed":      docsGed,
		"calculosVinculados": calculosVinculados,
		"permiteCalculadora": cli.CalculadoraHabilitada || user.IsAdmin(),
		"permiteRelatorios":  cli.RelatoriosHabilitados || user.IsAdmin(),
	})
}

type fichaParteLocal struct {
	Nome      string `json:"nome"`
	Polo      string `json:"polo"`
	Origem    string `json:"origem,omitempty"`
	Documento string `json:"documento,omitempty"`
}

func montarFichaLocalCarteira(
	r *web.Request,
	proc models.ProcessoJuridico,
	clienteVinculado *models.ClienteAdvogado,
	partes []ParteDetectada,
	movs []models.ProcessoMovimentacao,
) (map[string]any, domain.RastreabilidadeConsulta) {
	parsed := cnj.Parse(proc.NumeroCNJ)
	persist := orquestrador.NovaSQLitePersistencia()

	var (
		snapL2    *domain.Processo
		atualEmL2 time.Time
		temDJL2   bool
		okL2      bool
	)
	if parsed.Valido {
		snapL2, atualEmL2, temDJL2, okL2 = persist.ObterSnapshot(r, parsed.Digitos)
	}

	agendado := false
	if parsed.Valido {
		type filaRow struct {
			Total int `db:"total"`
		}
		if rows, err := db.Select[filaRow](r, `SELECT COUNT(*) AS total FROM fila_sincronizacao_cnj WHERE numero_digitos = ?`, parsed.Digitos); err == nil && len(rows) > 0 && rows[0].Total > 0 {
			agendado = true
		}
	}

	var ativos, passivos, terceiros []fichaParteLocal
	vistos := map[string]bool{}
	addParte := func(polo string, item fichaParteLocal) {
		n := strings.TrimSpace(item.Nome)
		if n == "" {
			return
		}
		key := strings.ToUpper(polo + "|" + n)
		if vistos[key] {
			return
		}
		vistos[key] = true
		switch strings.ToUpper(polo) {
		case "ATIVO":
			ativos = append(ativos, item)
		case "PASSIVO":
			passivos = append(passivos, item)
		default:
			terceiros = append(terceiros, item)
		}
	}

	// 1. Partes cadastradas pelo escritório (vínculo manual com cliente da carteira)
	if clienteVinculado != nil {
		poloEsc := strings.ToUpper(strings.TrimSpace(proc.PoloCliente))
		if poloEsc == "" {
			poloEsc = "TERCEIRO"
		}
		doc := strings.TrimSpace(clienteVinculado.CpfCnpj)
		if doc == "" {
			doc = strings.TrimSpace(proc.CpfCnpjVinculado)
		}
		addParte(poloEsc, fichaParteLocal{
			Nome:      clienteVinculado.Nome,
			Polo:      strings.ToLower(poloEsc),
			Origem:    "escritorio",
			Documento: doc,
		})
	} else if strings.TrimSpace(proc.CpfCnpjVinculado) != "" {
		poloEsc := strings.ToUpper(strings.TrimSpace(proc.PoloCliente))
		if poloEsc == "" {
			poloEsc = "TERCEIRO"
		}
		addParte(poloEsc, fichaParteLocal{
			Nome:      "Parte vinculada (" + strings.TrimSpace(proc.CpfCnpjVinculado) + ")",
			Polo:      strings.ToLower(poloEsc),
			Origem:    "escritorio",
			Documento: strings.TrimSpace(proc.CpfCnpjVinculado),
		})
	}

	// 2. Partes detectadas salvas na carteira (PartesJSON)
	for _, pt := range partes {
		addParte(pt.Polo, fichaParteLocal{
			Nome:      pt.Nome,
			Polo:      strings.ToLower(strings.TrimSpace(pt.Polo)),
			Origem:    "base_publica",
			Documento: pt.Documento,
		})
	}

	// 3. Fallback local: polos do snapshot L2 caso PartesJSON esteja vazio
	if okL2 && snapL2 != nil {
		for _, p := range snapL2.Polos.Ativo {
			addParte("ATIVO", fichaParteLocal{Nome: p.Nome, Polo: "ativo", Origem: "base_publica"})
		}
		for _, p := range snapL2.Polos.Passivo {
			addParte("PASSIVO", fichaParteLocal{Nome: p.Nome, Polo: "passivo", Origem: "base_publica"})
		}
		for _, p := range snapL2.Polos.Terceiros {
			addParte("TERCEIRO", fichaParteLocal{Nome: p.Nome, Polo: "terceiro", Origem: "base_publica"})
		}
	}

	orgaoJulgador, classe, assunto, comarca, grau, linkTribunal, valorCausa, dataAjuizamento := "", "", "", "", "", "", "", ""
	var pubs []domain.Publicacao
	var fontesProc []string
	if okL2 && snapL2 != nil {
		orgaoJulgador = snapL2.OrgaoJulgador
		classe = snapL2.Classe
		assunto = snapL2.Assunto
		comarca = snapL2.Comarca
		grau = snapL2.Grau
		linkTribunal = snapL2.Link
		valorCausa = snapL2.ValorCausaFormatado
		dataAjuizamento = snapL2.DataAjuizamentoFormatada
		pubs = snapL2.Publicacoes
		fontesProc = snapL2.Fontes
	}
	if linkTribunal == "" && parsed.Valido {
		linkTribunal = cnj.GerarLinkTribunal(parsed.Formatado, proc.Tribunal, grau, parsed.OrigemCodigo)
	}

	ultimaMov := ""
	if len(movs) > 0 {
		ultimaMov = movs[0].DataFormatada
	}

	var coletaISO string
	if proc.UltimoSincronizadoEm != nil && !proc.UltimoSincronizadoEm.IsZero() && proc.UltimoSincronizadoEm.Year() >= 2000 {
		coletaISO = proc.UltimoSincronizadoEm.UTC().Format(time.RFC3339)
	} else if okL2 && !atualEmL2.IsZero() && atualEmL2.Year() >= 2000 {
		coletaISO = atualEmL2.UTC().Format(time.RFC3339)
	}

	fontesRastro := []domain.RastreabilidadeFonte{
		{
			Fonte:      "carteira",
			Nome:       "Carteira do Escritório",
			Estado:     domain.EstadoFonteComDados,
			Origem:     domain.OrigemCacheSQLite,
			ColetadoEm: coletaISO,
		},
	}
	if okL2 && snapL2 != nil {
		estadoDJ := domain.EstadoFonteSemRegistros
		if temDJL2 {
			estadoDJ = domain.EstadoFonteComDados
		}
		fontesRastro = append(fontesRastro, domain.RastreabilidadeFonte{
			Fonte:      "datajud",
			Nome:       "DataJud (CNJ)",
			Estado:     estadoDJ,
			Origem:     domain.OrigemCacheSQLite,
			ColetadoEm: coletaISO,
		})
	} else {
		fontesRastro = append(fontesRastro, domain.RastreabilidadeFonte{
			Fonte:  "datajud",
			Nome:   "DataJud (CNJ)",
			Estado: domain.EstadoFonteNaoConsultada,
			Origem: domain.OrigemNaoAplicavel,
		})
	}
	if len(pubs) > 0 {
		fontesRastro = append(fontesRastro, domain.RastreabilidadeFonte{
			Fonte:      "djen",
			Nome:       "DJEN (Comunica)",
			Estado:     domain.EstadoFonteComDados,
			Origem:     domain.OrigemCacheSQLite,
			ColetadoEm: coletaISO,
		})
	} else {
		fontesRastro = append(fontesRastro, domain.RastreabilidadeFonte{
			Fonte:  "djen",
			Nome:   "DJEN (Comunica)",
			Estado: domain.EstadoFonteNaoConsultada,
			Origem: domain.OrigemNaoAplicavel,
		})
	}

	resumo := "Ficha carregada dos dados locais da carteira"
	if okL2 && snapL2 != nil {
		resumo = "Ficha carregada localmente (carteira + snapshot SQLite)"
	}

	ficha := map[string]any{
		"numero":                           proc.NumeroCNJ,
		"titulo":                           proc.Titulo,
		"tribunal":                         proc.Tribunal,
		"grau":                             grau,
		"classe":                           classe,
		"assunto":                          assunto,
		"orgao_julgador":                   orgaoJulgador,
		"comarca":                          comarca,
		"link":                             linkTribunal,
		"valor_causa_formatado":            valorCausa,
		"data_ajuizamento_formatada":       dataAjuizamento,
		"data_ultima_movimentacao_formatada": ultimaMov,
		"polos": map[string]any{
			"ativo":     ativos,
			"passivo":   passivos,
			"terceiros": terceiros,
		},
		"publicacoes": pubs,
		"fontes":      fontesProc,
	}

	rastro := domain.RastreabilidadeConsulta{
		ColetadoEm:          coletaISO,
		ResumoObtencao:      resumo,
		AtualizacaoAgendada: agendado,
		Fontes:              fontesRastro,
	}
	return ficha, rastro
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

	clienteAdvID, docVinc, vincTipo := resolveClientePorDocOuID(r, cli.ID, input.ClienteAdvogadoID, input.CpfCnpjVinculado, input.VinculoTipo)
	proc.ClienteAdvogadoID = clienteAdvID
	proc.CpfCnpjVinculado = docVinc
	proc.VinculoTipo = vincTipo
	if input.PoloCliente != "" {
		proc.PoloCliente = normalizarPolo(input.PoloCliente)
	} else if input.PoloCliente == "" {
		proc.PoloCliente = ""
	}

	if err := model.Save(r, &proc); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Dados e vínculo do processo salvos.")
	if strings.Contains(r.Request.Header.Get("Referer"), fmt.Sprintf("/portal/processos/%d", proc.ID)) {
		return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
	}
	return web.RedirectRoute("portal.processos.index")
}

func VincularParte(r *web.Request) *web.Response {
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

	var input struct {
		Nome         string `json:"nome"`
		Polo         string `json:"polo"`
		Documento    string `json:"documento"`
		TipoSugerido string `json:"tipo_sugerido"`
	}
	if err := r.BindInto(&input); err != nil || strings.TrimSpace(input.Nome) == "" {
		r.Session().Flash("erro", "Informe a parte do processo para vincular.")
		return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
	}

	parte := ParteDetectada{
		Nome:         strings.TrimSpace(input.Nome),
		Polo:         normalizarPolo(input.Polo),
		Documento:    strings.TrimSpace(input.Documento),
		TipoSugerido: strings.ToUpper(strings.TrimSpace(input.TipoSugerido)),
	}
	ca, err := encontrarOuCriarClienteDaParte(r, cli.ID, parte)
	if err != nil || ca == nil {
		r.Session().Flash("erro", "Não foi possível vincular ou criar o cliente desta parte.")
		return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
	}

	proc.ClienteAdvogadoID = &ca.ID
	proc.PoloCliente = parte.Polo
	if parte.TipoSugerido == "PJ" || ca.TipoPessoa == "PJ" {
		proc.VinculoTipo = "PJ"
		if ca.CNPJ != "" {
			proc.CpfCnpjVinculado = ca.CNPJ
		}
	} else {
		proc.VinculoTipo = "PF"
		if ca.CPF != "" {
			proc.CpfCnpjVinculado = ca.CPF
		}
	}
	if proc.CpfCnpjVinculado == "" {
		proc.CpfCnpjVinculado = parte.Documento
	}

	if err := model.Save(r, &proc); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", fmt.Sprintf("Processo vinculado a '%s' (Polo %s · %s).", ca.Nome, proc.PoloCliente, proc.VinculoTipo))
	return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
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

	modo := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("modo")))
	if modo != "rapido" {
		modo = "completo"
	}

	// Sincronização manual na carteira deve buscar movimentos frescos na fonte ao invés de reaproveitar cache antigo
	if svcs := services.From(r); svcs != nil && svcs.Orquestrador != nil {
		svcs.Orquestrador.InvalidarCacheProcesso(proc.NumeroCNJ)
	}

	novas, tempoMs, autoMsg, avisos := sincronizarProcessoInterno(r, &proc, proc.ClienteAdvogadoID == nil, proc.PoloCliente, modo)
	modoLabel := "Completa (DataJud + DJEN)"
	if modo == "rapido" {
		modoLabel = "Consulta Rápida (DataJud)"
	}
	msg := fmt.Sprintf("%s concluída em %d ms · %d nova(s) movimentação(ões) salva(s).", modoLabel, tempoMs, novas)
	if autoMsg != "" {
		msg += " " + autoMsg
	}
	if len(avisos) > 0 {
		msg += " " + strings.Join(avisos, " ")
	}
	r.Session().Flash("toast", msg)
	return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
}

func sincronizarProcessoInterno(r *web.Request, proc *models.ProcessoJuridico, autoVincular bool, poloPreferido string, modo string) (int, int64, string, []string) {
	inicio := time.Now()
	svcs := services.From(r)
	if svcs == nil || svcs.Orquestrador == nil {
		return 0, 0, "", []string{"Orquestrador indisponível."}
	}

	incluirPubs := modo != "rapido"
	// Em cadastros de processos, "rapido" significa consultar apenas DataJud (sem DJEN) para atualizar andamentos mais rápido.
	apiProc, avisos, err := actions.ConsultarProcessoPriorizandoMNI(r, proc.ClienteID, proc.NumeroCNJ, incluirPubs, "completo")
	elapsed := time.Since(inicio).Milliseconds()
	if err != nil || apiProc == nil {
		return 0, elapsed, "", avisos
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

	partes := extrairPartesDoProcesso(apiProc)
	if len(partes) > 0 {
		if rawPartes, mErr := json.Marshal(partes); mErr == nil {
			proc.PartesJSON = string(rawPartes)
		}
	}

	var autoMsg string
	partesComCli := associarClientesExistentesNasPartes(r, proc.ClienteID, partes)

	// Se cliente já estiver vinculado, detecta automaticamente o polo se ainda não estiver preenchido
	if proc.ClienteAdvogadoID != nil && proc.PoloCliente == "" {
		for _, pt := range partesComCli {
			if pt.ClienteExistenteID != nil && *pt.ClienteExistenteID == *proc.ClienteAdvogadoID {
				proc.PoloCliente = pt.Polo
				break
			}
		}
	}

	// Se ainda não há cliente vinculado, tenta vincular a um cadastrado ou criar automaticamente a partir de uma das partes
	if proc.ClienteAdvogadoID == nil && autoVincular && len(partesComCli) > 0 {
		var escolhida *ParteDetectada
		// 1) Procura qualquer parte que já corresponda a um cliente cadastrado
		for i := range partesComCli {
			if partesComCli[i].ClienteExistenteID != nil {
				if poloPreferido == "" || partesComCli[i].Polo == poloPreferido {
					escolhida = &partesComCli[i]
					break
				}
			}
		}
		if escolhida == nil {
			for i := range partesComCli {
				if partesComCli[i].ClienteExistenteID != nil {
					escolhida = &partesComCli[i]
					break
				}
			}
		}
		// 2) Se nenhum cadastrado casou, pega a parte do polo preferido (ou primeira parte encontrada) e cria cliente
		if escolhida == nil {
			if poloPreferido != "" {
				for i := range partesComCli {
					if partesComCli[i].Polo == poloPreferido {
						escolhida = &partesComCli[i]
						break
					}
				}
			}
			if escolhida == nil {
				escolhida = &partesComCli[0]
			}
		}

		if escolhida != nil {
			if ca, err := encontrarOuCriarClienteDaParte(r, proc.ClienteID, *escolhida); err == nil && ca != nil {
				proc.ClienteAdvogadoID = &ca.ID
				proc.PoloCliente = escolhida.Polo
				if ca.TipoPessoa == "PJ" || escolhida.TipoSugerido == "PJ" {
					proc.VinculoTipo = "PJ"
					if ca.CNPJ != "" {
						proc.CpfCnpjVinculado = ca.CNPJ
					}
				} else {
					proc.VinculoTipo = "PF"
					if ca.CPF != "" {
						proc.CpfCnpjVinculado = ca.CPF
					}
				}
				if proc.CpfCnpjVinculado == "" {
					proc.CpfCnpjVinculado = escolhida.Documento
				}
				autoMsg = fmt.Sprintf("Vinculado automaticamente a '%s' (Polo %s).", ca.Nome, proc.PoloCliente)
			}
		}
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

	return novas, elapsed, autoMsg, avisos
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
		return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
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
	return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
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
		return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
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
	return web.RedirectRoute("portal.processos.show", "processo", proc.ID)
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
	return web.RedirectRoute("portal.processos.show", "processo", procID)
}
