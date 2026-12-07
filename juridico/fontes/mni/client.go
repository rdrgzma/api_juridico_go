package mni

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"app/juridico/cnj"
	"app/juridico/domain"
)

type CredencialExecucao struct {
	Tribunal         string
	Sistema          string
	Endpoints        []string
	IDConsultante    string
	SenhaConsultante string
	TLSCert          *tls.Certificate
}

type ClienteMNI struct {
	timeoutPadrao time.Duration
	skipTLSVerify bool // usado apenas em testes locais com httptest.NewTLSServer
}

func NovoClienteMNI(timeout time.Duration) *ClienteMNI {
	if timeout <= 0 {
		timeout = 18 * time.Second
	}
	return &ClienteMNI{timeoutPadrao: timeout}
}

func (c *ClienteMNI) SetInsecureSkipVerifyForTests(skip bool) {
	c.skipTLSVerify = skip
}

func (c *ClienteMNI) buildHTTPClient(cert *tls.Certificate, timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = c.timeoutPadrao
	}
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: c.skipTLSVerify,
	}
	if cert != nil {
		tlsCfg.Certificates = []tls.Certificate{*cert}
	}
	tr := &http.Transport{
		TLSClientConfig:     tlsCfg,
		ForceAttemptHTTP2:   false, // servidores SOAP legados (JBoss/Apache eproc/PJe) operam melhor em HTTP/1.1
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     30 * time.Second,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
}

func xmlEscape(val string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(val))
	return buf.String()
}

func montarEnvelopeConsultarProcesso(idConsultante, senhaConsultante, numeroDigitos string) []byte {
	var authTags strings.Builder
	if strings.TrimSpace(idConsultante) != "" {
		authTags.WriteString("<tip:idConsultante>")
		authTags.WriteString(xmlEscape(strings.TrimSpace(idConsultante)))
		authTags.WriteString("</tip:idConsultante>")
	}
	if senhaConsultante != "" {
		authTags.WriteString("<tip:senhaConsultante>")
		authTags.WriteString(xmlEscape(senhaConsultante))
		authTags.WriteString("</tip:senhaConsultante>")
	}

	envelope := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://www.cnj.jus.br/servico-intercomunicacao-2.2.2/" xmlns:tip="http://www.cnj.jus.br/tipos-servico-intercomunicacao-2.2.2">
  <soapenv:Header/>
  <soapenv:Body>
    <ser:consultarProcesso>%s
      <tip:numeroProcesso>%s</tip:numeroProcesso>
      <tip:movimentos>true</tip:movimentos>
      <tip:incluirCabecalho>true</tip:incluirCabecalho>
      <tip:incluirDocumentos>false</tip:incluirDocumentos>
    </ser:consultarProcesso>
  </soapenv:Body>
</soapenv:Envelope>`, authTags.String(), xmlEscape(numeroDigitos))

	return []byte(envelope)
}

// ConsultarProcesso executa `consultarProcesso` via protocolo oficial CNJ MNI 2.2.2 (SOAP 1.1 + mTLS A1 e/ou senha MNI),
// percorrendo os endpoints configurados (ex: 1º Grau e fallback automático 2º Grau no eproc/PJe).
func (c *ClienteMNI) ConsultarProcesso(ctx context.Context, cred CredencialExecucao, numero string) (*domain.Processo, error) {
	procCNJ := cnj.Parse(numero)
	if !procCNJ.Valido {
		return nil, domain.ErrNumeroInvalido
	}
	if len(cred.Endpoints) == 0 {
		return nil, errors.New("nenhum endpoint MNI 2.2.2 configurado para este tribunal")
	}

	soapPayload := montarEnvelopeConsultarProcesso(cred.IDConsultante, cred.SenhaConsultante, procCNJ.Digitos)
	httpCli := c.buildHTTPClient(cred.TLSCert, c.timeoutPadrao)

	var ultimoErro error
	for idx, endpoint := range cred.Endpoints {
		ep := strings.TrimSpace(endpoint)
		if ep == "" {
			continue
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, bytes.NewReader(soapPayload))
		if err != nil {
			ultimoErro = err
			continue
		}
		req.Header.Set("Content-Type", "text/xml; charset=utf-8")
		req.Header.Set("SOAPAction", `""`)
		req.Header.Set("User-Agent", "Intercomunicacao-MNI/2.2.2")

		resp, err := httpCli.Do(req)
		if err != nil {
			ultimoErro = fmt.Errorf("falha de conexão MNI (%s): %w", cred.Tribunal, err)
			continue
		}

		bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			ultimoErro = readErr
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return nil, fmt.Errorf("autenticação recusada pelo WebService MNI do %s (HTTP %d)", cred.Tribunal, resp.StatusCode)
		}

		grauPadrao := "G1"
		if idx > 0 || strings.Contains(strings.ToLower(ep), "2g") || strings.Contains(strings.ToLower(ep), "2grau") {
			grauPadrao = "G2"
		}

		proc, naoEncontrado, errParse := ParseConsultarProcessoXML(bodyBytes, procCNJ, grauPadrao)
		if errParse != nil {
			if resp.StatusCode >= 500 {
				ultimoErro = fmt.Errorf("erro HTTP %d no MNI %s: %w", resp.StatusCode, cred.Tribunal, errParse)
				continue
			}
			ultimoErro = errParse
			continue
		}
		if naoEncontrado {
			// Tenta próximo endpoint (ex: 2º Grau) antes de concluir que não existe
			continue
		}
		if proc != nil {
			return proc, nil
		}
	}

	if ultimoErro != nil {
		return nil, ultimoErro
	}
	return nil, nil
}

// TestarEndpoint valida handshake TLS/mTLS (Certificado A1) e disponibilidade do descritor WSDL MNI 2.2.2 do tribunal.
func (c *ClienteMNI) TestarEndpoint(ctx context.Context, cred CredencialExecucao) (string, error) {
	if len(cred.Endpoints) == 0 || strings.TrimSpace(cred.Endpoints[0]) == "" {
		return "", errors.New("informe o endpoint WSDL/SOAP do tribunal")
	}
	ep := strings.TrimSpace(cred.Endpoints[0])
	wsdlURL := ep
	if !strings.Contains(strings.ToLower(wsdlURL), "wsdl") {
		if strings.Contains(wsdlURL, "?") {
			wsdlURL += "&wsdl"
		} else {
			wsdlURL += "?wsdl"
		}
	}

	httpCli := c.buildHTTPClient(cred.TLSCert, 10*time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wsdlURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Intercomunicacao-MNI/2.2.2")

	ini := time.Now()
	resp, err := httpCli.Do(req)
	dur := time.Since(ini).Milliseconds()
	if err != nil {
		return "", fmt.Errorf("falha ao conectar ao endpoint MNI (%dms): %w", dur, err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	_ = resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", fmt.Errorf("endpoint MNI exigiu credencial/certificado diferente (HTTP %d em %dms)", resp.StatusCode, dur)
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("endpoint MNI retornou HTTP %d (%dms)", resp.StatusCode, dur)
	}

	lower := strings.ToLower(string(body))
	if strings.Contains(lower, "definitions") || strings.Contains(lower, "consultarprocesso") || strings.Contains(lower, "intercomunicacao") {
		modo := "TLS padrão"
		if cred.TLSCert != nil {
			modo = "mTLS com Certificado A1"
		}
		return fmt.Sprintf("WSDL MNI 2.2.2 validado com sucesso via %s (%dms).", modo, dur), nil
	}

	return fmt.Sprintf("Conexão HTTPS estabelecida com o endpoint MNI (HTTP %d em %dms).", resp.StatusCode, dur), nil
}
