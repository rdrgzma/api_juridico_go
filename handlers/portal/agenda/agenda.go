package agenda

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/portal/portalctx"
	"app/models"
)

type EventoInput struct {
	Titulo            string `json:"titulo"`
	Tipo              string `json:"tipo"`
	NumeroProcesso    string `json:"numero_processo"`
	Tribunal          string `json:"tribunal"`
	LocalOuLink       string `json:"local_ou_link"`
	Descricao         string `json:"descricao"`
	InicioEm          string `json:"inicio_em"`
	FimEm             string `json:"fim_em"`
	Status            string `json:"status"`
	Origem            string `json:"origem"`
	ResponsavelUserID *int64 `json:"responsavel_user_id"`
}

type colabRow struct {
	ID        int64  `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	Email     string `json:"email" db:"email"`
	AvatarURL string `json:"avatar_url" db:"avatar_url"`
}

func resolveAgendaContext(r *web.Request) (*models.User, *models.Cliente, bool, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, nil, false, web.Abort(http.StatusUnauthorized)
	}

	if user.ClienteID == nil {
		if user.IsAdmin() {
			return user, nil, false, nil
		}
		return nil, nil, false, web.Abort(http.StatusForbidden)
	}

	cli, fail := portalctx.ResolveCliente(r)
	if fail != nil {
		return nil, nil, false, fail
	}
	if !cli.AgendaHabilitada && !user.IsAdmin() {
		return nil, nil, false, web.Abort(http.StatusForbidden)
	}

	multi := cli.AgendaMultiplosColaboradores || user.IsAdmin()
	return user, &cli, multi, nil
}

func parseDateTime(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	if loc == nil {
		loc = time.Local
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("data/hora inválida")
}

func oauthConfig(provedor string) (clientID, clientSecret, redirectURI string, ok bool) {
	switch provedor {
	case "google":
		clientID = strings.TrimSpace(os.Getenv("GOOGLE_CALENDAR_CLIENT_ID"))
		clientSecret = strings.TrimSpace(os.Getenv("GOOGLE_CALENDAR_CLIENT_SECRET"))
		redirectURI = strings.TrimSpace(os.Getenv("GOOGLE_CALENDAR_REDIRECT_URI"))
		return clientID, clientSecret, redirectURI, clientID != "" && clientSecret != ""
	case "outlook":
		clientID = strings.TrimSpace(os.Getenv("OUTLOOK_CLIENT_ID"))
		clientSecret = strings.TrimSpace(os.Getenv("OUTLOOK_CLIENT_SECRET"))
		redirectURI = strings.TrimSpace(os.Getenv("OUTLOOK_REDIRECT_URI"))
		return clientID, clientSecret, redirectURI, clientID != "" && clientSecret != ""
	default:
		return "", "", "", false
	}
}

func Index(r *web.Request) *web.Response {
	user, cli, multi, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	var eventos []models.AgendaEvento
	var err error
	if cli != nil {
		eventos, err = model.Query[models.AgendaEvento]().
			WhereEq("cliente_id", cli.ID).
			OrderBy("inicio_em").
			Get(r)
	} else {
		eventos, err = model.Query[models.AgendaEvento]().
			WhereEq("user_id", user.ID).
			OrderBy("inicio_em").
			Get(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	colaboradores := []colabRow{}
	if multi && cli != nil {
		colaboradores, _ = db.Select[colabRow](r, `
			SELECT id, name, email, avatar_url
			FROM users
			WHERE cliente_id = ? AND ativo = 1
			ORDER BY name ASC
		`, cli.ID)
	}

	conexoes, _ := model.Query[models.AgendaConexao]().
		WhereEq("user_id", user.ID).
		WhereEq("ativo", true).
		Get(r)

	googleConn := map[string]any{"conectado": false, "email": ""}
	outlookConn := map[string]any{"conectado": false, "email": ""}
	for _, c := range conexoes {
		if c.Provedor == "google" {
			googleConn = map[string]any{"conectado": true, "email": c.EmailConectado}
		} else if c.Provedor == "outlook" {
			outlookConn = map[string]any{"conectado": true, "email": c.EmailConectado}
		}
	}

	_, _, _, googleOK := oauthConfig("google")
	_, _, _, outlookOK := oauthConfig("outlook")

	return inertia.Render("Portal/Agenda", inertia.Props{
		"eventos":                    eventos,
		"colaboradores":              colaboradores,
		"multiColaboradores":         multi,
		"conexoes": map[string]any{
			"google":  googleConn,
			"outlook": outlookConn,
		},
		"oauthDisponivel": map[string]bool{
			"google":  googleOK,
			"outlook": outlookOK,
		},
	})
}

func Store(r *web.Request) *web.Response {
	user, cli, multi, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[EventoInput]()
	if err != nil {
		return web.Fail(err)
	}

	titulo := strings.TrimSpace(input.Titulo)
	if titulo == "" {
		r.Session().Flash("erro", "O título do compromisso é obrigatório.")
		return web.RedirectRoute("portal.agenda.index")
	}

	inicio, err := parseDateTime(input.InicioEm)
	if err != nil {
		r.Session().Flash("erro", "Informe uma data e hora de início válida.")
		return web.RedirectRoute("portal.agenda.index")
	}

	fim := inicio.Add(1 * time.Hour)
	if strings.TrimSpace(input.FimEm) != "" {
		if parsedFim, err := parseDateTime(input.FimEm); err == nil && parsedFim.After(inicio) {
			fim = parsedFim
		}
	}

	tipo := strings.ToLower(strings.TrimSpace(input.Tipo))
	switch tipo {
	case "audiencia", "prazo", "reuniao", "diligencia", "outro":
	default:
		tipo = "audiencia"
	}

	origem := strings.ToLower(strings.TrimSpace(input.Origem))
	if origem != "movimentacao" && origem != "calculador_prazos" {
		origem = "manual"
	}

	var clienteID *int64
	if cli != nil {
		clienteID = &cli.ID
	}

	var respID *int64
	if multi && input.ResponsavelUserID != nil && *input.ResponsavelUserID > 0 {
		respID = input.ResponsavelUserID
	}

	ev := models.AgendaEvento{
		ClienteID:         clienteID,
		UserID:            user.ID,
		ResponsavelUserID: respID,
		Titulo:            titulo,
		Tipo:              tipo,
		NumeroProcesso:    strings.TrimSpace(input.NumeroProcesso),
		Tribunal:          strings.TrimSpace(input.Tribunal),
		LocalOuLink:       strings.TrimSpace(input.LocalOuLink),
		Descricao:         strings.TrimSpace(input.Descricao),
		InicioEm:          inicio,
		FimEm:             fim,
		Status:            "agendado",
		Origem:            origem,
	}

	if err := model.Create(r, &ev); err != nil {
		return web.Fail(err)
	}

	syncEventToExternalCalendars(r, user.ID, &ev)

	r.Session().Flash("toast", fmt.Sprintf("Compromisso '%s' adicionado à agenda.", ev.Titulo))
	ref := r.Request.Header.Get("Referer")
	if strings.Contains(ref, "/portal/web/processos") {
		return web.RedirectRoute("portal.web.processos")
	}
	if strings.Contains(ref, "/portal/processos") {
		return web.Redirect(ref)
	}
	return web.RedirectRoute("portal.agenda.index")
}

func Update(r *web.Request) *web.Response {
	user, cli, multi, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("evento")
	if err != nil {
		return web.Fail(err)
	}

	ev, err := findAuthorizedEvent(r, id, user, cli)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Bind[EventoInput]()
	if err != nil {
		return web.Fail(err)
	}

	if t := strings.TrimSpace(input.Titulo); t != "" {
		ev.Titulo = t
	}
	if strings.TrimSpace(input.Tipo) != "" {
		ev.Tipo = strings.ToLower(strings.TrimSpace(input.Tipo))
	}
	if strings.TrimSpace(input.Status) != "" {
		switch strings.ToLower(strings.TrimSpace(input.Status)) {
		case "agendado", "concluido", "cancelado":
			ev.Status = strings.ToLower(strings.TrimSpace(input.Status))
		}
	}
	ev.NumeroProcesso = strings.TrimSpace(input.NumeroProcesso)
	ev.Tribunal = strings.TrimSpace(input.Tribunal)
	ev.LocalOuLink = strings.TrimSpace(input.LocalOuLink)
	ev.Descricao = strings.TrimSpace(input.Descricao)

	if strings.TrimSpace(input.InicioEm) != "" {
		if inicio, err := parseDateTime(input.InicioEm); err == nil {
			ev.InicioEm = inicio
			if strings.TrimSpace(input.FimEm) == "" {
				ev.FimEm = inicio.Add(1 * time.Hour)
			}
		}
	}
	if strings.TrimSpace(input.FimEm) != "" {
		if fim, err := parseDateTime(input.FimEm); err == nil && fim.After(ev.InicioEm) {
			ev.FimEm = fim
		}
	}
	if multi {
		if input.ResponsavelUserID != nil && *input.ResponsavelUserID > 0 {
			ev.ResponsavelUserID = input.ResponsavelUserID
		} else {
			ev.ResponsavelUserID = nil
		}
	}

	if err := model.Save(r, &ev); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Compromisso atualizado com sucesso.")
	return web.RedirectRoute("portal.agenda.index")
}

func Destroy(r *web.Request) *web.Response {
	user, cli, _, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("evento")
	if err != nil {
		return web.Fail(err)
	}

	ev, err := findAuthorizedEvent(r, id, user, cli)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &ev); err != nil {
		return web.Fail(err)
	}

	r.Session().Flash("toast", "Compromisso removido da agenda.")
	return web.RedirectRoute("portal.agenda.index")
}

func ExportICS(r *web.Request) *web.Response {
	user, cli, _, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	id, err := r.PathInt("evento")
	if err != nil {
		return web.Fail(err)
	}

	ev, err := findAuthorizedEvent(r, id, user, cli)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	desc := strings.ReplaceAll(ev.Descricao, "\n", "\\n")
	if ev.NumeroProcesso != "" {
		desc = fmt.Sprintf("Processo: %s\\n%s", ev.NumeroProcesso, desc)
	}
	ics := strings.Join([]string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//Robo Juridico//Agenda//PT-BR",
		"BEGIN:VEVENT",
		fmt.Sprintf("UID:rj-agenda-%d@juridicosaas", ev.ID),
		fmt.Sprintf("DTSTAMP:%s", time.Now().UTC().Format("20060102T150405Z")),
		fmt.Sprintf("DTSTART:%s", ev.InicioEm.UTC().Format("20060102T150405Z")),
		fmt.Sprintf("DTEND:%s", ev.FimEm.UTC().Format("20060102T150405Z")),
		fmt.Sprintf("SUMMARY:%s", ev.Titulo),
		fmt.Sprintf("LOCATION:%s", ev.LocalOuLink),
		fmt.Sprintf("DESCRIPTION:%s", desc),
		"END:VEVENT",
		"END:VCALENDAR",
		"",
	}, "\r\n")

	resp := web.Text(ics)
	resp.Header.Set("Content-Type", "text/calendar; charset=utf-8")
	resp.Header.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="evento-%d.ics"`, ev.ID))
	return resp
}

