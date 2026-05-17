package http

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rolezin/rolezin-core/internal/app/socialsvc"
	"github.com/rolezin/rolezin-core/internal/app/usersvc"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

func mountSocial(r chi.Router, svc *socialsvc.Service, _ *usersvc.Service) {
	r.Route("/social", func(r chi.Router) {
		r.Post("/follow/{userId}", followHandler(svc))
		r.Delete("/follow/{userId}", unfollowHandler(svc))
		r.Get("/{userId}/followers", listFollowersHandler(svc))
		r.Get("/{userId}/following", listFollowingHandler(svc))
	})
}

func followHandler(svc *socialsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		target, err := uuid.Parse(chi.URLParam(r, "userId"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_USER_ID", "userId inválido."))
			return
		}
		if err := svc.Follow(r.Context(), actor, target, traceFromCtx(r.Context())); err != nil {
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func unfollowHandler(svc *socialsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		target, err := uuid.Parse(chi.URLParam(r, "userId"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_USER_ID", "userId inválido."))
			return
		}
		if err := svc.Unfollow(r.Context(), actor, target, traceFromCtx(r.Context())); err != nil {
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func listFollowersHandler(svc *socialsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := uuid.Parse(chi.URLParam(r, "userId"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_USER_ID", "userId inválido."))
			return
		}
		cursor := parseCursor(r.URL.Query().Get("cursor"))
		limit := parseLimit(r.URL.Query().Get("limit"))
		page, err := svc.ListFollowers(r.Context(), userID, cursor, limit)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, page)
	}
}

func listFollowingHandler(svc *socialsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := uuid.Parse(chi.URLParam(r, "userId"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_USER_ID", "userId inválido."))
			return
		}
		cursor := parseCursor(r.URL.Query().Get("cursor"))
		limit := parseLimit(r.URL.Query().Get("limit"))
		page, err := svc.ListFollowing(r.Context(), userID, cursor, limit)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, page)
	}
}

func parseCursor(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return nil
	}
	return &t
}

func parseLimit(s string) int {
	if s == "" {
		return 30
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 || n > 100 {
		return 30
	}
	return n
}
