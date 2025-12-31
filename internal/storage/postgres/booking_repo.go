package postgres

import (
	"context"
	"database/sql"
	"errors"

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
				// можем различать по ConstraintName, но пока достаточно общего
				return booking.ErrResourceNotFound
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
	defer rows.Close()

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

	var b booking.Booking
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