func OAuthConnect(r *web.Request) *web.Response {
	_, _, _, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	provedor := strings.ToLower(strings.TrimSpace(r.PathValue("provedor")))
	clientID, _, redirectURI, ok := oauthConfig(provedor)
	if !ok {
		r.Session().Flash("erro", fmt.Sprintf("Integração OAuth com %s não configurada no servidor (.env).", strings.Title(provedor)))
		return web.RedirectRoute("portal.agenda.index")
	}

	if redirectURI == "" {
		scheme := "https"
		if strings.HasPrefix(r.Request.Host, "localhost") || strings.HasPrefix(r.Request.Host, "127.0.0.1") || strings.HasSuffix(r.Request.Host, ".test") {
			scheme = "http"
		}
		redirectURI = fmt.Sprintf("%s://%s/portal/agenda/oauth/%s/callback", scheme, r.Request.Host, provedor)
	}

	var authURL string
	if provedor == "google" {
		params := url.Values{
			"client_id":     {clientID},
			"redirect_uri":  {redirectURI},
			"response_type": {"code"},
			"scope":         {"https://www.googleapis.com/auth/calendar.events https://www.googleapis.com/auth/userinfo.email"},
			"access_type":   {"offline"},
			"prompt":        {"consent"},
		}
		authURL = "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
	} else {
		params := url.Values{
			"client_id":     {clientID},
			"redirect_uri":  {redirectURI},
			"response_type": {"code"},
			"scope":         {"offline_access Calendars.ReadWrite User.Read"},
		}
		authURL = "https://login.microsoftonline.com/common/oauth2/v2.0/authorize?" + params.Encode()
	}

	return web.Redirect(authURL)
}

