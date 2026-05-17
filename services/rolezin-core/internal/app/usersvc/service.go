package usersvc

import (
	"context"

	"github.com/google/uuid"
	"github.com/rolezin/rolezin-core/internal/domain/user"
)

type Service struct {
	repo user.Repository
}

func New(r user.Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) ByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) ExistsActive(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repo.ExistsActive(ctx, id)
}
