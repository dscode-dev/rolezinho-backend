package pg

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rolezin/rolezin-core/internal/domain/social"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

type socialRepository struct {
	pool *pgxpool.Pool
}

func NewSocialRepository(p *pgxpool.Pool) social.Repository {
	return &socialRepository{pool: p}
}

func (r *socialRepository) Follow(ctx context.Context, follower, following uuid.UUID) (bool, error) {
	if follower == following {
		return false, coreerrors.BadRequest("CANNOT_FOLLOW_SELF", "Você não pode seguir a si mesmo.")
	}
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO followers (follower_id, following_id)
		VALUES ($1, $2)
		ON CONFLICT (follower_id, following_id) DO NOTHING`, follower, following)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return false, coreerrors.NotFound("USER_NOT_FOUND", "Usuário alvo não existe.")
		}
		return false, coreerrors.Internal("follow failed", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *socialRepository) Unfollow(ctx context.Context, follower, following uuid.UUID) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM followers WHERE follower_id = $1 AND following_id = $2`, follower, following)
	if err != nil {
		return false, coreerrors.Internal("unfollow failed", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *socialRepository) IsFollowing(ctx context.Context, follower, following uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM followers WHERE follower_id=$1 AND following_id=$2)`,
		follower, following).Scan(&exists)
	return exists, err
}

func (r *socialRepository) ListFollowers(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int) (social.ListPage, error) {
	return r.listEdges(ctx, userID, cursor, limit, true)
}

func (r *socialRepository) ListFollowing(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int) (social.ListPage, error) {
	return r.listEdges(ctx, userID, cursor, limit, false)
}

// listEdges retorna lista paginada por keyset (created_at descendente).
func (r *socialRepository) listEdges(ctx context.Context, userID uuid.UUID, cursor *time.Time, limit int, followers bool) (social.ListPage, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var query string
	if followers {
		query = `
			SELECT u.id, u.handle, u.name, u.avatar_url, f.created_at
			FROM followers f
			INNER JOIN users u ON u.id = f.follower_id
			WHERE f.following_id = $1
			  AND ($2::timestamptz IS NULL OR f.created_at < $2)
			ORDER BY f.created_at DESC
			LIMIT $3`
	} else {
		query = `
			SELECT u.id, u.handle, u.name, u.avatar_url, f.created_at
			FROM followers f
			INNER JOIN users u ON u.id = f.following_id
			WHERE f.follower_id = $1
			  AND ($2::timestamptz IS NULL OR f.created_at < $2)
			ORDER BY f.created_at DESC
			LIMIT $3`
	}
	rows, err := r.pool.Query(ctx, query, userID, cursor, limit+1)
	if err != nil {
		return social.ListPage{}, coreerrors.Internal("list edges failed", err)
	}
	defer rows.Close()

	items := make([]social.UserSnapshot, 0, limit)
	var lastCreated time.Time
	for rows.Next() {
		var u social.UserSnapshot
		var createdAt time.Time
		if err := rows.Scan(&u.ID, &u.Handle, &u.Name, &u.AvatarURL, &createdAt); err != nil {
			return social.ListPage{}, coreerrors.Internal("scan edge failed", err)
		}
		items = append(items, u)
		lastCreated = createdAt
	}
	if err := rows.Err(); err != nil {
		return social.ListPage{}, err
	}

	var next *string
	if len(items) > limit {
		items = items[:limit]
		s := lastCreated.Format(time.RFC3339Nano)
		next = &s
	}
	return social.ListPage{Items: items, NextCursor: next}, nil
}

// scan helper genérico não usado aqui — mas mantemos disponível.
var _ pgx.Rows = (pgx.Rows)(nil)
