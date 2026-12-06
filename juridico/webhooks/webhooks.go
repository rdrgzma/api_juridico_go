package webhooks

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type WebhookSubscription struct {
	ID         string   `json:"id"`
	ClienteID  int64    `json:"cliente_id"`
	TipoAlvo   string   `json:"tipo_alvo"`
	Alvo       string   `json:"alvo"`
	URLDestino string   `json:"url_destino"`
	Segredo    string   `json:"segredo,omitempty"`
	Eventos    []string `json:"eventos"`
	Ativo      bool     `json:"ativo"`
	CriadoEm   string   `json:"criado_em"`
}

type PayloadEvento struct {
	IDEvento    string `json:"id_evento"`
	Evento      string `json:"evento"`
	DisparadoEm string `json:"disparado_em"`
	TipoAlvo    string `json:"tipo_alvo"`
	Alvo        string `json:"alvo"`
	Dados       any    `json:"dados"`
	Assinatura  string `json:"assinatura_hmac_sha256"`
}

type Service struct {
	httpClient *http.Client
}

func NewService() *Service {
	return &Service{
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Service) Registrar(ctx context.Context, clienteID int64, tipoAlvo, alvo, urlDestino, segredo string, eventos []string) (*WebhookSubscription, error) {
	tipoAlvo = strings.ToUpper(strings.TrimSpace(tipoAlvo))
	if tipoAlvo == "" {
		tipoAlvo = "PROCESSO"
	}
	if tipoAlvo != "PROCESSO" && tipoAlvo != "OAB" {
		return nil, fmt.Errorf("tipo_alvo deve ser 'PROCESSO' ou 'OAB'")
	}

	alvo = strings.TrimSpace(alvo)
	if alvo == "" {
		return nil, fmt.Errorf("alvo (numero do processo ou OAB) e obrigatorio")
	}

	urlDestino = strings.TrimSpace(urlDestino)
	if !strings.HasPrefix(urlDestino, "http://") && !strings.HasPrefix(urlDestino, "https://") {
		return nil, fmt.Errorf("url_destino deve iniciar com http:// ou https://")
	}

	if len(eventos) == 0 {
		eventos = []string{"nova_publicacao", "nova_movimentacao"}
	}

	rawID := make([]byte, 8)
	if _, err := rand.Read(rawID); err != nil {
		return nil, fmt.Errorf("gerar id webhook: %w", err)
	}
	publicID := fmt.Sprintf("whk_%s", hex.EncodeToString(rawID))

	var cliPtr *int64
	if clienteID > 0 {
		cliPtr = &clienteID
	}

	record := models.Webhook{
		PublicID:   publicID,
		ClienteID:  cliPtr,
		TipoAlvo:   tipoAlvo,
		Alvo:       alvo,
		URLDestino: urlDestino,
		Segredo:    segredo,
		Eventos:    db.NewJSON(eventos),
		Ativo:      true,
	}
	if err := model.Create(ctx, &record); err != nil {
		return nil, fmt.Errorf("salvar webhook: %w", err)
	}

	return toSubscription(&record, true), nil
}

func (s *Service) Listar(ctx context.Context, clienteID int64) ([]WebhookSubscription, error) {
	q := model.Query[models.Webhook]().OrderByDesc("id")
	if clienteID > 0 {
		q = q.WhereEq("cliente_id", clienteID)
	}

	rows, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}

	lista := make([]WebhookSubscription, 0, len(rows))
	for i := range rows {
		lista = append(lista, *toSubscription(&rows[i], false))
	}

	return lista, nil
}

func (s *Service) Remover(ctx context.Context, clienteID int64, publicID string) (bool, error) {
	q := model.Query[models.Webhook]().WhereEq("public_id", publicID)
	if clienteID > 0 {
		q = q.WhereEq("cliente_id", clienteID)
	}

	record, err := q.First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}

	if err := model.Delete(ctx, &record); err != nil {
		return false, err
	}

	return true, nil
}

func CalcularAssinaturaHMAC(payload []byte, segredo string) string {
	mac := hmac.New(sha256.New, []byte(segredo))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) DispararTeste(ctx context.Context, urlDestino, segredo, evento, alvo string, enviarHTTP bool) (*PayloadEvento, int, error) {
	if evento == "" {
		evento = "nova_publicacao"
	}
	if alvo == "" {
		alvo = "0000001-23.2024.8.26.0100"
	}
	if segredo == "" {
		segredo = "segredo_padrao_webhook"
	}

	agora := date.Now(ctx).UTC()
	evt := &PayloadEvento{
		IDEvento:    fmt.Sprintf("evt_%d", agora.UnixNano()),
		Evento:      evento,
		DisparadoEm: agora.Format(time.RFC3339),
		TipoAlvo:    "PROCESSO",
		Alvo:        alvo,
		Dados: map[string]any{
			"numero_processo": alvo,
			"tribunal":        "TJSP",
			"resumo":          "Intimação disponibilizada no Diário da Justiça Eletrônico Nacional (DJEN).",
		},
	}

	rawBytes, _ := json.Marshal(evt)
	assinatura := CalcularAssinaturaHMAC(rawBytes, segredo)
	evt.Assinatura = assinatura

	if !enviarHTTP || urlDestino == "" {
		return evt, http.StatusOK, nil
	}

	finalBytes, _ := json.Marshal(evt)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, urlDestino, bytes.NewReader(finalBytes))
	if err != nil {
		return evt, 0, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("User-Agent", "Robo-Juridico-Webhook/2.0")
	req.Header.Set("X-Webhook-Signature", assinatura)
	req.Header.Set("X-Webhook-Event", evento)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return evt, 0, err
	}
	defer resp.Body.Close()

	return evt, resp.StatusCode, nil
}

func toSubscription(m *models.Webhook, incluirSegredo bool) *WebhookSubscription {
	var cliID int64
	if m.ClienteID != nil {
		cliID = *m.ClienteID
	}

	segredo := ""
	if incluirSegredo {
		segredo = m.Segredo
	}

	eventos := m.Eventos.V
	if eventos == nil {
		eventos = []string{}
	}

	return &WebhookSubscription{
		ID:         m.PublicID,
		ClienteID:  cliID,
		TipoAlvo:   m.TipoAlvo,
		Alvo:       m.Alvo,
		URLDestino: m.URLDestino,
		Segredo:    segredo,
		Eventos:    eventos,
		Ativo:      m.Ativo,
		CriadoEm:   m.CreatedAt.UTC().Format(time.RFC3339),
	}
}
