package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/juridico/cnj"
	"app/juridico/orquestrador"
	"app/models"
)

var ErrAcompanhamentoNaoHabilitado = errors.New("o acompanhamento de processos não está habilitado no seu plano atual")

type EstadoAcompanhamento struct {
	Acompanhando             bool   `json:"acompanhando"`
	ProcessoID               int64  `json:"processo_id,omitempty"`
	AcompanhadoDesdeEm       string `json:"acompanhado_desde_em,omitempty"`
	AcompanhamentoHabilitado bool   `json:"acompanhamento_habilitado"`
	AlertasHabilitados       bool   `json:"alertas_habilitados"`
	NotificarAdvogado        bool   `json:"notificar_advogado"`
	NotificarCliente         bool   `json:"notificar_cliente"`
}

func ObterEstadoAcompanhamento(ctx context.Context, cli models.Cliente, numeroCNJ string) EstadoAcompanhamento {
	res := EstadoAcompanhamento{
		AcompanhamentoHabilitado: cli.AcompanhamentoHabilitado,
		AlertasHabilitados:       cli.AlertasHabilitados && cli.AlertaEmailAtivo,
	}
	parsed := cnj.Parse(numeroCNJ)
	if !parsed.Valido || cli.ID <= 0 {
		return res
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("cliente_id", cli.ID).
		WhereEq("numero_cnj", parsed.Formatado).
		First(ctx)
	if err != nil {
		return res
	}

	res.ProcessoID = proc.ID
	res.NotificarAdvogado = proc.NotificarAdvogado
	res.NotificarCliente = proc.NotificarCliente
	res.Acompanhando = proc.NotificarAdvogado || proc.NotificarCliente || proc.AcompanhadoDesdeEm != nil
	if proc.AcompanhadoDesdeEm != nil && !proc.AcompanhadoDesdeEm.IsZero() {
		res.AcompanhadoDesdeEm = proc.AcompanhadoDesdeEm.UTC().Format(time.RFC3339)
	}
	return res
}

// AtivarAcompanhamentoProcesso registra o processo na carteira (se necessário), importa o histórico
// local do snapshot L2 de forma silenciosa (ponto inicial) e ativa o acompanhamento por e-mail.
func AtivarAcompanhamentoProcesso(ctx context.Context, cli models.Cliente, numeroCNJ string, notificarCliente bool) (EstadoAcompanhamento, error) {
	if !cli.AcompanhamentoHabilitado {
		return EstadoAcompanhamento{}, ErrAcompanhamentoNaoHabilitado
	}
	parsed := cnj.Parse(numeroCNJ)
	if !parsed.Valido {
		return EstadoAcompanhamento{}, ErrNumeroCNJInvalido
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("cliente_id", cli.ID).
		WhereEq("numero_cnj", parsed.Formatado).
		First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return EstadoAcompanhamento{}, err
		}
		proc = models.ProcessoJuridico{
			ClienteID: cli.ID,
			NumeroCNJ: parsed.Formatado,
			Tribunal:  parsed.Tribunal,
			Fase:      "conhecimento",
		}
		if cErr := model.Create(ctx, &proc); cErr != nil {
			return EstadoAcompanhamento{}, cErr
		}
	}

	// Ponto inicial do acompanhamento: desativa notificações enquanto absorve o histórico L2 existente
	proc.NotificarAdvogado = false
	proc.NotificarCliente = false
	if snapL2, _, _, okL2 := orquestrador.NovaSQLitePersistencia().ObterSnapshot(ctx, parsed.Digitos); okL2 && snapL2 != nil {
		_ = SincronizarMovimentacoesEmProcExistente(ctx, &proc, snapL2)
	}

	now := time.Now().UTC()
	proc.NotificarAdvogado = true
	proc.NotificarCliente = notificarCliente && proc.ClienteAdvogadoID != nil && *proc.ClienteAdvogadoID > 0
	if proc.AcompanhadoDesdeEm == nil {
		proc.AcompanhadoDesdeEm = &now
	}
	if err := model.Save(ctx, &proc); err != nil {
		return EstadoAcompanhamento{}, err
	}

	return ObterEstadoAcompanhamento(ctx, cli, parsed.Formatado), nil
}

// PararAcompanhamentoProcesso desativa notificações do processo e remove alertas ainda pendentes.
func PararAcompanhamentoProcesso(ctx context.Context, cli models.Cliente, numeroCNJ string) (EstadoAcompanhamento, error) {
	parsed := cnj.Parse(numeroCNJ)
	if !parsed.Valido {
		return EstadoAcompanhamento{}, ErrNumeroCNJInvalido
	}

	proc, err := model.Query[models.ProcessoJuridico]().
		WhereEq("cliente_id", cli.ID).
		WhereEq("numero_cnj", parsed.Formatado).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return ObterEstadoAcompanhamento(ctx, cli, parsed.Formatado), nil
		}
		return EstadoAcompanhamento{}, err
	}

	proc.NotificarAdvogado = false
	proc.NotificarCliente = false
	proc.AcompanhadoDesdeEm = nil
	if err := model.Save(ctx, &proc); err != nil {
		return EstadoAcompanhamento{}, err
	}

	_, _ = db.Exec(ctx, `DELETE FROM fila_alertas_processos WHERE processo_juridico_id = ? AND status = 'pendente'`, proc.ID)
	return ObterEstadoAcompanhamento(ctx, cli, parsed.Formatado), nil
}

var ErrNumeroCNJInvalido = errString("número CNJ inválido")

type errString string

func (e errString) Error() string { return string(e) }

func NormalizarCNJ(raw string) string {
	if p := cnj.Parse(strings.TrimSpace(raw)); p.Valido {
		return p.Formatado
	}
	return strings.TrimSpace(raw)
}
