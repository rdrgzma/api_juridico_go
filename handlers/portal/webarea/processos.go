package webarea

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/portal/portalctx"
	"app/juridico/cnj"
	"app/juridico/domain"
	"app/models"
	"app/services"
)

type numeroInput struct {
	Numero string `json:"numero"`
}

type consultarProcessoInput struct {
	Numero      string `json:"numero"`
	Modo        string `json:"modo"`
	Publicacoes *bool  `json:"publicacoes"`
}

func ProcessosPage(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	cota, err := cotaProps(r, cliente)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Portal/Web/Processos", inertia.Props{
		"cliente":         cliente,
		"cota":            cota,
		"statusTribunais": services.From(r).Orquestrador.ListarStatusTribunais(),
	})
}

func ValidarCNJ(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[numeroInput]()
	if err != nil || strings.TrimSpace(input.Numero) == "" {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe um número de processo no padrão CNJ.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:cnj.validar", "/portal/web/processos/validar-cnj", false, func() *web.Response {
		parsed := cnj.Parse(input.Numero)
		if !parsed.Valido {
			return web.JSON(domain.RespostaCNJ{
				OK:            true,
				Numero:        input.Numero,
				NumeroDigitos: cnj.ApenasDigitos(input.Numero),
				Valido:        false,
			})
		}
		return web.JSON(domain.RespostaCNJ{
			OK:            true,
			Numero:        parsed.Formatado,
			NumeroDigitos: parsed.Digitos,
			Valido:        true,
			Tribunal:      parsed.Tribunal,
			Segmento:      parsed.NomeSegmento,
			Ano:           parsed.Ano,
			OrigemCodigo:  parsed.OrigemCodigo,
			LinkTribunal:  cnj.GerarLinkTribunal(parsed.Formatado, parsed.Tribunal, "", parsed.OrigemCodigo),
		})
	})
}

func VerificarExiste(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[numeroInput]()
	if err != nil {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe o número do processo.")
	}

	parsed := cnj.Parse(input.Numero)
	if !parsed.Valido {
		return erroJSON(http.StatusUnprocessableEntity, "numero_invalido",
			"Número fora do padrão CNJ (NNNNNNN-DD.AAAA.J.TR.OOOO) ou com dígito verificador errado.")
	}

	return portalctx.ExecutarComCota(r, cliente, "web:processos.existe", "/portal/web/processos/existe", false, func() *web.Response {
		achou, fonte, err := services.From(r).Orquestrador.Existe(r, parsed.Formatado)
		if err != nil {
			return mapFonteErro(err)
		}

		return web.JSON(domain.RespostaExiste{
			OK:     true,
			Numero: parsed.Formatado,
			Existe: achou,
			Fonte:  fonte,
		})
	})
}

func ConsultarProcesso(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}

	input, err := r.Bind[consultarProcessoInput]()
	if err != nil {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe o número do processo para consulta.")
	}

	parsed := cnj.Parse(input.Numero)
	if !parsed.Valido {
		return erroJSON(http.StatusUnprocessableEntity, "numero_invalido",
			"Número fora do padrão CNJ (NNNNNNN-DD.AAAA.J.TR.OOOO) ou com dígito verificador errado.")
	}

	modo := strings.ToLower(strings.TrimSpace(input.Modo))
	if modo == "" {
		modo = "completo"
	}
	if modo != "completo" && modo != "rapido" {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Modo inválido. Use 'completo' ou 'rapido'.")
	}

	comPublicacoes := true
	if input.Publicacoes != nil {
		comPublicacoes = *input.Publicacoes
	}

	return portalctx.ExecutarComCota(r, cliente, "web:processos.consultar", "/portal/web/processos/consultar", true, func() *web.Response {
		inicio := time.Now()
		linkTribunal := cnj.GerarLinkTribunal(parsed.Formatado, parsed.Tribunal, "", parsed.OrigemCodigo)
		proc, avisos, rastro, err := actions.ConsultarProcessoPriorizandoMNIRastreado(r, cliente.ID, parsed.Formatado, comPublicacoes, modo)
		if err != nil {
			if errors.Is(err, domain.ErrNumeroInvalido) {
				return erroJSON(http.StatusUnprocessableEntity, "numero_invalido", "Número fora do padrão CNJ.")
			}
			return mapFonteErroTribunal(err, parsed.Tribunal, linkTribunal)
		}

		if proc == nil {
			if len(avisos) > 0 {
				return erroJSONTribunal(http.StatusServiceUnavailable, "fonte_indisponivel", strings.Join(avisos, " "), parsed.Tribunal, linkTribunal).
					WithHeader("Retry-After", "30")
			}
			return erroJSONTribunal(http.StatusNotFound, "processo_nao_encontrado",
				"O processo não aparece no DataJud nem no DJEN. Processos recentes, eletrônicos sem publicação no diário ou em segredo de justiça podem ser consultados diretamente no portal do tribunal.",
				parsed.Tribunal, linkTribunal)
		}

		novasMovs, naCarteira, procCarteiraID := actions.SincronizarMovimentacoesDeConsulta(r, cliente.ID, proc)

		acompEstado := actions.ObterEstadoAcompanhamento(r, cliente, parsed.Formatado)
		if user := models.CurrentUser(r); user != nil && user.IsAdmin() {
			acompEstado.AcompanhamentoHabilitado = true
		}

		respMap := map[string]any{
			"ok":               true,
			"consultado_em":    date.Now(r).UTC().Format(time.RFC3339),
			"tempo_ms":         time.Since(inicio).Milliseconds(),
			"avisos":           avisos,
			"rastreabilidade":  rastro,
			"processo":         *proc,
			"acompanhamento":   acompEstado,
			"status_tribunais": services.From(r).Orquestrador.ListarStatusTribunais(),
		}
		if naCarteira {
			respMap["carteira_sincronizada"] = map[string]any{
				"processo_id":         procCarteiraID,
				"novas_movimentacoes": novasMovs,
			}
			user := models.CurrentUser(r)
			if user != nil && (cliente.GedHabilitado || user.IsAdmin()) && procCarteiraID > 0 {
				type gedMiniRow struct {
					ID           int64     `json:"id" db:"id"`
					UUID         string    `json:"uuid" db:"uuid"`
					OwnerUserID  int64     `json:"owner_user_id" db:"owner_user_id"`
					OwnerNome    string    `json:"owner_nome" db:"owner_nome"`
					Visibilidade string    `json:"visibilidade" db:"visibilidade"`
					Titulo       string    `json:"titulo" db:"titulo"`
					Categoria    string    `json:"categoria" db:"categoria"`
					NomeOriginal string    `json:"nome_original" db:"nome_original"`
					TamanhoBytes int64     `json:"tamanho_bytes" db:"tamanho_bytes"`
					CreatedAt    time.Time `json:"created_at" db:"created_at"`
				}
				docsGed, gErr := db.Select[gedMiniRow](r, `
					SELECT gd.id, gd.uuid, gd.owner_user_id, COALESCE(u.name, '') AS owner_nome,
					       gd.visibilidade, gd.titulo, gd.categoria, gd.nome_original, gd.tamanho_bytes, gd.created_at
					FROM ged_documentos gd
					LEFT JOIN users u ON u.id = gd.owner_user_id
					WHERE gd.escopo_tenant = 'portal'
					  AND gd.cliente_id = ?
					  AND gd.processo_juridico_id = ?
					  AND (gd.visibilidade = 'escritorio' OR gd.owner_user_id = ?)
					ORDER BY gd.id DESC
				`, cliente.ID, procCarteiraID, user.ID)
				if gErr == nil && len(docsGed) > 0 {
					respMap["documentos_ged"] = docsGed
				}
			}
		}
		return web.JSON(respMap)
	})
}

