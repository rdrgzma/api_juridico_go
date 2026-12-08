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
	if s == nil || ctx == nil || proc == nil || strings.TrimSpace(proc.NumeroDigitos) == "" {
		return
	}
	raw, err := json.Marshal(proc)
	if err != nil {
		return
	}
	djFlag := 0
	if temDataJud {
		djFlag = 1
	}
	now := time.Now().UTC()

	safeDBExec(func() {
		// Nunca sobrescreve um snapshot rico do DataJud (tem_datajud=1) com um snapshot parcial somente do DJEN (tem_datajud=0)
		_, _ = db.Exec(ctx, `
			INSERT INTO cache_processos_cnj (numero_digitos, numero_formatado, tribunal, payload_json, tem_datajud, atualizado_em)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(numero_digitos) DO UPDATE SET
				numero_formatado = excluded.numero_formatado,
				tribunal         = excluded.tribunal,
				payload_json     = excluded.payload_json,
				tem_datajud      = excluded.tem_datajud,
				atualizado_em    = excluded.atualizado_em
			WHERE excluded.tem_datajud = 1 OR cache_processos_cnj.tem_datajud = 0
		`, proc.NumeroDigitos, proc.Numero, proc.Tribunal, string(raw), djFlag, now)
	})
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
	if s == nil || ctx == nil || strings.TrimSpace(numeroDigitos) == "" {
		return false
	}
	now := time.Now().UTC()
	proxima := now.Add(90 * time.Second)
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
	novasTentativas := item.Tentativas + 1
	if novasTentativas >= 10 {
		_, _ = db.Exec(ctx, `DELETE FROM fila_sincronizacao_cnj WHERE id = ?`, item.ID)
		return
	}

	// Backoff progressivo: 2m -> 5m -> 15m -> 30m -> 60m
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

	now := time.Now().UTC()
	if len(motivo) > 400 {
		motivo = motivo[:400]
	}
	_, _ = db.Exec(ctx, `
		UPDATE fila_sincronizacao_cnj
		SET tentativas = ?, proxima_tentativa_em = ?, ultimo_erro = ?, atualizado_em = ?
		WHERE id = ?
	`, novasTentativas, now.Add(espera), motivo, now, item.ID)
}
