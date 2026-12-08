package actions

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"

	"go.laravel.com/mail"

	"app/models"
	"app/support/vault"
)

type ConfiguracaoSMTP struct {
	Host           string
	Port           int
	Usuario        string
	Senha          string
	Criptografia   string // "tls", "starttls", "none"
	RemetenteEmail string
	RemetenteNome  string
}

func NormalizarCriptografiaSMTP(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "tls", "ssl", "smtps":
		return "tls"
	case "none", "nenhuma", "plain":
		return "none"
	default:
		return "starttls"
	}
}

func ResolverSMTPSistema(ctx context.Context) (*ConfiguracaoSMTP, error) {
	cfg := ObterConfiguracaoSistema(ctx)
	if !cfg.SmtpAtivo || strings.TrimSpace(cfg.SmtpHost) == "" {
		return nil, nil
	}
	senha, err := vault.DecifrarTexto(ctx, cfg.SmtpSenhaCifrada)
	if err != nil {
		return nil, err
	}
	port := int(cfg.SmtpPort)
	if port <= 0 {
		port = 587
	}
	remetenteEmail := strings.TrimSpace(cfg.SmtpRemetenteEmail)
	if remetenteEmail == "" {
		remetenteEmail = strings.TrimSpace(cfg.SmtpUsuario)
	}
	remetenteNome := strings.TrimSpace(cfg.SmtpRemetenteNome)
	if remetenteNome == "" {
		remetenteNome = "Robô Jurídico"
	}
	return &ConfiguracaoSMTP{
		Host:           strings.TrimSpace(cfg.SmtpHost),
		Port:           port,
		Usuario:        strings.TrimSpace(cfg.SmtpUsuario),
		Senha:          senha,
		Criptografia:   NormalizarCriptografiaSMTP(cfg.SmtpCriptografia),
		RemetenteEmail: remetenteEmail,
		RemetenteNome:  remetenteNome,
	}, nil
}

func ResolverSMTPCliente(ctx context.Context, cli models.Cliente) (*ConfiguracaoSMTP, error) {
	if cli.AlertaSmtpProprio && strings.TrimSpace(cli.AlertaSmtpHost) != "" {
		senha, err := vault.DecifrarTexto(ctx, cli.AlertaSmtpSenhaCifrada)
		if err != nil {
			return nil, err
		}
		port := int(cli.AlertaSmtpPort)
		if port <= 0 {
			port = 587
		}
		remEmail := strings.TrimSpace(cli.AlertaSmtpRemetenteEmail)
		if remEmail == "" {
			remEmail = strings.TrimSpace(cli.AlertaSmtpUsuario)
		}
		if remEmail == "" {
			remEmail = strings.TrimSpace(cli.Email)
		}
		remNome := strings.TrimSpace(cli.AlertaSmtpRemetenteNome)
		if remNome == "" {
			remNome = strings.TrimSpace(cli.WhitelabelNome)
		}
		if remNome == "" {
			remNome = strings.TrimSpace(cli.Nome)
		}
		return &ConfiguracaoSMTP{
			Host:           strings.TrimSpace(cli.AlertaSmtpHost),
			Port:           port,
			Usuario:        strings.TrimSpace(cli.AlertaSmtpUsuario),
			Senha:          senha,
			Criptografia:   NormalizarCriptografiaSMTP(cli.AlertaSmtpCriptografia),
			RemetenteEmail: remEmail,
			RemetenteNome:  remNome,
		}, nil
	}
	return ResolverSMTPSistema(ctx)
}

// EnviarEmailSistema usa o SMTP configurado pelo Admin quando ativo; caso contrário usa mail.Send (.env).
func EnviarEmailSistema(ctx context.Context, msg mail.Message) error {
	smtpCfg, err := ResolverSMTPSistema(ctx)
	if err != nil {
		return err
	}
	if smtpCfg != nil {
		return EnviarViaSMTP(ctx, *smtpCfg, msg)
	}
	return mail.Send(ctx, msg)
}

// EnviarEmailClienteOuSistema usa o SMTP próprio do cliente (se habilitado) e cai para o SMTP do sistema/.env.
func EnviarEmailClienteOuSistema(ctx context.Context, cli models.Cliente, msg mail.Message) error {
	smtpCfg, err := ResolverSMTPCliente(ctx, cli)
	if err != nil {
		return err
	}
	if smtpCfg != nil {
		return EnviarViaSMTP(ctx, *smtpCfg, msg)
	}
	return mail.Send(ctx, msg)
}

