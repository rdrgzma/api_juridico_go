package portalctx

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/juridico/apikey"
	"app/juridico/domain"
	"app/models"
	"app/services"
)

func ResolveCliente(r *web.Request) (models.Cliente, *web.Response) {
	if err := auth.Authorize(r, models.AccessPortal()); err != nil {
		return models.Cliente{}, web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user == nil {
		return models.Cliente{}, web.RedirectRoute("login")
	}

	if user.ClienteID != nil {
		cliente, err := model.Find[models.Cliente](r, *user.ClienteID)
		if err != nil {
			if db.IsNotFound(err) {
				return models.Cliente{}, web.Abort(http.StatusForbidden)
			}
			return models.Cliente{}, web.Fail(err)
		}
		if !cliente.Ativo && !user.IsAdmin() {
			return models.Cliente{}, web.Abort(http.StatusForbidden)
		}
		return cliente, nil
	}

	// Admin sem cliente vinculado pode visualizar o portal usando o primeiro cliente cadastrado...
	if user.IsAdmin() {
		cliente, err := model.Query[models.Cliente]().OrderBy("id").First(r)
		if err == nil {
			return cliente, nil
		}
	}

	return models.Cliente{}, web.Abort(http.StatusForbidden)
}

func ResolveClienteAPI(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}

	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}

	if !cliente.PermiteAPI() {
		if wantsJSON(r) {
			return models.Cliente{}, jsonErr(http.StatusForbidden, "perfil_sem_api",
				"Seu perfil atual é exclusivo Web e não possui acesso às chaves ou documentação de API.")
		}
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}

	return cliente, nil
}

func ResolveClienteWeb(r *web.Request) (models.Cliente, *web.Response) {
	cliente, fail := ResolveCliente(r)
	if fail != nil {
		return models.Cliente{}, fail
	}

	user := models.CurrentUser(r)
	if user != nil && user.IsAdmin() {
		return cliente, nil
	}

	if !cliente.PermiteWeb() {
		if wantsJSON(r) {
			return models.Cliente{}, jsonErr(http.StatusForbidden, "perfil_sem_web",
				"Seu perfil atual é exclusivo API. Solicite ao administrador a ativação do perfil Cliente Web ou Ambos.")
		}
		return models.Cliente{}, web.Abort(http.StatusForbidden)
	}

	return cliente, nil
}

// ExecutarComCota aplica rate limit, reserva atômica de cota mensal e registro em `usos`
// para ações executadas dentro da Área Web do Cliente (reaproveitando o mesmo motor da API v1).
func ExecutarComCota(r *web.Request, cliente models.Cliente, rota, caminho string, cobravel bool, fn func() *web.Response) *web.Response {
	svc := services.From(r).APIKeys
	identidade := apikey.IdentidadeFromCliente(cliente)
	ip := r.IP()

	if !svc.VerificarLimiteTaxa(identidade) {
		return jsonErr(http.StatusTooManyRequests, "limite_excedido",
			fmt.Sprintf("Limite de %d requisições por minuto atingido. Aguarde um instante.", identidade.LimitePorMinuto)).
			WithHeader("Retry-After", "60")
	}

	reserva, err := svc.ReservarCota(r, identidade, r.Method, caminho, ip, cobravel)
	if err != nil {
		return jsonErr(http.StatusInternalServerError, "erro_interno", "Erro ao verificar cota do cliente.")
	}

	if !reserva.Permitido {
		restante := max(int64(0), cliente.LimiteMensal-reserva.UsadoNoMes)
		return jsonErr(http.StatusPaymentRequired, "cota_esgotada",
			fmt.Sprintf("A cota de %d consultas do mês acabou. Ela renova no dia 1º; para ampliar agora, fale com o suporte.",
				cliente.LimiteMensal)).
			WithHeader("X-Cota-Limite", strconv.FormatInt(cliente.LimiteMensal, 10)).
			WithHeader("X-Cota-Usada", strconv.FormatInt(reserva.UsadoNoMes, 10)).
			WithHeader("X-Cota-Restante", strconv.FormatInt(restante, 10))
	}

	inicio := time.Now()
	resp := fn()
	ms := time.Since(inicio).Milliseconds()

	status := resp.Status
	if status == 0 {
		status = http.StatusOK
	}

	_ = svc.FinalizarUso(r, reserva.UsoID, status, ms, rota)

	usadoAtual := reserva.UsadoNoMes
	if cobravel && status >= 400 && usadoAtual > 0 {
		usadoAtual--
	}
	restante := max(int64(0), cliente.LimiteMensal-usadoAtual)

	return resp.
		WithHeader("X-Cota-Limite", strconv.FormatInt(cliente.LimiteMensal, 10)).
		WithHeader("X-Cota-Usada", strconv.FormatInt(usadoAtual, 10)).
		WithHeader("X-Cota-Restante", strconv.FormatInt(restante, 10))
}

func wantsJSON(r *web.Request) bool {
	if r.Header.Get("X-Inertia") != "" {
		return false
	}
	accept := r.Header.Get("Accept")
	contentType := r.Header.Get("Content-Type")
	return strings.Contains(accept, "application/json") || strings.Contains(contentType, "application/json")
}

func jsonErr(status int, codigo, mensagem string) *web.Response {
	return web.JSON(domain.RespostaErro{
		OK: false,
		Erro: domain.ErroCorpo{
			Codigo:   codigo,
			Mensagem: mensagem,
		},
	}).WithStatus(status)
}
