package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rolezin/rolezin-core/internal/app/eventsvc"
	"github.com/rolezin/rolezin-core/internal/app/participationsvc"
	"github.com/rolezin/rolezin-core/internal/app/socialsvc"
	"github.com/rolezin/rolezin-core/internal/app/usersvc"
	"github.com/rs/zerolog"
)

// NewRouter monta a árvore HTTP do Core.
//
// O Core expõe DOIS namespaces:
//   /healthz, /readyz        → públicos, infra
//   /internal/v1/...         → exigem X-Internal-Token + X-Actor-Id
//
// Não existe rota pública neste serviço — tudo passa pelo Edge.
func NewRouter(
	log zerolog.Logger,
	internalToken string,
	userSvc *usersvc.Service,
	socialSvc *socialsvc.Service,
	eventSvc *eventsvc.Service,
	participationSvc *participationsvc.Service,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RealIP)
	r.Use(chimw.RequestID)
	r.Use(loggerMiddleware(log))
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(15 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	}))

	// Health
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Internal API — somente acessível com X-Internal-Token.
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(internalAuth(internalToken))
		r.Use(actorContext()) // popula request context com X-Actor-Id

		mountSocial(r, socialSvc, userSvc)
		mountEvents(r, eventSvc, participationSvc)
	})

	return r
}
