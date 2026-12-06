package apierr

import (
	"go.laravel.com/web"

	"app/juridico/domain"
	appmw "app/middleware"
)

func JSON(r *web.Request, status int, codigo, mensagem string, detalhes ...domain.ErroDetalhe) *web.Response {
	return web.JSON(domain.RespostaErro{
		OK: false,
		Erro: domain.ErroCorpo{
			Codigo:   codigo,
			Mensagem: mensagem,
			Detalhes: detalhes,
		},
		IDRequisicao: appmw.RequestIDFrom(r),
	}).WithStatus(status)
}
