package orquestrador

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/juridico/domain"
)

// StorePersistencia abstrai o Cache Persistente L2 (Stale-While-Revalidate) e a
// fila assíncrona de re-tentativa para processos cujos tribunais sofreram 429/timeout no CNJ.
type StorePersistencia interface {
	SalvarSnapshot(ctx context.Context, proc *domain.Processo, temDataJud bool)
	ObterSnapshot(ctx context.Context, numeroDigitos string) (proc *domain.Processo, atualizadoEm time.Time, temDataJud bool, ok bool)
	EnfileirarRetry(ctx context.Context, numeroDigitos, numeroFormatado, tribunal, motivo string) bool
	RemoverRetry(ctx context.Context, numeroDigitos string)
}

type FilaRetryCNJ struct {
	ID                 int64     `db:"id" json:"id"`
	NumeroDigitos      string    `db:"numero_digitos" json:"numero_digitos"`
	NumeroFormatado    string    `db:"numero_formatado" json:"numero_formatado"`
	Tribunal           string    `db:"tribunal" json:"tribunal"`
	Tentativas         int       `db:"tentativas" json:"tentativas"`
	ProximaTentativaEm time.Time `db:"proxima_tentativa_em" json:"proxima_tentativa_em"`
	UltimoErro         string    `db:"ultimo_erro" json:"ultimo_erro"`
}

type SQLitePersistencia struct{}

func NovaSQLitePersistencia() *SQLitePersistencia {
	return &SQLitePersistencia{}
}

func safeDBExec(fn func()) {
	defer func() {
		_ = recover()
	}()
	fn()
}

func (s *SQLitePersistencia) SalvarSnapshot(ctx context.Context, proc *domain.Processo, temDataJud bool) {
	_ = s.SalvarSnapshotComColeta(ctx, proc, temDataJud, time.Now().UTC())
}

// SalvarSnapshotComColeta persiste o snapshot protegendo contra gravações fora de ordem
// (coletadoEm mais antigo que atualizado_em já salvo) e contra respostas parciais.
func (s *SQLitePersistencia) SalvarSnapshotComColeta(ctx context.Context, proc *domain.Processo, temDataJud bool, coletadoEm time.Time) error {
	if s == nil || ctx == nil || proc == nil || strings.TrimSpace(proc.NumeroDigitos) == "" {
		return nil
	}
	if coletadoEm.IsZero() {
		coletadoEm = time.Now().UTC()
	} else {
		coletadoEm = coletadoEm.UTC()
	}

	var opErr error
	safeDBExec(func() {
		type existingRow struct {
			PayloadJSON  string    `db:"payload_json"`
			TemDataJud   int       `db:"tem_datajud"`
			AtualizadoEm time.Time `db:"atualizado_em"`
		}
		rows, err := db.Select[existingRow](ctx, `
			SELECT payload_json, tem_datajud, atualizado_em
			FROM cache_processos_cnj
			WHERE numero_digitos = ?
			LIMIT 1
		`, proc.NumeroDigitos)
		if err == nil && len(rows) > 0 {
			ex := rows[0]
			// 1. Protege contra gravação fora de ordem (coleta mais antiga chegando depois)
			if !ex.AtualizadoEm.IsZero() && coletadoEm.Before(ex.AtualizadoEm.UTC()) {
				return
			}
			// 2. Nunca sobrescreve histórico DataJud com resposta parcial somente do DJEN
			if ex.TemDataJud == 1 && !temDataJud {
				return
			}
			// 3. Protege contra downgrade parcial quando ambos são DataJud
			if ex.TemDataJud == 1 && temDataJud && ex.PayloadJSON != "" {
				var exProc domain.Processo
				if uErr := json.Unmarshal([]byte(ex.PayloadJSON), &exProc); uErr == nil {
					// Se a nova resposta tem menos movimentações E última movimentação mais antiga, rejeita downgrade
					if len(proc.Movimentacoes) < len(exProc.Movimentacoes) &&
						exProc.DataUltimaMovimentacao != "" &&
						(proc.DataUltimaMovimentacao == "" || proc.DataUltimaMovimentacao < exProc.DataUltimaMovimentacao) {
						return
					}
					// Preserva publicações DJEN já coletadas se a atualização em background trouxe apenas DataJud
					if len(proc.Publicacoes) == 0 && len(exProc.Publicacoes) > 0 {
						cp := *proc
						cp.Publicacoes = exProc.Publicacoes
						cp.Totais.Publicacoes = len(exProc.Publicacoes)
						temComunica := false
						for _, f := range cp.Fontes {
							if f == string(domain.FonteComunica) {
								temComunica = true
								break
							}
						}
						if !temComunica {
							cp.Fontes = append(append([]string(nil), cp.Fontes...), string(domain.FonteComunica))
						}
						proc = &cp
					}
				}
			}
		}

		raw, mErr := json.Marshal(proc)
		if mErr != nil {
			opErr = mErr
			return
		}
		djFlag := 0
		if temDataJud {
			djFlag = 1
		}

		_, execErr := db.Exec(ctx, `
			INSERT INTO cache_processos_cnj (numero_digitos, numero_formatado, tribunal, payload_json, tem_datajud, atualizado_em)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(numero_digitos) DO UPDATE SET
				numero_formatado = excluded.numero_formatado,
				tribunal         = excluded.tribunal,
				payload_json     = excluded.payload_json,
				tem_datajud      = excluded.tem_datajud,
				atualizado_em    = excluded.atualizado_em
			WHERE excluded.tem_datajud = 1 OR cache_processos_cnj.tem_datajud = 0
		`, proc.NumeroDigitos, proc.Numero, proc.Tribunal, string(raw), djFlag, coletadoEm)
		opErr = execErr
	})
	return opErr
}

