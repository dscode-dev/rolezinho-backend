package http

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rolezin/rolezin-core/internal/app/eventsvc"
	"github.com/rolezin/rolezin-core/internal/app/participationsvc"
	"github.com/rolezin/rolezin-core/internal/domain/event"
	"github.com/rolezin/rolezin-core/internal/domain/participation"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

func mountEvents(r chi.Router, svc *eventsvc.Service, partSvc *participationsvc.Service) {
	r.Route("/events", func(r chi.Router) {
		r.Post("/", createEventHandler(svc))
		r.Get("/nearby", nearbyEventsHandler(svc))
		r.Get("/{id}", getEventHandler(svc))
		r.Patch("/{id}", updateEventHandler(svc))
		r.Delete("/{id}", cancelEventHandler(svc))

		r.Post("/{id}/participation", joinHandler(partSvc))
		r.Delete("/{id}/participation", leaveHandler(partSvc))
		r.Post("/{id}/ban/{userId}", banHandler(partSvc))
	})
}

// ------- DTOs internos (Core ↔ Edge) -------

type createEventReq struct {
	Title         string     `json:"title"`
	Description   *string    `json:"description"`
	CoverURL      *string    `json:"cover_url"`
	CategoryID    *uuid.UUID `json:"category_id"`
	StartsAt      time.Time  `json:"starts_at"`
	EndsAt        *time.Time `json:"ends_at"`
	Visibility    string     `json:"visibility"`
	Latitude      float64    `json:"latitude"`
	Longitude     float64    `json:"longitude"`
	LocationLabel *string    `json:"location_label"`
	MaxAttendees  *int       `json:"max_attendees"`
}

type updateEventReq struct {
	Title         *string    `json:"title"`
	Description   *string    `json:"description"`
	CoverURL      *string    `json:"cover_url"`
	CategoryID    *uuid.UUID `json:"category_id"`
	StartsAt      *time.Time `json:"starts_at"`
	EndsAt        *time.Time `json:"ends_at"`
	Visibility    *string    `json:"visibility"`
	Status        *string    `json:"status"`
	LocationLabel *string    `json:"location_label"`
	MaxAttendees  *int       `json:"max_attendees"`
}

type joinReq struct {
	State string `json:"state"`
}

// ------- Handlers -------

func createEventHandler(svc *eventsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		var req createEventReq
		if err := decodeJSON(r, &req); err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_BODY", "JSON inválido."))
			return
		}
		in := event.CreateInput{
			CreatorID:     actor,
			Title:         req.Title,
			Description:   req.Description,
			CoverURL:      req.CoverURL,
			CategoryID:    req.CategoryID,
			StartsAt:      req.StartsAt,
			EndsAt:        req.EndsAt,
			Visibility:    event.Visibility(req.Visibility),
			Latitude:      req.Latitude,
			Longitude:     req.Longitude,
			LocationLabel: req.LocationLabel,
			MaxAttendees:  req.MaxAttendees,
		}
		e, err := svc.Create(r.Context(), actor, in, traceFromCtx(r.Context()))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, e)
	}
}

func nearbyEventsHandler(svc *eventsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		lat, err := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_LAT", "latitude inválido."))
			return
		}
		lng, err := strconv.ParseFloat(r.URL.Query().Get("longitude"), 64)
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_LNG", "longitude inválido."))
			return
		}
		radius := 10.0
		if v := r.URL.Query().Get("radius_km"); v != "" {
			if rk, err := strconv.ParseFloat(v, 64); err == nil {
				radius = rk
			}
		}
		var catID *uuid.UUID
		if v := r.URL.Query().Get("category_id"); v != "" {
			if id, err := uuid.Parse(v); err == nil {
				catID = &id
			}
		}
		events, err := svc.Nearby(r.Context(), event.NearbyFilter{
			Latitude:   lat,
			Longitude:  lng,
			RadiusKm:   radius,
			CategoryID: catID,
		})
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": events})
	}
}

func getEventHandler(svc *eventsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_ID", "id inválido."))
			return
		}
		e, err := svc.ByID(r.Context(), id)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, e)
	}
}

func updateEventHandler(svc *eventsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_ID", "id inválido."))
			return
		}
		var req updateEventReq
		if err := decodeJSON(r, &req); err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_BODY", "JSON inválido."))
			return
		}
		in := event.UpdateInput{
			Title:         req.Title,
			Description:   req.Description,
			CoverURL:      req.CoverURL,
			CategoryID:    req.CategoryID,
			StartsAt:      req.StartsAt,
			EndsAt:        req.EndsAt,
			LocationLabel: req.LocationLabel,
			MaxAttendees:  req.MaxAttendees,
		}
		if req.Visibility != nil {
			v := event.Visibility(*req.Visibility)
			in.Visibility = &v
		}
		if req.Status != nil {
			s := event.Status(*req.Status)
			in.Status = &s
		}
		e, err := svc.Update(r.Context(), actor, id, in, traceFromCtx(r.Context()))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, e)
	}
}

func cancelEventHandler(svc *eventsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_ID", "id inválido."))
			return
		}
		if err := svc.Cancel(r.Context(), actor, id, traceFromCtx(r.Context())); err != nil {
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func joinHandler(svc *participationsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		eventID, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_ID", "id inválido."))
			return
		}
		var req joinReq
		if err := decodeJSON(r, &req); err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_BODY", "JSON inválido."))
			return
		}
		state := participation.State(req.State)
		if state != participation.StateGoing && state != participation.StateInterested {
			writeErr(w, coreerrors.BadRequest("BAD_STATE", "state deve ser going|interested."))
			return
		}
		p, err := svc.Join(r.Context(), actor, eventID, state, traceFromCtx(r.Context()))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, p)
	}
}

func leaveHandler(svc *participationsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		eventID, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_ID", "id inválido."))
			return
		}
		if err := svc.Leave(r.Context(), actor, eventID, traceFromCtx(r.Context())); err != nil {
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func banHandler(svc *participationsvc.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFromCtx(r.Context())
		if !ok {
			writeErr(w, coreerrors.Unauthorized("NO_ACTOR", "Sem actor."))
			return
		}
		eventID, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_ID", "id inválido."))
			return
		}
		targetID, err := uuid.Parse(chi.URLParam(r, "userId"))
		if err != nil {
			writeErr(w, coreerrors.BadRequest("BAD_USER_ID", "userId inválido."))
			return
		}
		if err := svc.Ban(r.Context(), actor, eventID, targetID, traceFromCtx(r.Context())); err != nil {
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
