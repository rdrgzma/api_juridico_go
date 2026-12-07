package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/juridico/apikey"
	"app/services"
	"app/support/buildinfo"
)

type (
	requestIDKey  struct{}
	identidadeKey struct{}
	auditStateKey struct{}
)

type CotaInfo struct {
	Limite   int64
	Usado    int64
	Cobravel bool
}

type AuditState struct {
	UsoID      int64
	CotaInfo   *CotaInfo
	Identidade *apikey.Identidade
}

func RequestIDFrom(ctx context.Context) string {
	if val, ok := ctx.Value(requestIDKey{}).(string); ok {
		return val
	}
	return ""
}

func IdentidadeFrom(ctx context.Context) *apikey.Identidade {
	if val, ok := ctx.Value(identidadeKey{}).(*apikey.Identidade); ok {
		return val
	}
	return nil
}

func auditStateFrom(ctx context.Context) *AuditState {
	if val, ok := ctx.Value(auditStateKey{}).(*AuditState); ok {
		return val
	}
	return nil
}

type APIEnvelope struct{}

func (APIEnvelope) Handle(r *web.Request, next web.Next) *web.Response {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	reqID := hex.EncodeToString(buf)

	audit := &AuditState{}
	ctx := context.WithValue(r.Context(), requestIDKey{}, reqID)
	ctx = context.WithValue(ctx, auditStateKey{}, audit)
	req := r.WithContext(ctx)

	inicio := time.Now()
	res := next(req)
	duracaoMs := time.Since(inicio).Milliseconds()

	res.Header.Set("X-Request-ID", reqID)
	res.Header.Set("X-API-Version", buildinfo.Current().Versao)
	res.Header.Set("X-Content-Type-Options", "nosniff")
	res.Header.Set("X-Frame-Options", "DENY")
	res.Header.Set("Referrer-Policy", "no-referrer")
	res.Header.Set("Cache-Control", "no-store")
	res.Header.Set("Cross-Origin-Resource-Policy", "cross-origin")
	res.Header.Set("Permissions-Policy", "geolocation=(), camera=(), microphone=()")

	status := res.Status
	if status == 0 {
		status = http.StatusOK
	}

	if audit.CotaInfo != nil {
		usado := audit.CotaInfo.Usado
		if audit.CotaInfo.Cobravel && status >= 400 {
			usado--
		}
		if usado < 0 {
			usado = 0
		}
		restante := audit.CotaInfo.Limite - usado
		if restante < 0 {
			restante = 0
		}
		res.Header.Set("X-Cota-Limite", strconv.FormatInt(audit.CotaInfo.Limite, 10))
		res.Header.Set("X-Cota-Usada", strconv.FormatInt(usado, 10))
		res.Header.Set("X-Cota-Restante", strconv.FormatInt(restante, 10))
	}

	if audit.UsoID > 0 {
		if err := services.From(req).APIKeys.FinalizarUso(req, audit.UsoID, status, duracaoMs, r.URL.Path); err != nil {
			slog.WarnContext(req, "Falha ao finalizar registro de uso da API.", "uso_id", audit.UsoID, "err", err)
		}
	}

	return res
}