func OAuthCallback(r *web.Request) *web.Response {
	user, _, _, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	provedor := strings.ToLower(strings.TrimSpace(r.PathValue("provedor")))
	clientID, clientSecret, redirectURI, ok := oauthConfig(provedor)
	if !ok {
		r.Session().Flash("erro", "Credenciais OAuth não configuradas.")
		return web.RedirectRoute("portal.agenda.index")
	}

	code := strings.TrimSpace(r.Request.URL.Query().Get("code"))
	if code == "" {
		r.Session().Flash("erro", "Autorização cancelada ou código ausente.")
		return web.RedirectRoute("portal.agenda.index")
	}

	if redirectURI == "" {
		scheme := "https"
		if strings.HasPrefix(r.Request.Host, "localhost") || strings.HasPrefix(r.Request.Host, "127.0.0.1") || strings.HasSuffix(r.Request.Host, ".test") {
			scheme = "http"
		}
		redirectURI = fmt.Sprintf("%s://%s/portal/agenda/oauth/%s/callback", scheme, r.Request.Host, provedor)
	}

	tokenEndpoint := "https://oauth2.googleapis.com/token"
	if provedor == "outlook" {
		tokenEndpoint = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
	}

	form := url.Values{
		"client_id":     {clientID},
		"client_secret": {clientSecret},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
	}

	resp, err := http.PostForm(tokenEndpoint, form)
	if err != nil {
		r.Session().Flash("erro", "Falha ao trocar código OAuth.")
		return web.RedirectRoute("portal.agenda.index")
	}
	defer resp.Body.Close()

	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.AccessToken == "" {
		r.Session().Flash("erro", "Não foi possível obter o token de acesso.")
		return web.RedirectRoute("portal.agenda.index")
	}

	expira := time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	email := fetchOAuthEmail(provedor, tok.AccessToken)

	existing, err := model.Query[models.AgendaConexao]().
		WhereEq("user_id", user.ID).
		WhereEq("provedor", provedor).
		First(r)
	if err == nil {
		existing.AccessToken = tok.AccessToken
		if tok.RefreshToken != "" {
			existing.RefreshToken = tok.RefreshToken
		}
		existing.EmailConectado = email
		existing.ExpiraEm = &expira
		existing.Ativo = true
		_ = model.Save(r, &existing)
	} else {
		conn := models.AgendaConexao{
			UserID:         user.ID,
			Provedor:       provedor,
			EmailConectado: email,
			AccessToken:    tok.AccessToken,
			RefreshToken:   tok.RefreshToken,
			ExpiraEm:       &expira,
			CalendarioID:   "primary",
			Ativo:          true,
		}
		_ = model.Create(r, &conn)
	}

	r.Session().Flash("toast", fmt.Sprintf("Conta %s conectada à sua agenda!", strings.Title(provedor)))
	return web.RedirectRoute("portal.agenda.index")
}