func (s *SQLitePersistencia) ObterSnapshot(ctx context.Context, numeroDigitos string) (*domain.Processo, time.Time, bool, bool) {
	if s == nil || ctx == nil || strings.TrimSpace(numeroDigitos) == "" {
		return nil, time.Time{}, false, false
	}

	type snapRow struct {
		PayloadJSON  string    `db:"payload_json"`
		TemDataJud   int       `db:"tem_datajud"`
		AtualizadoEm time.Time `db:"atualizado_em"`
	}

	var (
		rows []snapRow
		err  error
	)
	safeDBExec(func() {
		rows, err = db.Select[snapRow](ctx, `
			SELECT payload_json, tem_datajud, atualizado_em
			FROM cache_processos_cnj
			WHERE numero_digitos = ?
			LIMIT 1
		`, numeroDigitos)
	})
	if err != nil || len(rows) == 0 || rows[0].PayloadJSON == "" {
		return nil, time.Time{}, false, false
	}

	var proc domain.Processo
	if err := json.Unmarshal([]byte(rows[0].PayloadJSON), &proc); err != nil {
		return nil, time.Time{}, false, false
	}

	// Reconstrói Partes (omitido em JSON direto) a partir dos Polos persistidos
	if len(proc.Partes) == 0 {
		total := len(proc.Polos.Ativo) + len(proc.Polos.Passivo) + len(proc.Polos.Terceiros)
		if total > 0 {
			partes := make([]domain.Parte, 0, total)
			partes = append(partes, proc.Polos.Ativo...)
			partes = append(partes, proc.Polos.Passivo...)
			partes = append(partes, proc.Polos.Terceiros...)
			proc.Partes = partes
		}
	}

	return &proc, rows[0].AtualizadoEm, rows[0].TemDataJud == 1, true
}

func (s *SQLitePersistencia) EnfileirarRetry(ctx context.Context, numeroDigitos, numeroFormatado, tribunal, motivo string) bool {
	return s.EnfileirarRetryComEspera(ctx, numeroDigitos, numeroFormatado, tribunal, motivo, 0)
}

