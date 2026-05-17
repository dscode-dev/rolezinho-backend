package eventsvc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rolezin/rolezin-core/internal/domain/event"
	"github.com/rolezin/rolezin-core/internal/infra/rabbitmq"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
	"github.com/rs/zerolog"
)

type Service struct {
	repo      event.Repository
	publisher *rabbitmq.Publisher
	log       zerolog.Logger
}

func New(r event.Repository, p *rabbitmq.Publisher, log zerolog.Logger) *Service {
	return &Service{repo: r, publisher: p, log: log}
}

func (s *Service) Create(ctx context.Context, actorID uuid.UUID, in event.CreateInput, traceID string) (*event.Event, error) {
	if in.CreatorID != actorID {
		return nil, coreerrors.Forbidden("FORBIDDEN", "Não permitido criar em nome de outro.")
	}
	if in.StartsAt.Before(time.Now().Add(-1 * time.Hour)) {
		return nil, coreerrors.BadRequest("INVALID_STARTS_AT", "starts_at no passado.")
	}
	if in.Latitude == 0 && in.Longitude == 0 {
		return nil, coreerrors.BadRequest("INVALID_COORDS", "Coordenadas inválidas.")
	}
	e, err := s.repo.Create(ctx, in)
	if err != nil {
		return nil, err
	}
	if s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventCreated, map[string]any{
			"event_id":    e.ID.String(),
			"creator_id":  e.CreatorID.String(),
			"title":       e.Title,
			"starts_at":   e.StartsAt.Format(time.RFC3339Nano),
			"ends_at":     formatTimePtr(e.EndsAt),
			"latitude":    e.Latitude,
			"longitude":   e.Longitude,
			"visibility":  string(e.Visibility),
			"status":      string(e.Status),
			"category_id": uuidPtrToString(e.CategoryID),
		}, traceID)
	}
	return e, nil
}

func (s *Service) Update(ctx context.Context, actorID, eventID uuid.UUID, in event.UpdateInput, traceID string) (*event.Event, error) {
	current, err := s.repo.ByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if current.CreatorID != actorID {
		// Em V2: aceitar moderators via event_participants.
		return nil, coreerrors.Forbidden("FORBIDDEN", "Apenas o criador pode editar.")
	}
	updated, err := s.repo.Update(ctx, eventID, in)
	if err != nil {
		return nil, err
	}
	if s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventUpdated, map[string]any{
			"event_id": updated.ID.String(),
			"actor_id": actorID.String(),
			"changes":  diff(current, updated),
		}, traceID)
	}
	return updated, nil
}

func (s *Service) ByID(ctx context.Context, id uuid.UUID) (*event.Event, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) Nearby(ctx context.Context, f event.NearbyFilter) ([]*event.Event, error) {
	return s.repo.Nearby(ctx, f)
}

func (s *Service) Cancel(ctx context.Context, actorID, eventID uuid.UUID, traceID string) error {
	e, err := s.repo.ByID(ctx, eventID)
	if err != nil {
		return err
	}
	if e.CreatorID != actorID {
		return coreerrors.Forbidden("FORBIDDEN", "Apenas o criador pode cancelar.")
	}
	if err := s.repo.Cancel(ctx, eventID); err != nil {
		return err
	}
	if s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventUpdated, map[string]any{
			"event_id": eventID.String(),
			"actor_id": actorID.String(),
			"changes":  map[string]any{"status": "cancelled"},
		}, traceID)
	}
	return nil
}

// diff produz um map { campo: novo_valor } comparando estados.
func diff(prev, cur *event.Event) map[string]any {
	d := map[string]any{}
	if prev.Title != cur.Title {
		d["title"] = cur.Title
	}
	if !equalStrPtr(prev.Description, cur.Description) {
		d["description"] = cur.Description
	}
	if !equalStrPtr(prev.CoverURL, cur.CoverURL) {
		d["cover_url"] = cur.CoverURL
	}
	if !prev.StartsAt.Equal(cur.StartsAt) {
		d["starts_at"] = cur.StartsAt.Format(time.RFC3339Nano)
	}
	if prev.Visibility != cur.Visibility {
		d["visibility"] = cur.Visibility
	}
	if prev.Status != cur.Status {
		d["status"] = cur.Status
	}
	return d
}

func equalStrPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func formatTimePtr(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.Format(time.RFC3339Nano)
}

func uuidPtrToString(u *uuid.UUID) any {
	if u == nil {
		return nil
	}
	return u.String()
}