func OAuthDisconnect(r *web.Request) *web.Response {
	user, _, _, fail := resolveAgendaContext(r)
	if fail != nil {
		return fail
	}

	provedor := strings.ToLower(strings.TrimSpace(r.PathValue("provedor")))
	_, _ = db.Exec(r, "DELETE FROM agenda_conexoes WHERE user_id = ? AND provedor = ?", user.ID, provedor)

	r.Session().Flash("toast", fmt.Sprintf("Integração com %s desconectada.", strings.Title(provedor)))
	return web.RedirectRoute("portal.agenda.index")
}

func findAuthorizedEvent(ctx context.Context, id int64, user *models.User, cli *models.Cliente) (models.AgendaEvento, error) {
	ev, err := model.Find[models.AgendaEvento](ctx, id)
	if err != nil {
		return ev, err
	}
	if cli != nil {
		if ev.ClienteID == nil || *ev.ClienteID != cli.ID {
			return ev, fmt.Errorf("não autorizado")
		}
		return ev, nil
	}
	if ev.UserID != user.ID {
		return ev, fmt.Errorf("não autorizado")
	}
	return ev, nil
}

func fetchOAuthEmail(provedor, token string) string {
	endpoint := "https://www.googleapis.com/oauth2/v2/userinfo"
	if provedor == "outlook" {
		endpoint = "https://graph.microsoft.com/v1.0/me"
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var data struct {
		Email             string `json:"email"`
		Mail              string `json:"mail"`
		UserPrincipalName string `json:"userPrincipalName"`
	}
	_ = json.Unmarshal(body, &data)
	if data.Email != "" {
		return data.Email
	}
	if data.Mail != "" {
		return data.Mail
	}
	return data.UserPrincipalName
}

func syncEventToExternalCalendars(ctx context.Context, userID int64, ev *models.AgendaEvento) {
	conexoes, err := model.Query[models.AgendaConexao]().
		WhereEq("user_id", userID).
		WhereEq("ativo", true).
		Get(ctx)
	if err != nil || len(conexoes) == 0 {
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}
	changed := false

	for _, c := range conexoes {
		if c.AccessToken == "" {
			continue
		}
		if c.Provedor == "google" {
			payload, _ := json.Marshal(map[string]any{
				"summary":     ev.Titulo,
				"location":    ev.LocalOuLink,
				"description": ev.Descricao,
				"start":       map[string]string{"dateTime": ev.InicioEm.Format(time.RFC3339)},
				"end":         map[string]string{"dateTime": ev.FimEm.Format(time.RFC3339)},
			})
			req, err := http.NewRequest(http.MethodPost, "https://www.googleapis.com/calendar/v3/calendars/primary/events", bytes.NewReader(payload))
			if err == nil {
				req.Header.Set("Authorization", "Bearer "+c.AccessToken)
				req.Header.Set("Content-Type", "application/json")
				if resp, err := client.Do(req); err == nil {
					var res struct {
						ID string `json:"id"`
					}
					_ = json.NewDecoder(resp.Body).Decode(&res)
					resp.Body.Close()
					if res.ID != "" {
						ev.GoogleEventID = res.ID
						changed = true
					}
				}
			}
		} else if c.Provedor == "outlook" {
			payload, _ := json.Marshal(map[string]any{
				"subject": ev.Titulo,
				"body": map[string]string{
					"contentType": "Text",
					"content":     ev.Descricao,
				},
				"location": map[string]string{"displayName": ev.LocalOuLink},
				"start": map[string]string{
					"dateTime": ev.InicioEm.UTC().Format("2006-01-02T15:04:05"),
					"timeZone": "UTC",
				},
				"end": map[string]string{
					"dateTime": ev.FimEm.UTC().Format("2006-01-02T15:04:05"),
					"timeZone": "UTC",
				},
			})
			req, err := http.NewRequest(http.MethodPost, "https://graph.microsoft.com/v1.0/me/events", bytes.NewReader(payload))
			if err == nil {
				req.Header.Set("Authorization", "Bearer "+c.AccessToken)
				req.Header.Set("Content-Type", "application/json")
				if resp, err := client.Do(req); err == nil {
					var res struct {
						ID string `json:"id"`
					}
					_ = json.NewDecoder(resp.Body).Decode(&res)
					resp.Body.Close()
					if res.ID != "" {
						ev.OutlookEventID = res.ID
						changed = true
					}
				}
			}
		}
	}

	if changed {
		_ = model.Save(ctx, ev)
	}
}
