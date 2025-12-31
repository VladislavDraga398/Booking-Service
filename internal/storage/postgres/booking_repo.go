package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/VladislavDraga398/booking-service/internal/domain/booking"
)

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, b *booking.Booking) error {
	const q = `
		INSERT INTO bookings (owner_id, resource_id, start_at, end_at, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at;
	`

	err := r.db.QueryRowContext(ctx, q, b.OwnerID, b.ResourceID, b.StartAt, b.EndAt, b.Status).
		Scan(&b.ID, &b.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503": // foreign_key_violation
				switch pgErr.ConstraintName {
				case "bookings_resource_id_fkey":
					return booking.ErrResourceNotFound
				case "bookings_owner_id_fkey":
					return booking.ErrOwnerNotFound
				default:
					return err
				}
			case "23P01": // exclusion_violation (наш bookings_no_overlap)
				return booking.ErrConflict
			}
		}
		return err
	}

	return nil
}

func (r *BookingRepository) ListByResourceOwner(ctx context.Context, resourceID, ownerID string) ([]*booking.Booking, error) {
	const q = `
		SELECT id, owner_id, resource_id, start_at, end_at, status, created_at
		FROM bookings
		WHERE owner_id = $1 AND resource_id = $2
		ORDER BY start_at;
	`

	rows, err := r.db.QueryContext(ctx, q, ownerID, resourceID)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {

		}
	}(rows)

	var res []*booking.Booking
	for rows.Next() {
		var b booking.Booking
		if err := rows.Scan(&b.ID, &b.OwnerID, &b.ResourceID, &b.StartAt, &b.EndAt, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, &b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, id, ownerID string) error {
	const q = `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1 AND owner_id = $2;
	`

	result, err := r.db.ExecContext(ctx, q, id, ownerID)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return booking.ErrNotFound
	}

	return nil
}

func (r *BookingRepository) GetByIDOwner(ctx context.Context, id, ownerID string) (*booking.Booking, error) {
	const q = `
		SELECT id, owner_id, resource_id, start_at, end_at, status, created_at
		FROM bookings
		WHERE id = $1 AND owner_id = $2;
	`

	var (
		b booking.Booking
	)
	err := r.db.QueryRowContext(ctx, q, id, ownerID).
		Scan(&b.ID, &b.OwnerID, &b.ResourceID, &b.StartAt, &b.EndAt, &b.Status, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, booking.ErrNotFound
		}
		return nil, err
	}

	return &b, nil
}

// ListByOwner возвращает список броньев, которые принадлежат указанному пользователю
func (r *BookingRepository) ListByOwner(ctx context.Context, ownerID string, f booking.ListFilter) ([]*booking.Booking, error) {
	base := `
		SELECT id, owner_id, resource_id, start_at, end_at, status, created_at
		FROM bookings
		WHERE owner_id = $1
	`
	args := []any{ownerID}
	n := 2

	if f.ResourceID != "" {
		base += fmt.Sprintf(" AND resource_id = $%d", n)
		args = append(args, f.ResourceID)
		n++
	}
	if f.Status != "" {
		base += fmt.Sprintf(" AND status = $%d", n)
		args = append(args, f.Status)
		n++
	}

	// Фильтр по диапазону: берём брони, которые ПЕРЕСЕКАЮТСЯ с [from,to) - если есть
	// from: end_at > from - если есть to: start_at < to
	if f.From != nil {
		base += fmt.Sprintf(" AND end_at > $%d", n)
		args = append(args, *f.From)
		n++
	}
	if f.To != nil {
		base += fmt.Sprintf(" AND start_at < $%d", n)
		args = append(args, *f.To)
		n++
	}

	base += " ORDER BY start_at ASC;"

	rows, err := r.db.QueryContext(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {

		}
	}(rows)
	res := make([]*booking.Booking, 0)
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

// SuggestNextSlots returns the nearest available slots that don't overlap with pending/confirmed bookings.
func (r *BookingRepository) SuggestNextSlots(ctx context.Context, resourceID string, startAt, endAt time.Time, limit int) ([]*booking.Slot, error) {
	if !endAt.After(startAt) || limit <= 0 {
		return nil, nil
	}

	const q = `
		SELECT start_at, end_at
		FROM bookings
		WHERE resource_id = $1
		  AND status IN ('pending', 'confirmed')
		  AND end_at > $2
		ORDER BY start_at;
	`

	rows, err := r.db.QueryContext(ctx, q, resourceID, startAt)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {

		}
	}(rows)

	duration := endAt.Sub(startAt)
	cursor := startAt
	slots := make([]*booking.Slot, 0, limit)

	for rows.Next() {
		var (
			bStart time.Time
			bEnd   time.Time
		)
		if err := rows.Scan(&bStart, &bEnd); err != nil {
			return nil, err
		}

		if !bEnd.After(cursor) {
			continue
		}

		if bStart.After(cursor) {
			gapEnd := bStart
			for !cursor.Add(duration).After(gapEnd) {
				slots = append(slots, &booking.Slot{StartAt: cursor, EndAt: cursor.Add(duration)})
				if len(slots) >= limit {
					return slots, nil
				}
				cursor = cursor.Add(duration)
			}
		}

		if bEnd.After(cursor) {
			cursor = bEnd
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for len(slots) < limit {
		slots = append(slots, &booking.Slot{StartAt: cursor, EndAt: cursor.Add(duration)})
		cursor = cursor.Add(duration)
	}

	return slots, nil
}
