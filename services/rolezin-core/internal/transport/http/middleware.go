package http

import (
	"context"
	"crypto/subtle"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type ctxKey string

const (
	ctxKeyActorID ctxKey = "actor_id"
	ctxKeyTrace   ctxKey = "trace_id"
)

// internalAuth bloqueia chamadas que não venham com o token correto.
// Comparação constant-time pra evitar timing leaks.
func internalAuth(expected string) func(http.Handler) http.Handler {
	exp := []byte(expected)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("X-Internal-Token")
			if subtle.ConstantTimeCompare([]byte(got), exp) != 1 {
				writeJSON(w, http.StatusUnauthorized, map[string]any{
					"error": map[string]string{
						"code":    "INTERNAL_TOKEN_REQUIRED",
						"message": "Forbidden.",
					},
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// actorContext extrai X-Actor-Id e injeta no context. Rotas que precisam
// de actor lêem com `actorFromCtx`.
func actorContext() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if v := r.Header.Get("X-Actor-Id"); v != "" {
				if id, err := uuid.Parse(v); err == nil {
					ctx = context.WithValue(ctx, ctxKeyActorID, id)
				}
			}
			if v := r.Header.Get("X-Request-Id"); v != "" {
				ctx = context.WithValue(ctx, ctxKeyTrace, v)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func actorFromCtx(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(ctxKeyActorID).(uuid.UUID)
	return v, ok
}

func traceFromCtx(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyTrace).(string)
	return v
}

// loggerMiddleware logs JSON estruturado por request.
func loggerMiddleware(log zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rw := &recordedWriter{ResponseWriter: w, status: 200}
			next.ServeHTTP(rw, r)
			log.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", rw.status).
				Dur("latency", time.Since(start)).
				Str("trace_id", r.Header.Get("X-Request-Id")).
				Msg("http")
		})
	}
}

type recordedWriter struct {
	http.ResponseWriter
	status int
}

func (w *recordedWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
