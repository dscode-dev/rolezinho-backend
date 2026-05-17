package pg

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rolezin/rolezin-core/internal/domain/participation"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

type participationRepository struct {
	pool *pgxpool.Pool
}

func NewParticipationRepository(p *pgxpool.Pool) participation.Repository {
	return &participationRepository{pool: p}
}

func (r *participationRepository) Get(ctx context.Context, eventID, userID uuid.UUID) (*participation.Participation, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT event_id, user_id, role, state, invited_by, joined_at, updated_at
		FROM event_participants
		WHERE event_id = $1 AND user_id = $2`, eventID, userID)
	return scanParticipation(row)
}

func (r *participationRepository) Upsert(ctx context.Context, in participation.UpsertInput) (*participation.Participation, error) {
	const q = `
		INSERT INTO event_participants (event_id, user_id, role, state, invited_by)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (event_id, user_id) DO UPDATE
		  SET role = EXCLUDED.role,
		      state = EXCLUDED.state,
		      invited_by = COALESCE(EXCLUDED.invited_by, event_participants.invited_by),
		      updated_at = now()
		RETURNING event_id, user_id, role, state, invited_by, joined_at, updated_at`
	row := r.pool.QueryRow(ctx, q, in.EventID, in.UserID, in.Role, in.State, in.InvitedBy)
	return scanParticipation(row)
}

func (r *participationRepository) Remove(ctx context.Context, eventID, userID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM event_participants WHERE event_id=$1 AND user_id=$2`, eventID, userID)
	if err != nil {
		return coreerrors.Internal("remove participation failed", err)
	}
	if tag.RowsAffected() == 0 {
		return coreerrors.NotFound("PARTICIPATION_NOT_FOUND", "Você não está participando deste rolê.")
	}
	return nil
}

func (r *participationRepository) SetState(ctx context.Context, eventID, userID uuid.UUID, st participation.State) (*participation.Participation, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE event_participants SET state = $3
		WHERE event_id = $1 AND user_id = $2
		RETURNING event_id, user_id, role, state, invited_by, joined_at, updated_at`,
		eventID, userID, st)
	return scanParticipation(row)
}

func scanParticipation(row pgx.Row) (*participation.Participation, error) {
	var p participation.Participation
	var role, state string
	err := row.Scan(&p.EventID, &p.UserID, &role, &state, &p.InvitedBy, &p.JoinedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, coreerrors.NotFound("PARTICIPATION_NOT_FOUND", "Participação não existe.")
		}
		return nil, coreerrors.Internal("participation scan", err)
	}
	p.Role = participation.Role(role)
	p.State = participation.State(state)
	return &p, nil
}
