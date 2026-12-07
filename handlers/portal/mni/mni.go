package mni

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	mnifonte "app/juridico/fontes/mni"
	"app/models"
	"app/services"
	"app/support/vault"
)

type credencialDTO struct {
	ID               int64   `json:"id"`
	Tribunal         string  `json:"tribunal"`
	Sistema          string  `json:"sistema"`
	EndpointWSDL     string  `json:"endpoint_wsdl"`
	ModoAutenticacao string  `json:"modo_autenticacao"`
	IDConsultante    string  `json:"id_consultante"`
	TemSenhaMNI      bool    `json:"tem_senha_mni"`
	TemCertificadoA1 bool    `json:"tem_certificado_a1"`
	CertTitular      string  `json:"cert_titular"`
	CertEmissor      string  `json:"cert_emissor"`
	CertValidoAte    *string `json:"cert_valido_ate"`
	CertExpirando    bool    `json:"cert_expirando"`
	Ativo            bool    `json:"ativo"`
	UltimoTesteEm    *string `json:"ultimo_teste_em"`
	UltimoTesteOK    bool    `json:"ultimo_teste_ok"`
	UltimoTesteMsg   string  `json:"ultimo_teste_msg"`
}

func toDTO(c models.CredencialTribunal) credencialDTO {
	var validoStr *string
	expirando := false
	if c.CertValidoAte != nil {
		s := c.CertValidoAte.Format("02/01/2006")
		validoStr = &s
		if time.Until(*c.CertValidoAte) < 30*24*time.Hour {
			expirando = true
		}
	}
	var testeStr *string
	if c.UltimoTesteEm != nil {
		s := c.UltimoTesteEm.Format("02/01/2006 15:04")
		testeStr = &s
	}

	ep := c.EndpointWSDL
	if ep == "" {
		if op, ok := mnifonte.BuscarOpcaoTribunal(c.Tribunal); ok {
			ep = op.EndpointPrincipal
		}
	}

	return credencialDTO{
		ID:               c.ID,
		Tribunal:         c.Tribunal,
		Sistema:          c.Sistema,
		EndpointWSDL:     ep,
		ModoAutenticacao: c.ModoAutenticacao,
		IDConsultante:    c.IDConsultante,
		TemSenhaMNI:      c.TemSenhaMNI(),
		TemCertificadoA1: c.TemCertificadoA1(),
		CertTitular:      c.CertTitular,
		CertEmissor:      c.CertEmissor,
		CertValidoAte:    validoStr,
		CertExpirando:    expirando,
		Ativo:            c.Ativo,
		UltimoTesteEm:    testeStr,
		UltimoTesteOK:    c.UltimoTesteOK,
		UltimoTesteMsg:   c.UltimoTesteMsg,
	}
}

func resolveClienteMNI(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}
	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}
	if !cliente.MNIHabilitado {
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return cliente, nil
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveClienteMNI(r)
	if fail != nil {
		return fail
	}

	lista, err := model.Query[models.CredencialTribunal]().
		WhereEq("cliente_id", cliente.ID).
		OrderBy("tribunal").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	dtos := make([]credencialDTO, 0, len(lista))
	for _, item := range lista {
		dtos = append(dtos, toDTO(item))
	}

	return inertia.Render("Portal/CredenciaisTribunais", inertia.Props{
		"cliente":     cliente,
		"credenciais": dtos,
		"catalogo":    mnifonte.CatalogoTribunais(),
	})
}

