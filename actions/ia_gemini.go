package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type AnaliseIAResult struct {
	OK        bool   `json:"ok"`
	Modelo    string `json:"modelo"`
	Resumo    string `json:"resumo,omitempty"`
	Providencia string `json:"providencia_sugerida,omitempty"`
	Erro      string `json:"erro,omitempty"`
}

// AnalisarPublicacaoComGemini chama a API REST oficial do Google Gemini (generativelanguage.googleapis.com)
// usando GEMINI_API_KEY e GEMINI_MODEL do ambiente.
func AnalisarPublicacaoComGemini(ctx context.Context, textoPublicacao string) AnaliseIAResult {
	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" {
		return AnaliseIAResult{
			OK:   false,
			Erro: "GEMINI_API_KEY não configurada no .env do servidor. Configure a chave para habilitar análise por IA.",
		}
	}

	modelo := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if modelo == "" {
		modelo = "gemini-2.5-flash"
	}

	prompt := fmt.Sprintf(
		"Você é um assistente jurídico brasileiro. Analise a publicação judicial abaixo e responda de forma objetiva em português:\n"+
			"1) Resumo do ato judicial;\n2) Prazo processual provável (se aplicável);\n3) Próximo passo recomendado ao advogado.\n\nPublicação:\n%s",
		strings.TrimSpace(textoPublicacao),
	)

	payload := map[string]any{
		"contents": []map[string]any{
			{
				"parts": []map[string]string{
					{"text": prompt},
				},
			},
		},
	}
	raw, _ := json.Marshal(payload)

	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", modelo, apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return AnaliseIAResult{OK: false, Modelo: modelo, Erro: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return AnaliseIAResult{OK: false, Modelo: modelo, Erro: err.Error()}
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return AnaliseIAResult{OK: false, Modelo: modelo, Erro: fmt.Sprintf("Gemini HTTP %d: %s", resp.StatusCode, string(body))}
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return AnaliseIAResult{OK: false, Modelo: modelo, Erro: "Resposta inesperada da API Gemini."}
	}

	return AnaliseIAResult{
		OK:     true,
		Modelo: modelo,
		Resumo: parsed.Candidates[0].Content.Parts[0].Text,
	}
}
