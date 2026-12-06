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
	"app/models"
	gedstorage "app/support/ged"
)

type adminGedRow struct {
	ID           int64     `json:"id" db:"id"`
	UUID         string    `json:"uuid" db:"uuid"`
	OwnerUserID  int64     `json:"owner_user_id" db:"owner_user_id"`
	OwnerNome    string    `json:"owner_nome" db:"owner_nome"`
	ClienteID    *int64    `json:"cliente_id" db:"cliente_id"`
	ClienteNome  string    `json:"cliente_nome" db:"cliente_nome"`
	Visibilidade string    `json:"visibilidade" db:"visibilidade"`
	Titulo       string    `json:"titulo" db:"titulo"`
	Categoria    string    `json:"categoria" db:"categoria"`
	Tags         string    `json:"tags" db:"tags"`
	Descricao    string    `json:"descricao" db:"descricao"`
	NomeOriginal string    `json:"nome_original" db:"nome_original"`
	MimeType     string    `json:"mime_type" db:"mime_type"`
	Extensao     string    `json:"extensao" db:"extensao"`
	TamanhoBytes int64     `json:"tamanho_bytes" db:"tamanho_bytes"`
	Sha256       string    `json:"sha256" db:"sha256"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}

	docs, err := db.Select[adminGedRow](r, `
		SELECT gd.id, gd.uuid, gd.owner_user_id,
		       COALESCE(u.name, '') AS owner_nome,
		       gd.cliente_id,
		       COALESCE(c.nome, '') AS cliente_nome,
		       gd.visibilidade, gd.titulo, gd.categoria, gd.tags, gd.descricao,
		       gd.nome_original, gd.mime_type, gd.extensao, gd.tamanho_bytes, gd.sha256, gd.created_at
		FROM ged_documentos gd
		LEFT JOIN users u ON u.id = gd.owner_user_id
		LEFT JOIN clientes c ON c.id = gd.cliente_id
		WHERE gd.escopo_tenant = 'admin_saas'
		  AND (gd.visibilidade = 'escritorio' OR gd.owner_user_id = ?)
		ORDER BY gd.id DESC
	`, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	clientesOpts, _ := db.Select[struct {
		ID   int64  `json:"id" db:"id"`
		Nome string `json:"nome" db:"nome"`
	}](r, `SELECT id, nome FROM clientes ORDER BY nome ASC`)

	return inertia.Render("Admin/GED", inertia.Props{
		"documentos":    docs,
		"clientesOpts":  clientesOpts,
		"currentUserId": user.ID,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}

	if err := r.Request.ParseMultipartForm(gedstorage.MaxUploadBytes + (1 << 20)); err != nil {
		r.Session().Flash("erro", "Arquivo excede o limite de 20 MB.")
		return web.RedirectRoute("admin.ged.index")
	}

	file, header, err := r.Request.FormFile("arquivo")
	if err != nil {
		r.Session().Flash("erro", "Selecione um arquivo para enviar.")
		return web.RedirectRoute("admin.ged.index")
	}
	defer file.Close()

	saved, err := gedstorage.SaveMultipartFile(file, header, "admin_saas")
	if err != nil {
		r.Session().Flash("erro", err.Error())
		return web.RedirectRoute("admin.ged.index")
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
		categoria = "operacional"
	}

	var cliID *int64
	if raw := strings.TrimSpace(r.Request.FormValue("cliente_id")); raw != "" {
		if idVal, convErr := strconv.ParseInt(raw, 10, 64); convErr == nil && idVal > 0 {
			cliID = &idVal
		}
	}

	doc := models.GedDocumento{
		UUID:           saved.UUID,
		EscopoTenant:   "admin_saas",
		ClienteID:      cliID,
		OwnerUserID:    user.ID,
		Visibilidade:   visibilidade,
		Titulo:         titulo,
		Categoria:      categoria,
		Tags:           strings.TrimSpace(r.Request.FormValue("tags")),
		Descricao:      strings.TrimSpace(r.Request.FormValue("descricao")),
		NomeOriginal:   saved.NomeOriginal,
		CaminhoStorage: saved.CaminhoStorage,
		MimeType:       saved.MimeType,
		Extensao:       saved.Extensao,
		TamanhoBytes:   saved.TamanhoBytes,
		Sha256:         saved.Sha256,
	}
	if err := model.Create(r, &doc); err != nil {
		gedstorage.DeleteStoredFile(saved.CaminhoStorage)
		return web.Fail(err)
	}

	actions.RegistrarEvento(
		r,
		user,
		"admin_ged_upload",
		fmt.Sprintf("ged:%s", doc.UUID[:8]),
		fmt.Sprintf("Documento interno '%s' enviado no GED Admin (visibilidade=%s)", doc.Titulo, doc.Visibilidade),
		r.IP(),
	)

	r.Session().Flash("toast", fmt.Sprintf("Documento '%s' salvo no GED Interno.", doc.Titulo))
	return web.RedirectRoute("admin.ged.index")
}

func Download(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	docUUID := strings.TrimSpace(r.PathValue("uuid"))
	doc, err := model.Query[models.GedDocumento]().WhereEq("uuid", docUUID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if !gedstorage.AdminCanRead(doc, user) {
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

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	docUUID := strings.TrimSpace(r.PathValue("uuid"))
	doc, err := model.Query[models.GedDocumento]().WhereEq("uuid", docUUID).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if !gedstorage.AdminCanModify(doc, user) {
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
		"admin_ged_exclusao",
		fmt.Sprintf("ged:%s", docUUID[:min(8, len(docUUID))]),
		fmt.Sprintf("Documento interno '%s' removido", titulo),
		r.IP(),
	)

	r.Session().Flash("toast", "Documento removido do GED Interno.")
	return web.RedirectRoute("admin.ged.index")
}
