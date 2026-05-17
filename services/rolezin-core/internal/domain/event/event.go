package event

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Visibility define quem pode ver o rolê.
type Visibility string

const (
	VisibilityPublic  Visibility = "public"
	VisibilityPrivate Visibility = "private"
	VisibilitySecret  Visibility = "secret"
)

// Status do rolê no ciclo de vida.
type Status string

const (
	StatusDraft     Status = "draft"
	StatusScheduled Status = "scheduled"
	StatusLive      Status = "live"
	StatusEnded     Status = "ended"
	StatusCancelled Status = "cancelled"
)

// Event é a entidade central do domínio Core.
type Event struct {
	ID                uuid.UUID
	CreatorID         uuid.UUID
	Title             string
	Description       *string
	CoverURL          *string
	CategoryID        *uuid.UUID
	StartsAt          time.Time
	EndsAt            *time.Time
	Visibility        Visibility
	Status            Status
	Latitude          float64
	Longitude         float64
	LocationLabel     *string
	MaxAttendees      *int
	ParticipantsCount int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CreateInput é o que o caso de uso recebe (sem ID, contagem, etc.).
type CreateInput struct {
	CreatorID     uuid.UUID
	Title         string
	Description   *string
	CoverURL      *string
	CategoryID    *uuid.UUID
	StartsAt      time.Time
	EndsAt        *time.Time
	Visibility    Visibility
	Latitude      float64
	Longitude     float64
	LocationLabel *string
	MaxAttendees  *int
}

// UpdateInput permite update parcial. Campos nil = não alterar.
type UpdateInput struct {
	Title         *string
	Description   *string
	CoverURL      *string
	CategoryID    *uuid.UUID
	StartsAt      *time.Time
	EndsAt        *time.Time
	Visibility    *Visibility
	Status        *Status
	LocationLabel *string
	MaxAttendees  *int
}

// NearbyFilter pra busca geográfica.
type NearbyFilter struct {
	Latitude   float64
	Longitude  float64
	RadiusKm   float64
	CategoryID *uuid.UUID
	Limit      int
}

// Repository é o port de persistência.
type Repository interface {
	Create(ctx context.Context, in CreateInput) (*Event, error)
	Update(ctx context.Context, id uuid.UUID, in UpdateInput) (*Event, error)
	ByID(ctx context.Context, id uuid.UUID) (*Event, error)
	Nearby(ctx context.Context, f NearbyFilter) ([]*Event, error)
	Cancel(ctx context.Context, id uuid.UUID) error
}