func Store(r *web.Request) *web.Response {
	cliente, fail := resolveClienteMNI(r)
	if fail != nil {
		return fail
	}

	var (
		tribunal, sistema, endpointWSDL, modo, idConsultante, senhaMNI, pfxSenha string
		pfxBytes                                                                 []byte
	)

	ct := r.Request.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.Request.ParseMultipartForm(4 << 20); err != nil {
			r.Session().Flash("erro", "Arquivo muito grande (máximo 4 MB).")
			return web.RedirectRoute("portal.mni.index")
		}
		tribunal = r.Request.FormValue("tribunal")
		sistema = r.Request.FormValue("sistema")
		endpointWSDL = r.Request.FormValue("endpoint_wsdl")
		modo = r.Request.FormValue("modo_autenticacao")
		idConsultante = r.Request.FormValue("id_consultante")
		senhaMNI = r.Request.FormValue("senha_mni")
		pfxSenha = r.Request.FormValue("pfx_senha")

		if file, header, err := r.Request.FormFile("pfx_file"); err == nil {
			defer file.Close()
			if header.Size > 3<<20 {
				r.Session().Flash("erro", "O certificado A1 (.pfx/.p12) deve ter no máximo 3 MB.")
				return web.RedirectRoute("portal.mni.index")
			}
			ext := strings.ToLower(filepath.Ext(header.Filename))
			if ext != ".pfx" && ext != ".p12" {
				r.Session().Flash("erro", "Envie um arquivo de Certificado Digital A1 com extensão .pfx ou .p12.")
				return web.RedirectRoute("portal.mni.index")
			}
			data, readErr := io.ReadAll(io.LimitReader(file, 3<<20))
			if readErr != nil {
				r.Session().Flash("erro", "Falha ao ler arquivo .pfx enviado.")
				return web.RedirectRoute("portal.mni.index")
			}
			pfxBytes = data
		}
	} else {
		var body struct {
			Tribunal         string `json:"tribunal"`
			Sistema          string `json:"sistema"`
			EndpointWSDL     string `json:"endpoint_wsdl"`
			ModoAutenticacao string `json:"modo_autenticacao"`
			IDConsultante    string `json:"id_consultante"`
			SenhaMNI         string `json:"senha_mni"`
			PfxSenha         string `json:"pfx_senha"`
		}
		if err := r.BindInto(&body); err == nil {
			tribunal = body.Tribunal
			sistema = body.Sistema
			endpointWSDL = body.EndpointWSDL
			modo = body.ModoAutenticacao
			idConsultante = body.IDConsultante
			senhaMNI = body.SenhaMNI
			pfxSenha = body.PfxSenha
		}
	}

	tribunal = strings.ToUpper(strings.TrimSpace(tribunal))
	if tribunal == "" || len(tribunal) > 12 {
		r.Session().Flash("erro", "Informe a sigla do tribunal (ex: TJRS, TRF4, TJDFT).")
		return web.RedirectRoute("portal.mni.index")
	}

	switch modo {
	case models.ModoMNIAutenticacaoSenha, models.ModoMNIAutenticacaoCertificadoA1, models.ModoMNIAutenticacaoAmbos:
	default:
		modo = models.ModoMNIAutenticacaoSenha
	}

	sistema = strings.ToLower(strings.TrimSpace(sistema))
	if sistema == "" {
		if op, ok := mnifonte.BuscarOpcaoTribunal(tribunal); ok {
			sistema = op.Sistema
		} else {
			sistema = "eproc"
		}
	}

	endpointWSDL = strings.TrimSpace(endpointWSDL)
	if endpointWSDL == "" {
		if op, ok := mnifonte.BuscarOpcaoTribunal(tribunal); ok {
			endpointWSDL = op.EndpointPrincipal
		}
	}
	if endpointWSDL == "" {
		r.Session().Flash("erro", "Informe o endpoint WSDL/SOAP MNI 2.2.2 do tribunal.")
		return web.RedirectRoute("portal.mni.index")
	}

	existente, errFind := model.Query[models.CredencialTribunal]().
		WhereEq("cliente_id", cliente.ID).
		WhereEq("tribunal", tribunal).
		First(r)
	jaExiste := errFind == nil && existente.ID > 0

	cred := existente
	if !jaExiste {
		cred = models.CredencialTribunal{
			ClienteID: cliente.ID,
			Tribunal:  tribunal,
			Ativo:     true,
		}
	}

	cred.Sistema = sistema
	cred.EndpointWSDL = endpointWSDL
	cred.ModoAutenticacao = modo
	cred.IDConsultante = strings.TrimSpace(idConsultante)

	if senhaMNI != "" {
		cifrada, err := vault.CifrarTexto(r, senhaMNI)
		if err != nil {
			return web.Fail(err)
		}
		cred.SenhaCifrada = cifrada
	}

	if len(pfxBytes) > 0 {
		info, err := vault.ExtrairCertificadoA1(pfxBytes, pfxSenha)
		if err != nil {
			r.Session().Flash("erro", err.Error())
			return web.RedirectRoute("portal.mni.index")
		}
		pfxCifrado, err := vault.CifrarBytes(r, pfxBytes)
		if err != nil {
			return web.Fail(err)
		}
		pfxSenhaCifrada, err := vault.CifrarTexto(r, pfxSenha)
		if err != nil {
			return web.Fail(err)
		}
		cred.PfxCifrado = pfxCifrado
		cred.PfxSenhaCifrada = pfxSenhaCifrada
		cred.CertTitular = info.Titular
		cred.CertEmissor = info.Emissor
		valAte := info.ValidoAte
		cred.CertValidoAte = &valAte
	}

	if (modo == models.ModoMNIAutenticacaoCertificadoA1 || modo == models.ModoMNIAutenticacaoAmbos) && cred.PfxCifrado == "" {
		r.Session().Flash("erro", "Envie o arquivo de Certificado Digital A1 (.pfx/.p12) e informe a senha do certificado.")
		return web.RedirectRoute("portal.mni.index")
	}
	if (modo == models.ModoMNIAutenticacaoSenha || modo == models.ModoMNIAutenticacaoAmbos) && (cred.IDConsultante == "" || cred.SenhaCifrada == "") {
		r.Session().Flash("erro", "Informe o CPF/Login do consultante e a senha MNI do tribunal.")
		return web.RedirectRoute("portal.mni.index")
	}

	if err := model.Save(r, &cred); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Credencial MNI 2.2.2 ("+tribunal+") salva com criptografia AES-256 no cofre.")
	return web.RedirectRoute("portal.mni.index")
}

