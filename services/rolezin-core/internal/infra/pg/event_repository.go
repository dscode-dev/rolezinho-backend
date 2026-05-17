package pg

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rolezin/rolezin-core/internal/domain/event"
	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

type eventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(p *pgxpool.Pool) event.Repository {
	return &eventRepository{pool: p}
}

func (r *eventRepository) Create(ctx context.Context, in event.CreateInput) (*event.Event, error) {
	id := uuid.New()
	const q = `
		INSERT INTO events (
			id, creator_id, title, description, cover_url, category_id,
			starts_at, ends_at, visibility, status, latitude, longitude,
			location_label, max_attendees
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, 'scheduled', $10, $11,
			$12, $13
		)
		RETURNING id, creator_id, title, description, cover_url, category_id,
		          starts_at, ends_at, visibility, status, latitude, longitude,
		          location_label, max_attendees, participants_count, created_at, updated_at`
	row := r.pool.QueryRow(ctx, q,
		id, in.CreatorID, in.Title, in.Description, in.CoverURL, in.CategoryID,
		in.StartsAt, in.EndsAt, in.Visibility, in.Latitude, in.Longitude,
		in.LocationLabel, in.MaxAttendees,
	)
	return scanEvent(row)
}

func (r *eventRepository) Update(ctx context.Context, id uuid.UUID, in event.UpdateInput) (*event.Event, error) {
	// build dynamic SET. Mantemos um pattern simples por enquanto — para
	// updates grandes vale revisar usando squirrel ou similar.
	set := []string{}
	args := []any{id}
	idx := 2
	add := func(col string, v any) {
		set = append(set, col+" = $"+itoa(idx))
		args = append(args, v)
		idx++
	}
	if in.Title != nil {
		add("title", *in.Title)
	}
	if in.Description != nil {
		add("description", *in.Description)
	}
	if in.CoverURL != nil {
		add("cover_url", *in.CoverURL)
	}
	if in.CategoryID != nil {
		add("category_id", *in.CategoryID)
	}
	if in.StartsAt != nil {
		add("starts_at", *in.StartsAt)
	}
	if in.EndsAt != nil {
		add("ends_at", *in.EndsAt)
	}
	if in.Visibility != nil {
		add("visibility", *in.Visibility)
	}
	if in.Status != nil {
		add("status", *in.Status)
	}
	if in.LocationLabel != nil {
		add("location_label", *in.LocationLabel)
	}
	if in.MaxAttendees != nil {
		add("max_attendees", *in.MaxAttendees)
	}
	if len(set) == 0 {
		return r.ByID(ctx, id)
	}

	q := `UPDATE events SET ` + strings.Join(set, ", ") + `
		WHERE id = $1
		RETURNING id, creator_id, title, description, cover_url, category_id,
		          starts_at, ends_at, visibility, status, latitude, longitude,
		          location_label, max_attendees, participants_count, created_at, updated_at`
	row := r.pool.QueryRow(ctx, q, args...)
	return scanEvent(row)
}

func (r *eventRepository) ByID(ctx context.Context, id uuid.UUID) (*event.Event, error) {
	const q = `
		SELECT id, creator_id, title, description, cover_url, category_id,
		       starts_at, ends_at, visibility, status, latitude, longitude,
		       location_label, max_attendees, participants_count, created_at, updated_at
		FROM events WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	return scanEvent(row)
}

func (r *eventRepository) Nearby(ctx context.Context, f event.NearbyFilter) ([]*event.Event, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 30
	}
	if f.RadiusKm <= 0 {
		f.RadiusKm = 10
	}
	radiusM := f.RadiusKm * 1000
	args := []any{f.Latitude, f.Longitude, radiusM, f.Limit}
	categoryFilter := ""
	if f.CategoryID != nil {
		categoryFilter = " AND category_id = $5 "
		args = append(args, *f.CategoryID)
	}
	q := `
		SELECT id, creator_id, title, description, cover_url, category_id,
		       starts_at, ends_at, visibility, status, latitude, longitude,
		       location_label, max_attendees, participants_count, created_at, updated_at
		FROM events
		WHERE status IN ('scheduled', 'live')
		  AND visibility = 'public'
		  AND earth_box(ll_to_earth($1, $2), $3) @> ll_to_earth(latitude, longitude)
		  AND earth_distance(ll_to_earth($1, $2), ll_to_earth(latitude, longitude)) <= $3` + categoryFilter + `
		ORDER BY starts_at ASC
		LIMIT $4`

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, coreerrors.Internal("nearby query failed", err)
	}
	defer rows.Close()

	events := make([]*event.Event, 0)
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *eventRepository) Cancel(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `UPDATE events SET status='cancelled' WHERE id=$1`, id)
	if err != nil {
		return coreerrors.Internal("cancel failed", err)
	}
	if tag.RowsAffected() == 0 {
		return coreerrors.NotFound("EVENT_NOT_FOUND", "Rolê não existe.")
	}
	return nil
}

func scanEvent(row pgx.Row) (*event.Event, error) {
	var e event.Event
	var vis, st string
	err := row.Scan(
		&e.ID, &e.CreatorID, &e.Title, &e.Description, &e.CoverURL, &e.CategoryID,
		&e.StartsAt, &e.EndsAt, &vis, &st, &e.Latitude, &e.Longitude,
		&e.LocationLabel, &e.MaxAttendees, &e.ParticipantsCount, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, coreerrors.NotFound("EVENT_NOT_FOUND", "Rolê não existe.")
		}
		return nil, coreerrors.Internal("event scan failed", err)
	}
	e.Visibility = event.Visibility(vis)
	e.Status = event.Status(st)
	return &e, nil
}

// itoa minúsculo pra evitar import strconv só pra isso.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

// time import kept for future use.
var _ = time.Now
