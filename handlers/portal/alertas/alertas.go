package alertas

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/models"
	"app/support/vault"
)

func resolveClienteAlertas(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}
	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}
	if !cliente.AlertasHabilitados {
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}
	return cliente, nil
}

type processoAlertaRow struct {
	ID                int64  `json:"id" db:"id"`
	NumeroCNJ         string `json:"numero_cnj" db:"numero_cnj"`
	Tribunal          string `json:"tribunal" db:"tribunal"`
	Titulo            string `json:"titulo" db:"titulo"`
	NotificarAdvogado bool   `json:"notificar_advogado" db:"notificar_advogado"`
	NotificarCliente  bool   `json:"notificar_cliente" db:"notificar_cliente"`
	ClienteAdvNome    string `json:"cliente_adv_nome" db:"cliente_adv_nome"`
	ClienteAdvEmail   string `json:"cliente_adv_email" db:"cliente_adv_email"`
}

type alertaHistoricoRow struct {
	ID                  int64   `json:"id" db:"id"`
	NumeroCNJ           string  `json:"numero_cnj" db:"numero_cnj"`
	Canal               string  `json:"canal" db:"canal"`
	DestinatarioTipo    string  `json:"destinatario_tipo" db:"destinatario_tipo"`
	DestinatarioNome    string  `json:"destinatario_nome" db:"destinatario_nome"`
	DestinatarioContato string  `json:"destinatario_contato" db:"destinatario_contato"`
	Resumo              string  `json:"resumo" db:"resumo"`
	DataMovimentacao    string  `json:"data_movimentacao" db:"data_movimentacao"`
	Status              string  `json:"status" db:"status"`
	Tentativas          int     `json:"tentativas" db:"tentativas"`
	AgendadoPara        string  `json:"agendado_para" db:"agendado_para"`
	EnviadoEm           *string `json:"enviado_em" db:"enviado_em"`
	ErroMsg             string  `json:"erro_msg" db:"erro_msg"`
}

func Index(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAlertas(r)
	if fail != nil {
		return fail
	}

	processos, err := db.Select[processoAlertaRow](r, `
		SELECT p.id, p.numero_cnj, p.tribunal, p.titulo, p.notificar_advogado, p.notificar_cliente,
		       COALESCE(ca.nome, '') AS cliente_adv_nome,
		       COALESCE(ca.email, '') AS cliente_adv_email
		FROM processos_juridicos p
		LEFT JOIN clientes_advogado ca ON ca.id = p.cliente_advogado_id
		WHERE p.cliente_id = ?
		ORDER BY p.id DESC
		LIMIT 200
	`, cliente.ID)
	if err != nil {
		return web.Fail(err)
	}

	historico, err := db.Select[alertaHistoricoRow](r, `
		SELECT a.id, COALESCE(p.numero_cnj, '') AS numero_cnj, a.canal, a.destinatario_tipo,
		       a.destinatario_nome, a.destinatario_contato, a.resumo, a.data_movimentacao,
		       a.status, a.tentativas, strftime('%d/%m/%Y %H:%M', a.agendado_para) AS agendado_para,
		       CASE WHEN a.enviado_em IS NOT NULL THEN strftime('%d/%m/%Y %H:%M', a.enviado_em) ELSE NULL END AS enviado_em,
		       a.erro_msg
		FROM fila_alertas_processos a
		LEFT JOIN processos_juridicos p ON p.id = a.processo_juridico_id
		WHERE a.cliente_id = ?
		ORDER BY a.id DESC
		LIMIT 100
	`, cliente.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Alertas", inertia.Props{
		"cliente":      cliente,
		"temSmtpSenha": cliente.AlertaSmtpSenhaCifrada != "",
		"processos":    processos,
		"historico":    historico,
	})
}