func (s *SQLitePersistencia) EnfileirarRetryComEspera(ctx context.Context, numeroDigitos, numeroFormatado, tribunal, motivo string, retryAfterSeg int) bool {
	if s == nil || ctx == nil || strings.TrimSpace(numeroDigitos) == "" {
		return false
	}
	now := time.Now().UTC()
	espera := 90 * time.Second
	if retryAfterSeg > 0 {
		ra := time.Duration(retryAfterSeg) * time.Second
		if ra > time.Hour {
			ra = time.Hour
		}
		if ra > espera {
			espera = ra
		}
	}
	proxima := now.Add(espera)
	if len(motivo) > 400 {
		motivo = motivo[:400]
	}

	var enfileirado bool
	safeDBExec(func() {
		_, err := db.Exec(ctx, `
			INSERT INTO fila_sincronizacao_cnj
				(numero_digitos, numero_formatado, tribunal, tentativas, proxima_tentativa_em, ultimo_erro, criado_em, atualizado_em)
			VALUES (?, ?, ?, 0, ?, ?, ?, ?)
			ON CONFLICT(numero_digitos) DO UPDATE SET
				proxima_tentativa_em = CASE
					WHEN excluded.proxima_tentativa_em > fila_sincronizacao_cnj.proxima_tentativa_em THEN excluded.proxima_tentativa_em
					ELSE fila_sincronizacao_cnj.proxima_tentativa_em
				END,
				ultimo_erro   = excluded.ultimo_erro,
				atualizado_em = excluded.atualizado_em
		`, numeroDigitos, numeroFormatado, tribunal, proxima, motivo, now, now)
		if err == nil {
			enfileirado = true
		}
	})
	return enfileirado
}

func (s *SQLitePersistencia) RemoverRetry(ctx context.Context, numeroDigitos string) {
	if s == nil || ctx == nil || strings.TrimSpace(numeroDigitos) == "" {
		return
	}
	safeDBExec(func() {
		_, _ = db.Exec(ctx, `DELETE FROM fila_sincronizacao_cnj WHERE numero_digitos = ?`, numeroDigitos)
	})
}

func ListarRetriesVencidos(ctx context.Context, limite int) ([]FilaRetryCNJ, error) {
	if limite <= 0 {
		limite = 50
	}
	now := time.Now().UTC()
	return db.Select[FilaRetryCNJ](ctx, `
		SELECT id, numero_digitos, numero_formatado, tribunal, tentativas, proxima_tentativa_em, ultimo_erro
		FROM fila_sincronizacao_cnj
		WHERE proxima_tentativa_em <= ?
		ORDER BY proxima_tentativa_em ASC
		LIMIT ?
	`, now, limite)
}

func ReagendarOuExpirarRetry(ctx context.Context, item FilaRetryCNJ, motivo string) {
	_, _, _ = ReagendarOuExpirarRetryComEspera(ctx, item, motivo, 0)
}

func ReagendarOuExpirarRetryComEspera(ctx context.Context, item FilaRetryCNJ, motivo string, retryAfterSeg int) (reagendado bool, expirou bool, err error) {
	novasTentativas := item.Tentativas + 1
	if novasTentativas >= 10 {
		_, err = db.Exec(ctx, `DELETE FROM fila_sincronizacao_cnj WHERE id = ?`, item.ID)
		return false, true, err
	}

	// Backoff progressivo: 2m -> 5m -> 15m -> 30m -> 60m (respeitando Retry-After quando maior)
	var espera time.Duration
	switch {
	case novasTentativas <= 1:
		espera = 2 * time.Minute
	case novasTentativas == 2:
		espera = 5 * time.Minute
	case novasTentativas == 3:
		espera = 15 * time.Minute
	case novasTentativas == 4:
		espera = 30 * time.Minute
	default:
		espera = 60 * time.Minute
	}
	if retryAfterSeg > 0 {
		ra := time.Duration(retryAfterSeg) * time.Second
		if ra > 2*time.Hour {
			ra = 2 * time.Hour
		}
		if ra > espera {
			espera = ra
		}
	}

	now := time.Now().UTC()
	if len(motivo) > 400 {
		motivo = motivo[:400]
	}
	_, err = db.Exec(ctx, `
		UPDATE fila_sincronizacao_cnj
		SET tentativas = ?, proxima_tentativa_em = ?, ultimo_erro = ?, atualizado_em = ?
		WHERE id = ?
	`, novasTentativas, now.Add(espera), motivo, now, item.ID)
	return err == nil, false, err
}

type ExecucaoFilaCNJMetricas struct {
	Origem             string `json:"origem" db:"origem"`
	UltimaExecucaoEm   string `json:"ultima_execucao_em" db:"finalizada_em"`
	DuracaoMs          int64  `json:"duracao_ms" db:"duracao_ms"`
	ItensProcessados   int    `json:"itens_processados" db:"itens_processados"`
	ItensConcluidos    int    `json:"itens_concluidos" db:"itens_concluidos"`
	ItensReagendados   int    `json:"itens_reagendados" db:"itens_reagendados"`
	ItensComErro       int    `json:"itens_com_erro" db:"itens_com_erro"`
	PendentesRestantes int    `json:"pendentes_restantes" db:"pendentes_restantes"`
	IdadeMaisAntigoSeg int64  `json:"idade_mais_antigo_seg" db:"idade_mais_antigo_seg"`
	UltimoErro         string `json:"ultimo_erro" db:"ultimo_erro"`
}

