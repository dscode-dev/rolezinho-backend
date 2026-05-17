package user

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// User é a entidade canônica. O Core acessa users em modo read-only —
// o write path vive no Edge (NestJS).
type User struct {
	ID        uuid.UUID
	Handle    string
	Name      string
	AvatarURL *string
	Bio       *string
	Status    string
	CreatedAt time.Time
}

// Repository é o port de acesso a users.
type Repository interface {
	ByID(ctx context.Context, id uuid.UUID) (*User, error)
	ByHandle(ctx context.Context, handle string) (*User, error)
	ExistsActive(ctx context.Context, id uuid.UUID) (bool, error)
}
