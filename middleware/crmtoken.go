package middleware

import (
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

// CRMToken autentica endpoints administrativos/automações do CRM (/v1/crm/*).
// Aceita tokens dedicados rj_crm_* (gerados no painel Admin > CRM) ou chaves internas (CHAVES_INTERNAS).
// Rejeita chaves de clientes comuns (rj_live_*) para preservar isolamento.
type CRMToken struct{}

func (CRMToken) Handle(r *web.Request, next web.Next) *web.Response {
	token := strings.TrimSpace(r.Header.Get("X-CRM-Token"))
	if token == "" {
		token = strings.TrimSpace(r.Header.Get("X-API-Key"))
	}
	if token == "" {
		token = strings.TrimSpace(r.BearerToken())
	}

	if token == "" {
		return apiError(r, http.StatusUnauthorized, "nao_autorizado",
			"Envie um token de automação CRM válido no cabeçalho X-CRM-Token, X-API-Key ou Authorization: Bearer <token>.")
	}

	// 1. Verifica tokens dedicados do CRM (rj_crm_...)
	crmToken, err := actions.ValidarTokenCRM(r, token)
	if err != nil {
		return apiError(r, http.StatusInternalServerError, "erro_interno", "Erro ao validar token do CRM.")
	}
	if crmToken != nil {
		return next(r)
	}

	// 2. Fallback: aceita chaves internas (CHAVES_INTERNAS) usadas por orquestradores internos
	if id, err := services.From(r).APIKeys.Autenticar(r, token, r.IP()); err == nil && id != nil && id.EhInterna {
		return next(r)
	}

	return apiError(r, http.StatusForbidden, "token_crm_invalido",
		"Token de automação CRM inválido ou revogado. Gere um token rj_crm_ no painel Admin > CRM & Laudos.")
}
