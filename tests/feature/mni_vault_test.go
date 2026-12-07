package feature_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"software.sslmate.com/src/go-pkcs12"

	"app/models"
	"app/services"
	"app/support/vault"
	"app/tests"
)

func gerarPFXTesteA1(t *testing.T, senha string) []byte {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(20261207),
		Subject: pkix.Name{
			CommonName:   "MARIA SILVA ADVOGADA:12345678900",
			Organization: []string{"OAB ICP-Brasil"},
		},
		Issuer: pkix.Name{
			CommonName: "AC OAB G3 ICP-Brasil",
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(derBytes)
	if err != nil {
		t.Fatal(err)
	}
	pfxData, err := pkcs12.Modern.Encode(priv, cert, nil, senha)
	if err != nil {
		t.Fatal(err)
	}
	return pfxData
}

func TestMNICofreA1mTLSTJRSSemDataJud(t *testing.T) {
	const (
		cnjTJRSFormatado = "5002430-32.2026.8.21.0141"
		cnjTJRSDigitos   = "50024303220268210141"
		senhaPFX         = "CertA1#Segredo2026"
		senhaMNI         = "Eproc#Adv2026"
	)

	// 1. DataJud simulando fila 429 lotada no TJRS e DJEN sem publicações (count: 0)
	djLotado := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"type":"es_rejected_execution_exception"},"status":429}`))
	}))
	defer djLotado.Close()

	djenVazio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"items":[]}`))
	}))
	defer djenVazio.Close()

	// 2. Servidor SOAP MNI 2.2.2 com mTLS exigindo Certificado Digital A1 do advogado
	var (
		mniCalls       atomic.Int32
		recebeuCertA1  atomic.Bool
	)
	mniServer := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.Contains(r.URL.RawQuery, "wsdl") {
			w.Header().Set("Content-Type", "text/xml; charset=utf-8")
			_, _ = w.Write([]byte(`<?xml version="1.0"?><definitions name="servico-intercomunicacao-2.2.2"></definitions>`))
			return
		}

		mniCalls.Add(1)
		if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
			if strings.Contains(r.TLS.PeerCertificates[0].Subject.CommonName, "MARIA SILVA ADVOGADA") {
				recebeuCertA1.Store(true)
			}
		}

		reqBody, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(reqBody), cnjTJRSDigitos) || !strings.Contains(string(reqBody), senhaMNI) {
			w.WriteHeader(http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SOAP-ENV:Envelope xmlns:SOAP-ENV="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ns1="http://www.cnj.jus.br/servico-intercomunicacao-2.2.2/" xmlns:ns2="http://www.cnj.jus.br/tipos-servico-intercomunicacao-2.2.2">
  <SOAP-ENV:Body>
    <ns1:consultarProcessoResposta>
      <ns2:sucesso>true</ns2:sucesso>
      <ns2:mensagem>Consulta realizada com sucesso no eproc TJRS</ns2:mensagem>
      <ns2:processo>
        <ns2:dadosBasicos numero="50024303220268210141" classeProcessual="7" codigoLocalidade="0141" dataAjuizamento="20260310142000">
          <ns2:polo polo="AT">
            <ns2:parte>
              <ns2:pessoa nome="JOAO DA SILVA" numeroDocumentoPrincipal="11122233344"/>
              <ns2:advogado nome="MARIA SILVA ADVOGADA" inscricao="RS099887" tipoRepresentante="A"/>
            </ns2:parte>
          </ns2:polo>
          <ns2:polo polo="PA">
            <ns2:parte>
              <ns2:pessoa nome="MUNICIPIO DE VIAMAO" numeroDocumentoPrincipal="88000914000101"/>
            </ns2:parte>
          </ns2:polo>
          <ns2:assunto principal="true" codigoNacional="10433">
            <ns2:assuntoLocal codigoAssunto="10433" descricao="Indenização por Dano Material"/>
          </ns2:assunto>
          <ns2:orgaoJulgador codigoOrgao="14101" nomeOrgao="1ª Vara Cível da Comarca de Viamão"/>
          <ns2:valorCausa>45000.00</ns2:valorCausa>
        </ns2:dadosBasicos>
        <ns2:movimento dataHora="20261205163000" identificadorMovimento="2">
          <ns2:movimentoLocal codigoMovimento="12200" descricao="Expedida intimação eletrônica no eproc"/>
          <ns2:complemento>Prazo de 15 dias úteis</ns2:complemento>
        </ns2:movimento>
        <ns2:movimento dataHora="20260310142100" identificadorMovimento="1">
          <ns2:movimentoNacional codigoNacional="26"/>
        </ns2:movimento>
      </ns2:processo>
    </ns1:consultarProcessoResposta>
  </SOAP-ENV:Body>
</SOAP-ENV:Envelope>`))
	}))
	mniServer.TLS = &tls.Config{
		ClientAuth: tls.RequestClientCert,
	}
	mniServer.StartTLS()
	defer mniServer.Close()

	client := tests.New(t)
	ctx := client.Context()
	svcs := services.From(ctx)
	svcs.DataJud.SetBaseURL(djLotado.URL)
	svcs.Comunica.SetBaseURL(djenVazio.URL)
	svcs.MNI.SetInsecureSkipVerifyForTests(true)

	clienteA, userA, keyA := createPortalUserComPerfil(t, client, "adv-mni-a@escritorio.com.br", "segredo123", models.PerfilAmbos, 100)
	_, userB, keyB := createPortalUserComPerfil(t, client, "adv-mni-b@outro.com.br", "segredo123", models.PerfilAPI, 100)

	// Recurso gerenciado por plano/admin: só o clienteA tem o Cofre MNI habilitado
	clienteA.MNIHabilitado = true
	if err := model.Save(ctx, &clienteA); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&userB).Get("/portal/credenciais-tribunais").AssertStatus(http.StatusForbidden)

	// 3. Cadastra Certificado A1 (.pfx) + Senha MNI cifrados com AES-256-GCM no cofre do clienteA
	pfxBytes := gerarPFXTesteA1(t, senhaPFX)
	infoCert, err := vault.ExtrairCertificadoA1(pfxBytes, senhaPFX)
	if err != nil {
		t.Fatalf("falha ao extrair A1 gerado: %v", err)
	}
	pfxCifrado, _ := vault.CifrarBytes(ctx, pfxBytes)
	pfxSenhaCifrada, _ := vault.CifrarTexto(ctx, senhaPFX)
	senhaMNICifrada, _ := vault.CifrarTexto(ctx, senhaMNI)
	valAte := infoCert.ValidoAte

	cred := models.CredencialTribunal{
		ClienteID:        clienteA.ID,
		Tribunal:         "TJRS",
		Sistema:          "eproc",
		EndpointWSDL:     mniServer.URL + "/eproc/ws/controlador_ws.php?srv=intercomunicacao2.2",
		ModoAutenticacao: models.ModoMNIAutenticacaoAmbos,
		IDConsultante:    "12345678900",
		SenhaCifrada:     senhaMNICifrada,
		PfxCifrado:       pfxCifrado,
		PfxSenhaCifrada:  pfxSenhaCifrada,
		CertTitular:      infoCert.Titular,
		CertEmissor:      infoCert.Emissor,
		CertValidoAte:    &valAte,
		Ativo:            true,
	}
	if err := model.Create(ctx, &cred); err != nil {
		t.Fatal(err)
	}

	// Verifica criptografia em repouso no banco (nenhum segredo em texto plano)
	type rawVaultRow struct {
		SenhaCifrada    string `db:"senha_cifrada"`
		PfxSenhaCifrada string `db:"pfx_senha_cifrada"`
	}
	vaultRows, _ := db.Select[rawVaultRow](ctx, `SELECT senha_cifrada, pfx_senha_cifrada FROM credenciais_tribunais WHERE id = ?`, cred.ID)
	if len(vaultRows) != 1 || !strings.HasPrefix(vaultRows[0].SenhaCifrada, "v1:") || strings.Contains(vaultRows[0].SenhaCifrada, senhaMNI) {
		t.Fatalf("esperava senha cifrada com AES-256-GCM (prefixo v1:), obteve %+v", vaultRows)
	}

	// 4. Isolamento entre clientes: clienteB NÃO tem credencial MNI e como DataJud está em 429 (e cache vazio), recebe 503
	client.WithHeader("X-API-Key", keyB).
		GetJSON("/v1/processos/" + cnjTJRSFormatado).
		AssertStatus(http.StatusServiceUnavailable)
	if mniCalls.Load() != 0 {
		t.Fatalf("clienteB sem credencial jamais deveria acionar MNI do clienteA")
	}

	// 5. ClienteA consulta 5002430-32.2026.8.21.0141 -> obtém em tempo real via MNI + mTLS A1 (mesmo com DataJud em 429!)
	client.WithHeader("X-API-Key", keyA).
		GetJSON("/v1/processos/" + cnjTJRSFormatado).
		AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("processo.numero", cnjTJRSFormatado).
		AssertJSONPath("processo.tribunal", "TJRS").
		AssertJSONPath("processo.classe", "Procedimento Comum Cível").
		AssertJSONPath("processo.orgao_julgador", "1ª Vara Cível da Comarca de Viamão").
		AssertJSONPath("processo.titulo", "JOAO DA SILVA × MUNICIPIO DE VIAMAO").
		AssertSee(`"mni"`).
		AssertSee("OAB/RS 99887").
		AssertSee("Expedida intimação eletrônica no eproc")

	if !recebeuCertA1.Load() {
		t.Fatalf("esperava handshake mTLS entregando Certificado Digital A1 ao servidor MNI do TJRS")
	}

	// 6. Tela do Cofre no Portal renderiza sem vazar hashes/segredos cifrados
	client.ActingAs(&userA).
		Get("/portal/credenciais-tribunais").
		AssertOK().
		AssertInertia("Portal/CredenciaisTribunais").
		AssertSee("MARIA SILVA ADVOGADA").
		AssertDontSee(senhaMNI).
		AssertDontSee(senhaPFX)
}
