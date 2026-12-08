package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	portalged "app/handlers/portal/ged"
	"app/models"
	"app/services"
	"app/tests"
)

func TestCoberturaDocumentalGEDPrivadoAutorizacaoEDoisPontosEntrada(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svcs := services.From(ctx)

	// Mock DataJud retornando o processo piloto TJRS 5002430-32.2026.8.21.0141
	djSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hits": map[string]any{
				"total": map[string]any{"value": 1},
				"hits": []map[string]any{
					{
						"_source": map[string]any{
							"numeroProcesso": "50024303220268210141",
							"tribunal":       "TJRS",
							"grau":           "G1",
							"classe":         map[string]any{"nome": "Procedimento Comum Cível"},
							"orgaoJulgador":  map[string]any{"nome": "1ª Vara Cível"},
							"movimentos": []map[string]any{
								{"nome": "Despacho proferido", "dataHora": "2026-08-07T10:00:00.000Z"},
							},
						},
					},
				},
			},
		})
	}))
	defer djSrv.Close()
	djenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"count": 0, "items": []any{}})
	}))
	defer djenSrv.Close()
	svcs.DataJud.SetBaseURL(djSrv.URL)
	svcs.Comunica.SetBaseURL(djenSrv.URL)

	// 1. Escritório A com 2 usuários (owner e colega) + GED e Cadastros habilitados
	cliA, ownerA, _ := createPortalUserComPerfil(t, client, "ged-owner@tjrs.com.br", "segredo123", models.PerfilAmbos, 50)
	cliA.GedHabilitado = true
	cliA.CadastrosJuridicosHabilitado = true
	_ = model.Save(ctx, &cliA)

	hashed, _ := hash.Make(ctx, "segredo123")
	colegaA := client.Create(factories.User, func(u *models.User) {
		u.Email = "ged-colega@tjrs.com.br"
		u.Password = hashed
		u.Role = models.RoleCliente
		u.Ativo = true
		u.ClienteID = &cliA.ID
	})

	procA := models.ProcessoJuridico{
		ClienteID: cliA.ID,
		NumeroCNJ: "5002430-32.2026.8.21.0141",
		Tribunal:  "TJRS",
	}
	if err := model.Create(ctx, &procA); err != nil {
		t.Fatal(err)
	}

	uploadPDF := func(titulo, visibilidade string, content string) string {
		docUUID := uuid.NewString()
		relPath := filepath.Join("storage", "ged", fmt.Sprintf("portal_%d", cliA.ID), docUUID+".bin")
		if err := os.MkdirAll(filepath.Dir(relPath), 0o750); err != nil {
			t.Fatal(err)
		}
		payload := []byte("%PDF-1.4\n" + content)
		if err := os.WriteFile(relPath, payload, 0o640); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(filepath.Join("storage", "ged", fmt.Sprintf("portal_%d", cliA.ID))) })

		cliIDCopy := cliA.ID
		procIDCopy := procA.ID
		doc := models.GedDocumento{
			UUID:               docUUID,
			EscopoTenant:       "portal",
			ClienteID:          &cliIDCopy,
			OwnerUserID:        ownerA.ID,
			ProcessoJuridicoID: &procIDCopy,
			Visibilidade:       visibilidade,
			Titulo:             titulo,
			Categoria:          "decisao",
			NomeOriginal:       "peca.pdf",
			CaminhoStorage:     filepath.ToSlash(relPath),
			MimeType:           "application/pdf",
			Extensao:           ".pdf",
			TamanhoBytes:       int64(len(payload)),
		}
		if err := model.Create(ctx, &doc); err != nil {
			t.Fatalf("erro ao criar documento GED %q: %v", titulo, err)
		}
		return doc.UUID
	}

	uuidPrivado := uploadPDF("Decisão Sigilosa Privada", "privado", "conteudo-privado")
	uuidEscritorio := uploadPDF("Decisão Compartilhada Escritório", "escritorio", "conteudo-escritorio")

	// 2. Owner vê ambos os documentos nos dois pontos de entrada (carteira e consulta web) e abre por URL direta
	carteiraOwner := client.ActingAs(&ownerA).Get(fmt.Sprintf("/portal/processos/%d", procA.ID)).AssertOK()
	if !strings.Contains(carteiraOwner.Body, uuidPrivado) || !strings.Contains(carteiraOwner.Body, uuidEscritorio) {
		t.Fatalf("owner deveria ver documento privado e de escritório na carteira")
	}

	webOwner := client.ActingAs(&ownerA).PostJSON("/portal/web/processos/consultar", map[string]any{
		"numero":      "5002430-32.2026.8.21.0141",
		"modo":        "completo",
		"publicacoes": true,
	}).AssertOK()
	if !strings.Contains(webOwner.Body, uuidPrivado) || !strings.Contains(webOwner.Body, uuidEscritorio) {
		t.Fatalf("owner deveria ver documento privado e de escritório em /portal/web/processos/consultar")
	}

	dlOwner := client.ActingAs(&ownerA).Get(fmt.Sprintf("/portal/ged/%s/download?inline=1", uuidPrivado)).AssertOK()
	if !strings.Contains(dlOwner.Body, "conteudo-privado") {
		t.Fatalf("download autorizado pelo owner falhou")
	}

	// 3. Colega do mesmo escritório vê o documento do escritório, mas NÃO vê nem baixa o privado (403)
	carteiraColega := client.ActingAs(&colegaA).Get(fmt.Sprintf("/portal/processos/%d", procA.ID)).AssertOK()
	if strings.Contains(carteiraColega.Body, uuidPrivado) {
		t.Fatalf("colega não deveria ver documento GED privado na carteira")
	}
	if !strings.Contains(carteiraColega.Body, uuidEscritorio) {
		t.Fatalf("colega deveria ver documento GED do escritório na carteira")
	}
	client.ActingAs(&colegaA).Get(fmt.Sprintf("/portal/ged/%s/download?inline=1", uuidPrivado)).AssertStatus(http.StatusForbidden)
	client.ActingAs(&colegaA).Get(fmt.Sprintf("/portal/ged/%s/download?inline=1", uuidEscritorio)).AssertOK()

	// 4. Outro escritório não pode baixar nenhum dos documentos por URL direta (403)
	cliB, userB, _ := createPortalUserComPerfil(t, client, "ged-outro@tjrs.com.br", "segredo123", models.PerfilAmbos, 50)
	cliB.GedHabilitado = true
	_ = model.Save(ctx, &cliB)
	client.ActingAs(&userB).Get(fmt.Sprintf("/portal/ged/%s/download?inline=1", uuidEscritorio)).AssertStatus(http.StatusForbidden)
	client.ActingAs(&userB).Get(fmt.Sprintf("/portal/ged/%s/download?inline=1", uuidPrivado)).AssertStatus(http.StatusForbidden)
}

