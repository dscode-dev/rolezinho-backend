package participation

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Role: papel do usuário num rolê.
type Role string

const (
	RoleParticipant Role = "participant"
	RoleModerator   Role = "moderator"
	RoleCreator     Role = "creator"
)

// State: estado da relação.
type State string

const (
	StateInvited    State = "invited"
	StateInterested State = "interested"
	StateGoing      State = "going"
	StateCheckedIn  State = "checked_in"
	StateDeclined   State = "declined"
	StateBanned     State = "banned"
)

type Participation struct {
	EventID   uuid.UUID
	UserID    uuid.UUID
	Role      Role
	State     State
	InvitedBy *uuid.UUID
	JoinedAt  time.Time
	UpdatedAt time.Time
}

type UpsertInput struct {
	EventID   uuid.UUID
	UserID    uuid.UUID
	Role      Role
	State     State
	InvitedBy *uuid.UUID
}

type Repository interface {
	Get(ctx context.Context, eventID, userID uuid.UUID) (*Participation, error)
	Upsert(ctx context.Context, in UpsertInput) (*Participation, error)
	Remove(ctx context.Context, eventID, userID uuid.UUID) error
	SetState(ctx context.Context, eventID, userID uuid.UUID, st State) (*Participation, error)
}
