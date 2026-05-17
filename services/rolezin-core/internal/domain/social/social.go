package social

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Edge no grafo: follower → following.
type Edge struct {
	FollowerID  uuid.UUID
	FollowingID uuid.UUID
	CreatedAt   time.Time
}

// UserSnapshot é a projeção que retornamos em listas (followers/following).
type UserSnapshot struct {
	ID        uuid.UUID
	Handle    string
	Name      string
	AvatarURL *string
}

type ListPage struct {
	Items      []UserSnapshot
	NextCursor *string
}

// Repository é o port do grafo social.
type Repository interface {
	Follow(ctx context.Context, follower, following uuid.UUID) (bool, error) // bool = criou?
	Unfollow(ctx context.Context, follower, following uuid.UUID) (bool, error)
	IsFollowing(ctx context.Context, follower, following uuid.UUID) (bool, error)
	ListFollowers(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int) (ListPage, error)
	ListFollowing(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int) (ListPage, error)
}