func Test(r *web.Request) *web.Response {
	cliente, fail := resolveClienteMNI(r)
	if fail != nil {
		return fail
	}

	cred, ok := carregarCredencialDoCliente(r, cliente.ID)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	now := time.Now().UTC()
	cred.UltimoTesteEm = &now

	exec, err := actions.MontarCredencialExecucaoMNI(r, cred)
	if err != nil {
		cred.UltimoTesteOK = false
		cred.UltimoTesteMsg = err.Error()
		_ = model.Save(r, &cred)
		r.Session().Flash("erro", "Falha na credencial "+cred.Tribunal+": "+err.Error())
		return web.RedirectRoute("portal.mni.index")
	}

	msg, errTest := services.From(r).MNI.TestarEndpoint(r, exec)
	if errTest != nil {
		cred.UltimoTesteOK = false
		cred.UltimoTesteMsg = errTest.Error()
		_ = model.Save(r, &cred)
		r.Session().Flash("erro", "Teste MNI "+cred.Tribunal+": "+errTest.Error())
		return web.RedirectRoute("portal.mni.index")
	}

	cred.UltimoTesteOK = true
	cred.UltimoTesteMsg = msg
	_ = model.Save(r, &cred)
	r.Session().Flash("toast", cred.Tribunal+": "+msg)
	return web.RedirectRoute("portal.mni.index")
}

func Toggle(r *web.Request) *web.Response {
	cliente, fail := resolveClienteMNI(r)
	if fail != nil {
		return fail
	}
	cred, ok := carregarCredencialDoCliente(r, cliente.ID)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	cred.Ativo = !cred.Ativo
	if err := model.Save(r, &cred); err != nil {
		return web.Fail(err)
	}
	estado := "ativada"
	if !cred.Ativo {
		estado = "pausada"
	}
	r.Session().Flash("toast", "Credencial MNI do "+cred.Tribunal+" "+estado+".")
	return web.RedirectRoute("portal.mni.index")
}

func Destroy(r *web.Request) *web.Response {
	cliente, fail := resolveClienteMNI(r)
	if fail != nil {
		return fail
	}
	cred, ok := carregarCredencialDoCliente(r, cliente.ID)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	if _, err := db.Exec(r, `DELETE FROM credenciais_tribunais WHERE id = ? AND cliente_id = ?`, cred.ID, cliente.ID); err != nil {
		return web.Fail(err)
	}
	r.Session().Flash("toast", "Credencial MNI do "+cred.Tribunal+" removida permanentemente do cofre.")
	return web.RedirectRoute("portal.mni.index")
}

func carregarCredencialDoCliente(r *web.Request, clienteID int64) (models.CredencialTribunal, bool) {
	id, err := strconv.ParseInt(r.PathValue("credencial"), 10, 64)
	if err != nil || id <= 0 {
		return models.CredencialTribunal{}, false
	}
	cred, err := model.Find[models.CredencialTribunal](r, id)
	if err != nil || cred.ClienteID != clienteID {
		return models.CredencialTribunal{}, false
	}
	return cred, true
}