func UpdateConfig(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAlertas(r)
	if fail != nil {
		return fail
	}

	var input struct {
		AlertaEmailAtivo         bool   `json:"alerta_email_ativo"`
		AlertaEmailDestino       string `json:"alerta_email_destino"`
		AlertaJanelaInicio       string `json:"alerta_janela_inicio"`
		AlertaJanelaFim          string `json:"alerta_janela_fim"`
		AlertaSmtpProprio        bool   `json:"alerta_smtp_proprio"`
		AlertaSmtpHost           string `json:"alerta_smtp_host"`
		AlertaSmtpPort           int64  `json:"alerta_smtp_port"`
		AlertaSmtpUsuario        string `json:"alerta_smtp_usuario"`
		AlertaSmtpSenha          string `json:"alerta_smtp_senha"`
		AlertaSmtpCriptografia   string `json:"alerta_smtp_criptografia"`
		AlertaSmtpRemetenteEmail string `json:"alerta_smtp_remetente_email"`
		AlertaSmtpRemetenteNome  string `json:"alerta_smtp_remetente_nome"`
	}
	if err := r.BindInto(&input); err != nil {
		r.Session().Flash("erro", "Dados inválidos para configuração de alertas.")
		return web.RedirectRoute("portal.alertas.index")
	}

	dest := strings.TrimSpace(input.AlertaEmailDestino)
	if dest != "" && !strings.Contains(dest, "@") {
		r.Session().Flash("erro", "Informe um endereço de e-mail válido para os alertas.")
		return web.RedirectRoute("portal.alertas.index")
	}

	jIni := strings.TrimSpace(input.AlertaJanelaInicio)
	jFim := strings.TrimSpace(input.AlertaJanelaFim)
	if len(jIni) != 5 || !strings.Contains(jIni, ":") {
		jIni = "08:00"
	}
	if len(jFim) != 5 || !strings.Contains(jFim, ":") {
		jFim = "20:00"
	}

	smtpPort := input.AlertaSmtpPort
	if smtpPort <= 0 || smtpPort > 65535 {
		smtpPort = 587
	}

	cliente.AlertaEmailAtivo = input.AlertaEmailAtivo
	cliente.AlertaEmailDestino = dest
	cliente.AlertaJanelaInicio = jIni
	cliente.AlertaJanelaFim = jFim
	cliente.AlertaSmtpProprio = input.AlertaSmtpProprio
	cliente.AlertaSmtpHost = strings.TrimSpace(input.AlertaSmtpHost)
	cliente.AlertaSmtpPort = smtpPort
	cliente.AlertaSmtpUsuario = strings.TrimSpace(input.AlertaSmtpUsuario)
	cliente.AlertaSmtpCriptografia = actions.NormalizarCriptografiaSMTP(input.AlertaSmtpCriptografia)
	cliente.AlertaSmtpRemetenteEmail = strings.TrimSpace(input.AlertaSmtpRemetenteEmail)
	cliente.AlertaSmtpRemetenteNome = strings.TrimSpace(input.AlertaSmtpRemetenteNome)

	if strings.TrimSpace(input.AlertaSmtpSenha) != "" {
		cifrada, err := vault.CifrarTexto(r, input.AlertaSmtpSenha)
		if err != nil {
			return web.Fail(err)
		}
		cliente.AlertaSmtpSenhaCifrada = cifrada
	}

	if err := model.Save(r, &cliente); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Preferências de alertas e SMTP atualizadas.")
	return web.RedirectRoute("portal.alertas.index")
}

func UpdateProcesso(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAlertas(r)
	if fail != nil {
		return fail
	}

	procID, err := strconv.ParseInt(r.PathValue("processo"), 10, 64)
	if err != nil || procID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	proc, err := model.Find[models.ProcessoJuridico](r, procID)
	if err != nil || proc.ClienteID != cliente.ID {
		return web.Abort(http.StatusNotFound)
	}

	var input struct {
		NotificarAdvogado bool `json:"notificar_advogado"`
		NotificarCliente  bool `json:"notificar_cliente"`
	}
	if err := r.BindInto(&input); err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	proc.NotificarAdvogado = input.NotificarAdvogado
	proc.NotificarCliente = input.NotificarCliente
	if err := model.Save(r, &proc); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", fmt.Sprintf("Preferências de alerta do processo %s atualizadas.", proc.NumeroCNJ))
	return web.RedirectRoute("portal.alertas.index")
}

func TestarEmail(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAlertas(r)
	if fail != nil {
		return fail
	}

	var input struct {
		EmailDestino string `json:"email_destino"`
	}
	_ = r.BindInto(&input)

	if err := actions.EnviarEmailTesteAlerta(r, cliente, input.EmailDestino); err != nil {
		r.Session().Flash("erro", "Falha ao enviar e-mail de teste: "+err.Error())
		return web.RedirectRoute("portal.alertas.index")
	}

	r.Session().Flash("toast", "E-mail de teste enviado com sucesso.")
	return web.RedirectRoute("portal.alertas.index")
}

func ProcessarAgora(r *web.Request) *web.Response {
	_, fail := resolveClienteAlertas(r)
	if fail != nil {
		return fail
	}

	proc, env, fal := actions.ProcessarFilaAlertasEmail(r, 100)
	r.Session().Flash("toast", fmt.Sprintf("Fila processada: %d item(ns) avaliado(s), %d enviado(s), %d falha(s).", proc, env, fal))
	return web.RedirectRoute("portal.alertas.index")
}

func DispararManual(r *web.Request) *web.Response {
	cliente, fail := resolveClienteAlertas(r)
	if fail != nil {
		return fail
	}

	procID, err := strconv.ParseInt(r.PathValue("processo"), 10, 64)
	if err != nil || procID <= 0 {
		return web.Abort(http.StatusNotFound)
	}

	var input struct {
		EnviarAdvogado bool   `json:"enviar_advogado"`
		EnviarCliente  bool   `json:"enviar_cliente"`
		Mensagem       string `json:"mensagem"`
	}
	if err := r.BindInto(&input); err != nil {
		r.Session().Flash("erro", "Dados inválidos para disparo manual.")
		return web.RedirectRoute("portal.alertas.index")
	}

	enviados, err := actions.DispararAlertaManual(r, cliente, procID, input.EnviarAdvogado, input.EnviarCliente, input.Mensagem)
	if err != nil {
		r.Session().Flash("erro", "Falha ao disparar alerta manual: "+err.Error())
		return web.RedirectRoute("portal.alertas.index")
	}

	r.Session().Flash("toast", fmt.Sprintf("Alerta manual enviado com sucesso para %d destinatário(s).", enviados))
	return web.RedirectRoute("portal.alertas.index")
}
