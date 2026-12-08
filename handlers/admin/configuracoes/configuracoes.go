package configuracoes

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/vault"
)

type updateSistemaInput struct {
	Timezone            string `json:"timezone"`
	FormatoData         string `json:"formato_data"`
	FormatoHora         string `json:"formato_hora"`
	ExibirSiglaFuso     bool   `json:"exibir_sigla_fuso"`
	OffsetMinutosAjuste int64  `json:"offset_minutos_ajuste"`
}

func Show(r *web.Request) *web.Response {
	cfg := actions.ObterConfiguracaoSistema(r)
	agoraUTC := time.Now().UTC()
	preview := actions.FormatarDataHoraAdmin(r, agoraUTC)

	return inertia.Render("Admin/Configuracoes", inertia.Props{
		"config":       cfg,
		"temSmtpSenha": cfg.SmtpSenhaCifrada != "",
		"timezones":    actions.TimezonesDisponiveis,
		"previewAgora": preview,
		"horaServidor": agoraUTC.Format(time.RFC3339),
	})
}

func Update(r *web.Request) *web.Response {
	input, err := r.Bind[updateSistemaInput]()
	if err != nil {
		return web.Fail(err)
	}

	tz := strings.TrimSpace(input.Timezone)
	if tz == "" {
		tz = "America/Sao_Paulo"
	}
	if _, lErr := time.LoadLocation(tz); lErr != nil {
		r.Session().Flash("erro", "Fuso horário inválido. Selecione um fuso horário IANA válido.")
		return web.RedirectRoute("admin.configuracoes.show")
	}

	offset := input.OffsetMinutosAjuste
	if offset < -720 {
		offset = -720
	} else if offset > 720 {
		offset = 720
	}

	cfg, findErr := model.Query[models.ConfiguracaoSistema]().OrderBy("id").First(r)
	isNew := db.IsNotFound(findErr)
	if findErr != nil && !isNew {
		return web.Fail(findErr)
	}

	cfg.Timezone = tz
	cfg.FormatoData = actions.NormalizarFormatoData(input.FormatoData)
	cfg.FormatoHora = actions.NormalizarFormatoHora(input.FormatoHora)
	cfg.ExibirSiglaFuso = input.ExibirSiglaFuso
	cfg.OffsetMinutosAjuste = offset

	if isNew {
		if err := model.Create(r, &cfg); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Save(r, &cfg); err != nil {
			return web.Fail(err)
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"configuracoes_sistema_atualizadas",
		"configuracoes_sistema",
		fmt.Sprintf("Data e hora configuradas (timezone=%s, formato=%s %s, offset=%dmin)", cfg.Timezone, cfg.FormatoData, cfg.FormatoHora, cfg.OffsetMinutosAjuste),
		r.IP(),
	)

	r.Session().Flash("toast", "Ajustes de data, hora e fuso horário salvos com sucesso. Os relatórios já utilizam o novo horário.")
	return web.RedirectRoute("admin.configuracoes.show")
}

type updateSMTPInput struct {
	SmtpAtivo          bool   `json:"smtp_ativo"`
	SmtpHost           string `json:"smtp_host"`
	SmtpPort           int64  `json:"smtp_port"`
	SmtpUsuario        string `json:"smtp_usuario"`
	SmtpSenha          string `json:"smtp_senha"`
	SmtpCriptografia   string `json:"smtp_criptografia"`
	SmtpRemetenteEmail string `json:"smtp_remetente_email"`
	SmtpRemetenteNome  string `json:"smtp_remetente_nome"`
}

func UpdateSMTP(r *web.Request) *web.Response {
	input, err := r.Bind[updateSMTPInput]()
	if err != nil {
		return web.Fail(err)
	}

	cfg, findErr := model.Query[models.ConfiguracaoSistema]().OrderBy("id").First(r)
	isNew := db.IsNotFound(findErr)
	if findErr != nil && !isNew {
		return web.Fail(findErr)
	}
	if isNew {
		cfg = actions.DefaultConfiguracaoSistema()
	}

	port := input.SmtpPort
	if port <= 0 || port > 65535 {
		port = 587
	}
	cfg.SmtpAtivo = input.SmtpAtivo
	cfg.SmtpHost = strings.TrimSpace(input.SmtpHost)
	cfg.SmtpPort = port
	cfg.SmtpUsuario = strings.TrimSpace(input.SmtpUsuario)
	cfg.SmtpCriptografia = actions.NormalizarCriptografiaSMTP(input.SmtpCriptografia)
	if port == 587 && cfg.SmtpCriptografia == "tls" {
		cfg.SmtpCriptografia = "starttls"
	} else if port == 465 && cfg.SmtpCriptografia == "starttls" {
		cfg.SmtpCriptografia = "tls"
	}
	cfg.SmtpRemetenteEmail = strings.TrimSpace(input.SmtpRemetenteEmail)
	cfg.SmtpRemetenteNome = strings.TrimSpace(input.SmtpRemetenteNome)
	if cfg.SmtpRemetenteNome == "" {
		cfg.SmtpRemetenteNome = "Robô Jurídico"
	}

	if strings.TrimSpace(input.SmtpSenha) != "" {
		cifrada, cErr := vault.CifrarTexto(r, input.SmtpSenha)
		if cErr != nil {
			return web.Fail(cErr)
		}
		cfg.SmtpSenhaCifrada = cifrada
	}

	if isNew {
		if err := model.Create(r, &cfg); err != nil {
			return web.Fail(err)
		}
	} else {
		if err := model.Save(r, &cfg); err != nil {
			return web.Fail(err)
		}
	}

	actions.RegistrarEvento(
		r,
		models.CurrentUser(r),
		"configuracoes_smtp_atualizadas",
		"configuracoes_sistema",
		fmt.Sprintf("SMTP do sistema atualizado (ativo=%v, host=%s:%d)", cfg.SmtpAtivo, cfg.SmtpHost, cfg.SmtpPort),
		r.IP(),
	)

	r.Session().Flash("toast", "Configurações SMTP do sistema salvas com criptografia AES-256.")
	return web.RedirectRoute("admin.configuracoes.show")
}

func TestarSMTP(r *web.Request) *web.Response {
	var input struct {
		EmailDestino string `json:"email_destino"`
	}
	_ = r.BindInto(&input)

	dest := strings.TrimSpace(input.EmailDestino)
	if dest == "" {
		if u := models.CurrentUser(r); u != nil {
			dest = u.Email
		}
	}
	if !strings.Contains(dest, "@") {
		r.Session().Flash("erro", "Informe um e-mail válido para receber o teste SMTP.")
		return web.RedirectRoute("admin.configuracoes.show")
	}

	smtpCfg, err := actions.ResolverSMTPSistema(r)
	if err != nil {
		r.Session().Flash("erro", "Falha ao ler configuração SMTP do sistema: "+err.Error())
		return web.RedirectRoute("admin.configuracoes.show")
	}
	if smtpCfg == nil {
		r.Session().Flash("erro", "O SMTP Global do Sistema está desativado ou sem servidor configurado. Marque 'SMTP Global Ativo', salve as configurações e tente testar novamente.")
		return web.RedirectRoute("admin.configuracoes.show")
	}

	err = actions.EnviarViaSMTP(r, *smtpCfg, mail.Message{
		To:      []mail.Address{{Email: dest}},
		Subject: "[Teste SMTP] Robô Jurídico — E-mail do Sistema",
		Text:    "Este é um e-mail de validação das configurações SMTP globais do sistema.",
		HTML:    `<div style="font-family:sans-serif;padding:20px;"><h2>Teste SMTP do Sistema</h2><p>Configuração SMTP global validada com sucesso.</p></div>`,
	})
	if err != nil {
		r.Session().Flash("erro", "Falha no envio de teste SMTP: "+err.Error())
		return web.RedirectRoute("admin.configuracoes.show")
	}

	r.Session().Flash("toast", fmt.Sprintf("E-mail de teste SMTP enviado para %s.", dest))
	return web.RedirectRoute("admin.configuracoes.show")
}
