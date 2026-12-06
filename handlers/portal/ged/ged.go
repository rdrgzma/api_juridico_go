package ged

import (
	"bytes"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
	gedstorage "app/support/ged"
)

type portalGedRow struct {
	ID                 int64     `json:"id" db:"id"`
	UUID               string    `json:"uuid" db:"uuid"`
	OwnerUserID        int64     `json:"owner_user_id" db:"owner_user_id"`
	OwnerNome          string    `json:"owner_nome" db:"owner_nome"`
	ClienteAdvogadoID  *int64    `json:"cliente_advogado_id" db:"cliente_advogado_id"`
	ClienteAdvNome     string    `json:"cliente_adv_nome" db:"cliente_adv_nome"`
	ProcessoJuridicoID *int64    `json:"processo_juridico_id" db:"processo_juridico_id"`
	ProcessoCNJ        string    `json:"processo_cnj" db:"processo_cnj"`
	Visibilidade       string    `json:"visibilidade" db:"visibilidade"`
	Titulo             string    `json:"titulo" db:"titulo"`
	Categoria          string    `json:"categoria" db:"categoria"`
	Tags               string    `json:"tags" db:"tags"`
	Descricao          string    `json:"descricao" db:"descricao"`
	NomeOriginal       string    `json:"nome_original" db:"nome_original"`
	MimeType           string    `json:"mime_type" db:"mime_type"`
	Extensao           string    `json:"extensao" db:"extensao"`
	TamanhoBytes       int64     `json:"tamanho_bytes" db:"tamanho_bytes"`
	Sha256             string    `json:"sha256" db:"sha256"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

func resolvePortalGedAccess(r *web.Request) (*models.User, models.Cliente, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Cliente{}, web.Abort(http.StatusUnauthorized)
	}
	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return nil, models.Cliente{}, fail
	}
	if !cli.GedHabilitado && !user.IsAdmin() {
		return nil, models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return user, cli, nil
}

func Index(r *web.Request) *web.Response {
	user, cli, fail := resolvePortalGedAccess(r)
	if fail != nil {
		return fail
	}

	docs, err := db.Select[portalGedRow](r, `
		SELECT gd.id, gd.uuid, gd.owner_user_id,
		       COALESCE(u.name, '') AS owner_nome,
		       gd.cliente_advogado_id,
		       COALESCE(ca.nome, '') AS cliente_adv_nome,
		       gd.processo_juridico_id,
		       COALESCE(pj.numero_cnj, '') AS processo_cnj,
		       gd.visibilidade, gd.titulo, gd.categoria, gd.tags, gd.descricao,
		       gd.nome_original, gd.mime_type, gd.extensao, gd.tamanho_bytes, gd.sha256, gd.created_at
		FROM ged_documentos gd
		LEFT JOIN users u ON u.id = gd.owner_user_id
		LEFT JOIN clientes_advogado ca ON ca.id = gd.cliente_advogado_id
		LEFT JOIN processos_juridicos pj ON pj.id = gd.processo_juridico_id
		WHERE gd.escopo_tenant = 'portal'
		  AND gd.cliente_id = ?
		  AND (gd.visibilidade = 'escritorio' OR gd.owner_user_id = ?)
		ORDER BY gd.id DESC
	`, cli.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	clientesOpts, _ := db.Select[struct {
		ID      int64  `json:"id" db:"id"`
		Nome    string `json:"nome" db:"nome"`
		CpfCnpj string `json:"cpf_cnpj" db:"cpf_cnpj"`
	}](r, `SELECT id, nome, cpf_cnpj FROM clientes_advogado WHERE cliente_id = ? AND ativo = 1 ORDER BY nome ASC`, cli.ID)

	processosOpts, _ := db.Select[struct {
		ID                int64  `json:"id" db:"id"`
		NumeroCNJ         string `json:"numero_cnj" db:"numero_cnj"`
		Titulo            string `json:"titulo" db:"titulo"`
		ClienteAdvogadoID *int64 `json:"cliente_advogado_id" db:"cliente_advogado_id"`
	}](r, `SELECT id, numero_cnj, titulo, cliente_advogado_id FROM processos_juridicos WHERE cliente_id = ? ORDER BY id DESC`, cli.ID)

	return inertia.Render("Portal/GED", inertia.Props{
		"documentos":    docs,
		"clientesOpts":  clientesOpts,
		"processosOpts": processosOpts,
		"currentUserId": user.ID,
	})
}

func Store(r *web.Request) *web.Response {
	user, cli, fail := resolvePortalGedAccess(r)
	if fail != nil {
		return fail
	}

	if err := r.Request.ParseMultipartForm(gedstorage.MaxUploadBytes + (1 << 20)); err != nil {
		r.Session().Flash("erro", "Arquivo excede o limite de 20 MB.")
		return redirectBackOrGed(r)
	}

	file, header, err := r.Request.FormFile("arquivo")
	if err != nil {
		r.Session().Flash("erro", "Selecione um arquivo para enviar ao GED.")
		return redirectBackOrGed(r)
	}
	defer file.Close()

	saved, err := gedstorage.SaveMultipartFile(file, header, fmt.Sprintf("portal_%d", cli.ID))
	if err != nil {
		r.Session().Flash("erro", err.Error())
		return redirectBackOrGed(r)
	}

	visibilidade := strings.ToLower(strings.TrimSpace(r.Request.FormValue("visibilidade")))
	if visibilidade != "privado" {
		visibilidade = "escritorio"
	}

	titulo := strings.TrimSpace(r.Request.FormValue("titulo"))
	if titulo == "" {
		titulo = saved.NomeOriginal
	}

	categoria := strings.ToLower(strings.TrimSpace(r.Request.FormValue("categoria")))
	if categoria == "" {
		categoria = "outros"
	}

	var cliAdvID *int64
	if raw := strings.TrimSpace(r.Request.FormValue("cliente_advogado_id")); raw != "" {
		if idVal, convErr := strconv.ParseInt(raw, 10, 64); convErr == nil && idVal > 0 {
			if _, okErr := model.Query[models.ClienteAdvogado]().WhereEq("id", idVal).WhereEq("cliente_id", cli.ID).First(r); okErr == nil {
				cliAdvID = &idVal
			}
		}
	}

	var procID *int64
	if raw := strings.TrimSpace(r.Request.FormValue("processo_juridico_id")); raw != "" {
		if idVal, convErr := strconv.ParseInt(raw, 10, 64); convErr == nil && idVal > 0 {
			if proc, okErr := model.Query[models.ProcessoJuridico]().WhereEq("id", idVal).WhereEq("cliente_id", cli.ID).First(r); okErr == nil {
				procID = &idVal
				if cliAdvID == nil && proc.ClienteAdvogadoID != nil {
					cliAdvID = proc.ClienteAdvogadoID
				}
			}
		}
	}

	cliIDCopy := cli.ID
	doc := models.GedDocumento{
		UUID:               saved.UUID,
		EscopoTenant:       "portal",
		ClienteID:          &cliIDCopy,
		OwnerUserID:        user.ID,
		ClienteAdvogadoID:  cliAdvID,
		ProcessoJuridicoID: procID,
		Visibilidade:       visibilidade,
		Titulo:             titulo,
		Categoria:          categoria,
		Tags:               strings.TrimSpace(r.Request.FormValue("tags")),
		Descricao:          strings.TrimSpace(r.Request.FormValue("descricao")),
		NomeOriginal:       saved.NomeOriginal,
		CaminhoStorage:     saved.CaminhoStorage,
		MimeType:           saved.MimeType,
		Extensao:           saved.Extensao,
		TamanhoBytes:       saved.TamanhoBytes,
		Sha256:             saved.Sha256,
	}
	if err := model.Create(r, &doc); err != nil {
		gedstorage.DeleteStoredFile(saved.CaminhoStorage)
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		user,
		"ged_upload",
		fmt.Sprintf("ged:%s", doc.UUID[:8]),
		fmt.Sprintf("Documento '%s' (%s) enviado para o GED (visibilidade=%s)", doc.Titulo, doc.NomeOriginal, doc.Visibilidade),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Documento '%s' salvo no GED com segurança (SHA-256 verificado).", doc.Titulo))
	return redirectBackOrGed(r)
}

func Download(r *web.Request) *web.Response {
	user, cli, fail := resolvePortalGedAccess(r)
	if fail != nil {
		return fail
	}

	docUUID := strings.TrimSpace(r.PathValue("uuid"))
	doc, err := model.Query[models.GedDocumento]().WhereEq("uuid", docUUID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if !gedstorage.PortalCanRead(doc, user, cli.ID) {
		return web.Abort(http.StatusForbidden)
	}

	data, err := gedstorage.ReadStoredBytes(doc)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	inline := r.Request.URL.Query().Get("inline") == "1"
	mimeType := gedstorage.DetectMimeForResponse(doc, data)

	resp := web.Attachment(gedstorage.SanitizeFilename(doc.NomeOriginal), bytes.NewReader(data)).
		WithHeader("Content-Type", mimeType).
		WithHeader("Content-Disposition", gedstorage.SafeDisposition(mimeType, doc.NomeOriginal, inline)).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "private, no-store")
	return resp
}

func UpdateMeta(r *web.Request) *web.Response {
	user, cli, fail := resolvePortalGedAccess(r)
	if fail != nil {
		return fail
	}

	docUUID := strings.TrimSpace(r.PathValue("uuid"))
	doc, err := model.Query[models.GedDocumento]().WhereEq("uuid", docUUID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if !gedstorage.PortalCanModify(doc, user, cli.ID) {
		return web.Abort(http.StatusForbidden)
	}

	var input struct {
		Titulo             string `json:"titulo"`
		Categoria          string `json:"categoria"`
		Visibilidade       string `json:"visibilidade"`
		Tags               string `json:"tags"`
		Descricao          string `json:"descricao"`
		ClienteAdvogadoID  *int64 `json:"cliente_advogado_id"`
		ProcessoJuridicoID *int64 `json:"processo_juridico_id"`
	}
	if err := r.BindInto(&input); err != nil {
		return web.Fail(err)
	}

	if t := strings.TrimSpace(input.Titulo); t != "" {
		doc.Titulo = t
	}
	if c := strings.TrimSpace(input.Categoria); c != "" {
		doc.Categoria = strings.ToLower(c)
	}
	if v := strings.ToLower(strings.TrimSpace(input.Visibilidade)); v == "privado" || v == "escritorio" {
		if doc.OwnerUserID == user.ID {
			doc.Visibilidade = v
		}
	}
	doc.Tags = strings.TrimSpace(input.Tags)
	doc.Descricao = strings.TrimSpace(input.Descricao)

	doc.ClienteAdvogadoID = nil
	if input.ClienteAdvogadoID != nil && *input.ClienteAdvogadoID > 0 {
		if _, okErr := model.Query[models.ClienteAdvogado]().WhereEq("id", *input.ClienteAdvogadoID).WhereEq("cliente_id", cli.ID).First(r); okErr == nil {
			doc.ClienteAdvogadoID = input.ClienteAdvogadoID
		}
	}

	doc.ProcessoJuridicoID = nil
	if input.ProcessoJuridicoID != nil && *input.ProcessoJuridicoID > 0 {
		if _, okErr := model.Query[models.ProcessoJuridico]().WhereEq("id", *input.ProcessoJuridicoID).WhereEq("cliente_id", cli.ID).First(r); okErr == nil {
			doc.ProcessoJuridicoID = input.ProcessoJuridicoID
		}
	}

	if err := model.Save(r, &doc); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Metadados do documento atualizados.")
	return redirectBackOrGed(r)
}

func Destroy(r *web.Request) *web.Response {
	user, cli, fail := resolvePortalGedAccess(r)
	if fail != nil {
		return fail
	}

	docUUID := strings.TrimSpace(r.PathValue("uuid"))
	doc, err := model.Query[models.GedDocumento]().WhereEq("uuid", docUUID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if !gedstorage.PortalCanModify(doc, user, cli.ID) {
		return web.Abort(http.StatusForbidden)
	}

	caminho := doc.CaminhoStorage
	titulo := doc.Titulo
	if err := model.Delete(r, &doc); err != nil {
		return web.Fail(err)
	}
	gedstorage.DeleteStoredFile(caminho)

	actions.RegistrarEvento(
		r,
		user,
		"ged_exclusao",
		fmt.Sprintf("ged:%s", docUUID[:min(8, len(docUUID))]),
		fmt.Sprintf("Documento '%s' removido do GED", titulo),
		r.IP(),
	)

	r.Session().Flash("toast", "Documento removido do GED.")
	return redirectBackOrGed(r)
}

func redirectBackOrGed(r *web.Request) *web.Response {
	ref := r.Request.Header.Get("Referer")
	if strings.Contains(ref, "/portal/processos/") {
		return web.Redirect(ref)
	}
	return web.RedirectRoute("portal.ged.index")
}