func RegistrarExecucaoFilaCNJ(
	ctx context.Context,
	origem string,
	iniciadaEm time.Time,
	finalizadaEm time.Time,
	processados int,
	concluidos int,
	reagendados int,
	comErro int,
	ultimoErro string,
) (int, int64) {
	if ctx == nil {
		return 0, 0
	}
	if origem == "" {
		origem = "scheduler"
	}
	if len(ultimoErro) > 300 {
		ultimoErro = ultimoErro[:300]
	}

	pendentes, idadeSeg := ObterPendenciasFilaCNJ(ctx)
	durMs := finalizadaEm.Sub(iniciadaEm).Milliseconds()
	if durMs < 0 {
		durMs = 0
	}

	safeDBExec(func() {
		_, _ = db.Exec(ctx, `
			INSERT INTO execucoes_fila_cnj
				(origem, iniciada_em, finalizada_em, duracao_ms, itens_processados, itens_concluidos, itens_reagendados, itens_com_erro, pendentes_restantes, idade_mais_antigo_seg, ultimo_erro)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, origem, iniciadaEm.UTC(), finalizadaEm.UTC(), durMs, processados, concluidos, reagendados, comErro, pendentes, idadeSeg, ultimoErro)
	})
	return pendentes, idadeSeg
}

func ObterPendenciasFilaCNJ(ctx context.Context) (pendentes int, idadeMaisAntigoSeg int64) {
	if ctx == nil {
		return 0, 0
	}
	type row struct {
		Total      int        `db:"total"`
		MaisAntigo *time.Time `db:"mais_antigo"`
	}
	var rows []row
	safeDBExec(func() {
		rows, _ = db.Select[row](ctx, `
			SELECT COUNT(*) AS total, MIN(criado_em) AS mais_antigo
			FROM fila_sincronizacao_cnj
		`)
	})
	if len(rows) == 0 {
		return 0, 0
	}
	pendentes = rows[0].Total
	if rows[0].MaisAntigo != nil && !rows[0].MaisAntigo.IsZero() {
		idade := int64(time.Since(rows[0].MaisAntigo.UTC()).Seconds())
		if idade > 0 {
			idadeMaisAntigoSeg = idade
		}
	}
	return pendentes, idadeMaisAntigoSeg
}

func ObterResumoFilaCNJAdmin(ctx context.Context) ExecucaoFilaCNJMetricas {
	pendentes, idadeSeg := ObterPendenciasFilaCNJ(ctx)
	res := ExecucaoFilaCNJMetricas{
		PendentesRestantes: pendentes,
		IdadeMaisAntigoSeg: idadeSeg,
	}
	if ctx == nil {
		return res
	}
	type execRow struct {
		Origem           string    `db:"origem"`
		FinalizadaEm     time.Time `db:"finalizada_em"`
		DuracaoMs        int64     `db:"duracao_ms"`
		ItensProcessados int       `db:"itens_processados"`
		ItensConcluidos  int       `db:"itens_concluidos"`
		ItensReagendados int       `db:"itens_reagendados"`
		ItensComErro     int       `db:"itens_com_erro"`
		UltimoErro       string    `db:"ultimo_erro"`
	}
	var rows []execRow
	safeDBExec(func() {
		rows, _ = db.Select[execRow](ctx, `
			SELECT origem, finalizada_em, duracao_ms, itens_processados, itens_concluidos, itens_reagendados, itens_com_erro, ultimo_erro
			FROM execucoes_fila_cnj
			ORDER BY id DESC
			LIMIT 1
		`)
	})
	if len(rows) > 0 {
		r := rows[0]
		res.Origem = r.Origem
		res.UltimaExecucaoEm = r.FinalizadaEm.UTC().Format(time.RFC3339)
		res.DuracaoMs = r.DuracaoMs
		res.ItensProcessados = r.ItensProcessados
		res.ItensConcluidos = r.ItensConcluidos
		res.ItensReagendados = r.ItensReagendados
		res.ItensComErro = r.ItensComErro
		res.UltimoErro = r.UltimoErro
	}
	return res
}
