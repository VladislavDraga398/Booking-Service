package postgres

import (
	"context"
	"database/sql"

	"github.com/VladislavDraga398/booking-service/internal/domain/user"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

// NewUserRepository создает новый репозиторий пользователей
func NewUserRepository(db *sql.DB) user.Repository {
	return &UserRepository{db: db}
}

// Create создает нового пользователя
func (r *UserRepository) Create(ctx context.Context, user *user.User) error {
	// если email пустой, то создаем нового пользователя для теста, ну лучше слать email
	if user.Email == "" {
		user.Email = "user-" + uuid.NewString() + "@gmail.com"
	}

	const q = `
	INSERT INTO users (email)
	VALUES ($1)
	RETURNING id, created_at; 
	`
	return r.db.QueryRowContext(ctx, q, user.Email).Scan(&user.ID, &user.CreatedAt)
}
