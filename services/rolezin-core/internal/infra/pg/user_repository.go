package pg

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rolezin/rolezin-core/internal/domain/user"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(p *pgxpool.Pool) user.Repository {
	return &userRepository{pool: p}
}

func (r *userRepository) ByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, handle, name, avatar_url, bio, status, created_at
		FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func (r *userRepository) ByHandle(ctx context.Context, handle string) (*user.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, handle, name, avatar_url, bio, status, created_at
		FROM users WHERE handle = $1`, handle)
	return scanUser(row)
}

func (r *userRepository) ExistsActive(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND status='active')`, id).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func scanUser(row pgx.Row) (*user.User, error) {
	var u user.User
	err := row.Scan(&u.ID, &u.Handle, &u.Name, &u.AvatarURL, &u.Bio, &u.Status, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, coreerrors.NotFound("USER_NOT_FOUND", "Usuário não existe.")
		}
		return nil, coreerrors.Internal("user query failed", err)
	}
	return &u, nil
}
