package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/juridico/webhooks"
	"app/models"
	"app/services"
)

// ExecutarMonitoramentoWebhooks verifica webhooks ativos (PROCESSO ou OAB) e dispara
// notificações assinadas com HMAC-SHA256 para a URL de destino quando há atualizações recentes.
func ExecutarMonitoramentoWebhooks(ctx context.Context) (verificados int, disparados int, erros []string) {
	lista, err := model.Query[models.Webhook]().
		WhereEq("ativo", true).
		Limit(100).
		Get(ctx)
	if err != nil {
		return 0, 0, []string{err.Error()}
	}

	svcs := services.From(ctx)
	if svcs == nil || svcs.Orquestrador == nil {
		return 0, 0, []string{"orquestrador não inicializado"}
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	now := date.Now(ctx).UTC()
	janela := now.Add(-24 * time.Hour)

	for _, w := range lista {
		verificados++
		var dados any
		var evento string

		switch strings.ToUpper(strings.TrimSpace(w.TipoAlvo)) {
		case "PROCESSO":
			proc, _, qErr := svcs.Orquestrador.ConsultarProcessoDetalhado(ctx, w.Alvo, true, "rapido")
			if qErr != nil || proc == nil {
				continue
			}
			if len(proc.Movimentacoes) == 0 && len(proc.Publicacoes) == 0 {
				continue
			}
			if len(proc.Movimentacoes) > 0 && proc.Movimentacoes[0].Data.Before(janela) && len(proc.Publicacoes) == 0 {
				continue
			}
			evento = "nova_movimentacao"
			dados = map[string]any{
				"numero_processo": proc.Numero,
				"tribunal":        proc.Tribunal,
				"ultima_mov":      proc.DataUltimaMovimentacaoFormatada,
				"total_movs":      len(proc.Movimentacoes),
				"total_pubs":      len(proc.Publicacoes),
			}
		case "OAB":
			partes := strings.SplitN(strings.TrimSpace(w.Alvo), "/", 2)
			if len(partes) != 2 {
				continue
			}
			uf := strings.ToUpper(strings.TrimSpace(partes[0]))
			num := strings.TrimSpace(partes[1])
			pubs, qErr := svcs.Orquestrador.PublicacoesPorOAB(ctx, num, uf, janela, now, 1)
			if qErr != nil || len(pubs) == 0 {
				continue
			}
			evento = "nova_publicacao"
			dados = map[string]any{
				"oab":         fmt.Sprintf("OAB/%s %s", uf, num),
				"total":       len(pubs),
				"publicacoes": pubs[:min(5, len(pubs))],
			}
		default:
			continue
		}

		payload := webhooks.PayloadEvento{
			IDEvento:    fmt.Sprintf("evt_%d_%d", w.ID, now.UnixNano()),
			Evento:      evento,
			DisparadoEm: now.Format(time.RFC3339),
			TipoAlvo:    w.TipoAlvo,
			Alvo:        w.Alvo,
			Dados:       dados,
		}
		raw, _ := json.Marshal(payload)
		segredo := w.Segredo
		if segredo == "" {
			segredo = "segredo_padrao_webhook"
		}
		payload.Assinatura = webhooks.CalcularAssinaturaHMAC(raw, segredo)

		finalBytes, _ := json.Marshal(payload)
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, w.URLDestino, bytes.NewReader(finalBytes))
		if reqErr != nil {
			erros = append(erros, fmt.Sprintf("webhook %s: %v", w.PublicID, reqErr))
			continue
		}
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		req.Header.Set("User-Agent", "Robo-Juridico-Webhook/2.0")
		req.Header.Set("X-Webhook-Signature", payload.Assinatura)
		req.Header.Set("X-Webhook-Event", evento)

		resp, doErr := httpClient.Do(req)
		if doErr != nil {
			erros = append(erros, fmt.Sprintf("webhook %s: %v", w.PublicID, doErr))
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			disparados++
		} else {
			erros = append(erros, fmt.Sprintf("webhook %s: HTTP %d", w.PublicID, resp.StatusCode))
		}
	}

	return verificados, disparados, erros
}
