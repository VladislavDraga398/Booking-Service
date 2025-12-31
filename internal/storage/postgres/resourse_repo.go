package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/VladislavDraga398/booking-service/internal/domain/resource"
)

type ResourceRepository struct {
	db *sql.DB
}

// NewResourceRepository создает новый репозиторий ресурсов
func NewResourceRepository(db *sql.DB) resource.Repository {
	return &ResourceRepository{db: db}
}

// Create создает новый ресурс
func (r *ResourceRepository) Create(ctx context.Context, res *resource.Resource) error {
	const q = `
		INSERT INTO resources (owner_id, name, location)
		VALUES ($1, $2, $3)
		RETURNING id, created_at;
	`
	return r.db.QueryRowContext(ctx, q, res.OwnerID, res.Name, res.Location).
		Scan(&res.ID, &res.CreatedAt)
}

// List возвращает список ресурсов
func (r *ResourceRepository) List(ctx context.Context) ([]*resource.Resource, error) {
	const q = `
		SELECT id, owner_id, name, location, created_at
		FROM resources
		ORDER BY created_at;
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*resource.Resource
	for rows.Next() {
		var res resource.Resource
		if err := rows.Scan(&res.ID, &res.OwnerID, &res.Name, &res.Location, &res.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &res)
	}
	return out, nil
}

// GetById возвращает ресурс по его ID
func (r *ResourceRepository) GetById(ctx context.Context, id string) (*resource.Resource, error) {
	const q = `
		SELECT id, owner_id, name, location, created_at
		FROM resources
		WHERE id = $1;
	`
	var rr resource.Resource
	err := r.db.QueryRowContext(ctx, q, id).
		Scan(&rr.ID, &rr.OwnerID, &rr.Name, &rr.Location, &rr.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, resource.ErrNotFound
		}
		return nil, err
	}
	return &rr, nil

}
