package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/juridico/domain"
	"app/services"
)

type APIKey struct {
	Cobravel bool
}

func (m APIKey) Handle(r *web.Request, next web.Next) *web.Response {
	svc := services.From(r).APIKeys
	ip := r.IP()

	chave := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if chave == "" {
		chave = strings.TrimSpace(r.BearerToken())
	}

	identidade, err := svc.Autenticar(r, chave, ip)
	if err != nil {
		var appErr *domain.ErroAPI
		if errors.As(err, &appErr) {
			res := apiError(r, appErr.Status, appErr.Codigo, appErr.Mensagem)
			if appErr.TentarEm > 0 {
				res.Header.Set("Retry-After", strconv.Itoa(appErr.TentarEm))
			}
			return res
		}
		return apiError(r, http.StatusUnauthorized, "nao_autorizado", "Envie uma chave válida no cabeçalho X-API-Key ou Authorization: Bearer <chave>.")
	}

	audit := auditStateFrom(r)
	if audit != nil {
		audit.Identidade = identidade
	}

	if !svc.VerificarLimiteTaxa(identidade) {
		return apiError(r, http.StatusTooManyRequests, "limite_excedido",
			fmt.Sprintf("Limite de %d requisições por minuto atingido.", identidade.LimitePorMinuto)).
			WithHeader("Retry-After", "60")
	}

	ctx := context.WithValue(r.Context(), identidadeKey{}, identidade)
	req := r.WithContext(ctx)

	if !identidade.EhInterna && identidade.LimiteMensal != nil {
		reserva, err := svc.ReservarCota(req, identidade, r.Method, r.URL.Path, ip, m.Cobravel)
		if err != nil {
			return apiError(req, http.StatusInternalServerError, "erro_interno", "Erro ao verificar cota do cliente.")
		}

		cotaInfo := &CotaInfo{
			Limite:   *identidade.LimiteMensal,
			Usado:    reserva.UsadoNoMes,
			Cobravel: m.Cobravel && reserva.Permitido,
		}
		if audit != nil {
			audit.UsoID = reserva.UsoID
			audit.CotaInfo = cotaInfo
		}

		if !reserva.Permitido {
			restante := max(int64(0), *identidade.LimiteMensal-reserva.UsadoNoMes)
			return apiError(req, http.StatusPaymentRequired, "cota_esgotada",
				fmt.Sprintf("A cota de %d consultas do mês acabou. Ela renova no dia 1º; para ampliar agora, fale com o suporte.",
					*identidade.LimiteMensal)).
				WithHeader("X-Cota-Limite", strconv.FormatInt(*identidade.LimiteMensal, 10)).
				WithHeader("X-Cota-Usada", strconv.FormatInt(reserva.UsadoNoMes, 10)).
				WithHeader("X-Cota-Restante", strconv.FormatInt(restante, 10))
		}
	}

	return next(req)
}

func apiError(r *web.Request, status int, codigo, mensagem string) *web.Response {
	return web.JSON(domain.RespostaErro{
		OK: false,
		Erro: domain.ErroCorpo{
			Codigo:   codigo,
			Mensagem: mensagem,
		},
		IDRequisicao: RequestIDFrom(r),
	}).WithStatus(status)
}