func AcompanharProcesso(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}
	user := models.CurrentUser(r)
	if !cliente.AcompanhamentoHabilitado && (user == nil || !user.IsAdmin()) {
		return erroJSON(http.StatusForbidden, "recurso_nao_habilitado",
			"O acompanhamento de processos não está habilitado no seu plano. Solicite a liberação ao administrador.")
	}
	if user != nil && user.IsAdmin() {
		cliente.AcompanhamentoHabilitado = true
	}
	var input struct {
		Numero           string `json:"numero"`
		NotificarCliente bool   `json:"notificar_cliente"`
	}
	if err := r.BindInto(&input); err != nil || strings.TrimSpace(input.Numero) == "" {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe o número CNJ do processo.")
	}
	estado, err := actions.AtivarAcompanhamentoProcesso(r, cliente, input.Numero, input.NotificarCliente)
	if err != nil {
		if errors.Is(err, actions.ErrAcompanhamentoNaoHabilitado) {
			return erroJSON(http.StatusForbidden, "recurso_nao_habilitado", err.Error())
		}
		return erroJSON(http.StatusUnprocessableEntity, "numero_invalido", err.Error())
	}
	return web.JSON(map[string]any{
		"ok":             true,
		"acompanhamento": estado,
	})
}

func PararAcompanhamentoProcesso(r *web.Request) *web.Response {
	cliente, fail := portalctx.ResolveClienteWeb(r)
	if fail != nil {
		return fail
	}
	var input struct {
		Numero string `json:"numero"`
	}
	if err := r.BindInto(&input); err != nil || strings.TrimSpace(input.Numero) == "" {
		return erroJSON(http.StatusUnprocessableEntity, "entrada_invalida", "Informe o número CNJ do processo.")
	}
	estado, err := actions.PararAcompanhamentoProcesso(r, cliente, input.Numero)
	if err != nil {
		return erroJSON(http.StatusUnprocessableEntity, "numero_invalido", err.Error())
	}
	return web.JSON(map[string]any{
		"ok":             true,
		"acompanhamento": estado,
	})
}

func erroJSON(status int, codigo, mensagem string) *web.Response {
	return erroJSONTribunal(status, codigo, mensagem, "", "")
}

func erroJSONTribunal(status int, codigo, mensagem, tribunal, linkTribunal string) *web.Response {
	return web.JSON(domain.RespostaErro{
		OK: false,
		Erro: domain.ErroCorpo{
			Codigo:       codigo,
			Mensagem:     mensagem,
			Tribunal:     tribunal,
			LinkTribunal: linkTribunal,
		},
	}).WithStatus(status)
}

func mapFonteErro(err error) *web.Response {
	return mapFonteErroTribunal(err, "", "")
}

func mapFonteErroTribunal(err error, tribunal, linkTribunal string) *web.Response {
	var apiErr *domain.ErroAPI
	if errors.Is(err, domain.ErrFonteIndisponivel) || (errors.As(err, &apiErr) && apiErr.Status == http.StatusServiceUnavailable) {
		return erroJSONTribunal(http.StatusServiceUnavailable, "fonte_indisponivel",
			"A fonte oficial do CNJ não respondeu. Tente novamente em instantes.", tribunal, linkTribunal).
			WithHeader("Retry-After", "30")
	}
	return erroJSONTribunal(http.StatusBadGateway, "falha_na_fonte",
		"A fonte oficial do CNJ devolveu uma resposta inesperada.", tribunal, linkTribunal)
}