func EnviarViaSMTP(ctx context.Context, cfg ConfiguracaoSMTP, msg mail.Message) error {
	host := strings.TrimSpace(cfg.Host)
	if host == "" {
		return errors.New("servidor SMTP não informado")
	}
	port := cfg.Port
	if port <= 0 {
		port = 587
	}
	fromEmail := strings.TrimSpace(cfg.RemetenteEmail)
	if fromEmail == "" {
		fromEmail = strings.TrimSpace(cfg.Usuario)
	}
	if !strings.Contains(fromEmail, "@") {
		return errors.New("e-mail remetente SMTP inválido")
	}
	if len(msg.To) == 0 {
		return errors.New("nenhum destinatário informado")
	}

	toEmails := make([]string, 0, len(msg.To))
	toHeader := make([]string, 0, len(msg.To))
	for _, r := range msg.To {
		em := strings.TrimSpace(r.Email)
		if em == "" {
			continue
		}
		toEmails = append(toEmails, em)
		if strings.TrimSpace(r.Name) != "" {
			toHeader = append(toHeader, fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", r.Name), em))
		} else {
			toHeader = append(toHeader, em)
		}
	}
	if len(toEmails) == 0 {
		return errors.New("nenhum e-mail destinatário válido")
	}

	rawPayload := montarMensagemMIME(cfg.RemetenteNome, fromEmail, toHeader, msg)
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	cripto := NormalizarCriptografiaSMTP(cfg.Criptografia)
	if port == 587 && cripto == "tls" {
		cripto = "starttls"
	} else if port == 465 && cripto == "starttls" {
		cripto = "tls"
	}

	dialer := &net.Dialer{Timeout: 12 * time.Second}
	var conn net.Conn
	var err error
	if cripto == "tls" {
		tlsCfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: tlsCfg}).DialContext(ctx, "tcp", addr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("falha ao conectar ao SMTP %s: %w", addr, err)
	}
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))

	cli, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("falha no handshake SMTP: %w", err)
	}
	defer func() { _ = cli.Close() }()

	if cripto == "starttls" {
		if ok, _ := cli.Extension("STARTTLS"); ok {
			if err := cli.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("falha ao negociar STARTTLS: %w", err)
			}
		}
	}

	if strings.TrimSpace(cfg.Usuario) != "" {
		auth := smtp.PlainAuth("", strings.TrimSpace(cfg.Usuario), cfg.Senha, host)
		if err := cli.Auth(auth); err != nil {
			return fmt.Errorf("autenticação SMTP recusada: %w", err)
		}
	}

	if err := cli.Mail(fromEmail); err != nil {
		return fmt.Errorf("remetente SMTP recusado: %w", err)
	}
	for _, rcpt := range toEmails {
		if err := cli.Rcpt(rcpt); err != nil {
			return fmt.Errorf("destinatário SMTP recusado (%s): %w", rcpt, err)
		}
	}

	wc, err := cli.Data()
	if err != nil {
		return fmt.Errorf("erro ao iniciar DATA no SMTP: %w", err)
	}
	if _, err := wc.Write(rawPayload); err != nil {
		_ = wc.Close()
		return fmt.Errorf("erro ao gravar corpo no SMTP: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("erro ao finalizar envio SMTP: %w", err)
	}
	_ = cli.Quit()
	return nil
}

func montarMensagemMIME(fromName, fromEmail string, toHeaders []string, msg mail.Message) []byte {
	var buf bytes.Buffer
	fromHeader := fromEmail
	if strings.TrimSpace(fromName) != "" {
		fromHeader = fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", fromName), fromEmail)
	}
	boundary := fmt.Sprintf("rj-alt-%d", time.Now().UnixNano())

	buf.WriteString("From: " + fromHeader + "\r\n")
	buf.WriteString("To: " + strings.Join(toHeaders, ", ") + "\r\n")
	buf.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", msg.Subject) + "\r\n")
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Date: " + time.Now().UTC().Format(time.RFC1123Z) + "\r\n")
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary))

	textBody := msg.Text
	if textBody == "" {
		textBody = "Atualização do sistema."
	}
	buf.WriteString("--" + boundary + "\r\n")
	buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	buf.WriteString(base64.StdEncoding.EncodeToString([]byte(textBody)))
	buf.WriteString("\r\n")

	if strings.TrimSpace(msg.HTML) != "" {
		buf.WriteString("--" + boundary + "\r\n")
		buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		buf.WriteString(base64.StdEncoding.EncodeToString([]byte(msg.HTML)))
		buf.WriteString("\r\n")
	}

	buf.WriteString("--" + boundary + "--\r\n")
	return buf.Bytes()
}