func TestImportarDocumentoExternoParaGEDECarteira(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// 1. Governança: cliente sem GED habilitado recebe 403
	cliSem, userSem, _ := createPortalUserComPerfil(t, client, "sem-ged-imp@tjrs.com.br", "segredo123", models.PerfilAmbos, 50)
	cliSem.GedHabilitado = false
	_ = model.Save(ctx, &cliSem)
	client.ActingAs(&userSem).PostJSON("/portal/ged/importar-url", map[string]any{
		"url":        "https://comunicaapi.pje.jus.br/api/v1/comunicacao/abc/certidao",
		"numero_cnj": "5002430-32.2026.8.21.0141",
	}).AssertStatus(http.StatusForbidden)

	// 2. Proteção SSRF bloqueia loopback quando flag de teste está desligada
	cli, user, _ := createPortalUserComPerfil(t, client, "com-ged-imp@tjrs.com.br", "segredo123", models.PerfilAmbos, 50)
	cli.GedHabilitado = true
	cli.CadastrosJuridicosHabilitado = true
	_ = model.Save(ctx, &cli)

	portalged.SetAllowLoopbackImportForTests(false)
	client.ActingAs(&user).PostJSON("/portal/ged/importar-url", map[string]any{
		"url":        "http://127.0.0.1:8080/interno.pdf",
		"numero_cnj": "5002430-32.2026.8.21.0141",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// 3. Rejeita página HTML do tribunal e aceita PDF real vinculando à carteira e ao GED
	portalged.SetAllowLoopbackImportForTests(true)
	t.Cleanup(func() {
		portalged.SetAllowLoopbackImportForTests(false)
		_ = os.RemoveAll(filepath.Join("storage", "ged", fmt.Sprintf("portal_%d", cli.ID)))
	})

	extSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "pagina.html") {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!DOCTYPE html><html><body>Login Tribunal</body></html>"))
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `inline; filename="certidao_djen.pdf"`)
		_, _ = w.Write([]byte("%PDF-1.4\ncertidao-importada-sintetica"))
	}))
	defer extSrv.Close()

	client.ActingAs(&user).PostJSON("/portal/ged/importar-url", map[string]any{
		"url":        extSrv.URL + "/pagina.html",
		"titulo":     "Página Login",
		"numero_cnj": "5002430-32.2026.8.21.0141",
	}).AssertStatus(http.StatusUnprocessableEntity)

	respOK := client.ActingAs(&user).PostJSON("/portal/ged/importar-url", map[string]any{
		"url":          extSrv.URL + "/certidao",
		"titulo":       "Certidão DJEN Importada",
		"categoria":    "intimacao",
		"visibilidade": "escritorio",
		"numero_cnj":   "5002430-32.2026.8.21.0141",
	}).AssertOK()

	if !strings.Contains(respOK.Body, `"ok":true`) || !strings.Contains(respOK.Body, `"certidao_djen.pdf"`) {
		t.Fatalf("esperava documento importado no GED, obteve: %s", respOK.Body)
	}

	// Confirma que o processo foi criado na carteira e o documento aparece no GED e na Carteira
	procCriado, err := model.Query[models.ProcessoJuridico]().
		WhereEq("cliente_id", cli.ID).
		WhereEq("numero_cnj", "5002430-32.2026.8.21.0141").
		First(ctx)
	if err != nil {
		t.Fatalf("esperava processo criado na carteira ao importar documento, err=%v", err)
	}

	carteiraPage := client.ActingAs(&user).Get(fmt.Sprintf("/portal/processos/%d", procCriado.ID)).AssertOK()
	if !strings.Contains(carteiraPage.Body, "Certidão DJEN Importada") {
		t.Fatalf("documento importado deveria aparecer na ficha da carteira")
	}
	gedPage := client.ActingAs(&user).Get("/portal/ged").AssertOK()
	if !strings.Contains(gedPage.Body, "Certidão DJEN Importada") {
		t.Fatalf("documento importado deveria aparecer em /portal/ged")
	}
}
