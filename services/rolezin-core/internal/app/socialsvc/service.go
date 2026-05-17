package socialsvc

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rolezin/rolezin-core/internal/domain/social"
	"github.com/rolezin/rolezin-core/internal/infra/rabbitmq"
	"github.com/rs/zerolog"
)

// Service implementa as regras do grafo social. Toda mutação publica
// evento de domínio (idempotente — só publica se algo mudou de verdade).
type Service struct {
	repo      social.Repository
	publisher *rabbitmq.Publisher
	log       zerolog.Logger
}

func New(r social.Repository, p *rabbitmq.Publisher, log zerolog.Logger) *Service {
	return &Service{repo: r, publisher: p, log: log}
}

func (s *Service) Follow(ctx context.Context, follower, following uuid.UUID, traceID string) error {
	created, err := s.repo.Follow(ctx, follower, following)
	if err != nil {
		return err
	}
	if created && s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventSocialFollowCreated, map[string]any{
			"follower_id":  follower.String(),
			"following_id": following.String(),
		}, traceID)
	}
	return nil
}

func (s *Service) Unfollow(ctx context.Context, follower, following uuid.UUID, traceID string) error {
	removed, err := s.repo.Unfollow(ctx, follower, following)
	if err != nil {
		return err
	}
	if removed && s.publisher != nil {
		s.publisher.Publish(ctx, rabbitmq.EventSocialFollowRemoved, map[string]any{
			"follower_id":  follower.String(),
			"following_id": following.String(),
		}, traceID)
	}
	return nil
}

func (s *Service) ListFollowers(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int) (social.ListPage, error) {
	return s.repo.ListFollowers(ctx, userID, cursor, limit)
}

func (s *Service) ListFollowing(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int) (social.ListPage, error) {
	return s.repo.ListFollowing(ctx, userID, cursor, limit)
}
