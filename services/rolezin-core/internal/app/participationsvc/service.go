package participationsvc

import (
	"context"

	"github.com/google/uuid"
	"github.com/rolezin/rolezin-core/internal/domain/event"
	"github.com/rolezin/rolezin-core/internal/domain/participation"
	"github.com/rolezin/rolezin-core/internal/infra/rabbitmq"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
	"github.com/rs/zerolog"
)

type Service struct {
	repo      participation.Repository
	events    event.Repository
	publisher *rabbitmq.Publisher
	log       zerolog.Logger
}

func New(r participation.Repository, e event.Repository, p *rabbitmq.Publisher, log zerolog.Logger) *Service {
	return &Service{repo: r, events: e, publisher: p, log: log}
}

func (s *Service) Join(ctx context.Context, actorID, eventID uuid.UUID, state participation.State, traceID string) (*participation.Participation, error) {
	e, err := s.events.ByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if e.Status == event.StatusCancelled || e.Status == event.StatusEnded {
		return nil, coreerrors.BadRequest("EVENT_CLOSED", "Rolê encerrado.")
	}
	// V2: respeitar visibility=private/secret + lista de convidados.
	p, err := s.repo.Upsert(ctx, participation.UpsertInput{
		EventID: eventID,
		UserID:  actorID,
		Role:    participation.RoleParticipant,
		State:   state,
	})
	if err != nil {
		return nil, err
	}
	if s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventParticipationJoined, map[string]any{
			"event_id": eventID.String(),
			"user_id":  actorID.String(),
			"role":     string(p.Role),
			"state":    string(p.State),
		}, traceID)
	}
	return p, nil
}

func (s *Service) Leave(ctx context.Context, actorID, eventID uuid.UUID, traceID string) error {
	if err := s.repo.Remove(ctx, eventID, actorID); err != nil {
		return err
	}
	if s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventParticipationLeft, map[string]any{
			"event_id": eventID.String(),
			"user_id":  actorID.String(),
			"reason":   "self",
		}, traceID)
	}
	return nil
}

func (s *Service) Ban(ctx context.Context, actorID, eventID, targetID uuid.UUID, traceID string) error {
	e, err := s.events.ByID(ctx, eventID)
	if err != nil {
		return err
	}
	if e.CreatorID != actorID {
		// V2: permitir moderators
		return coreerrors.Forbidden("FORBIDDEN", "Apenas o criador pode banir.")
	}
	if targetID == e.CreatorID {
		return coreerrors.BadRequest("CANNOT_BAN_CREATOR", "Criador não pode ser banido.")
	}
	if _, err := s.repo.SetState(ctx, eventID, targetID, participation.StateBanned); err != nil {
		return err
	}
	if s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventParticipationLeft, map[string]any{
			"event_id": eventID.String(),
			"user_id":  targetID.String(),
			"reason":   "banned",
		}, traceID)
	}
	return nil
}
