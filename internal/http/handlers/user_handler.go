package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/VladislavDraga398/booking-service/internal/domain/user"
	"github.com/VladislavDraga398/booking-service/internal/http/httputil"
)

// UserHandler содержит методы для обработки запросов пользователей
type UserHandler struct {
	users user.Repository
}

// NewUserHandler создаёт новый обработчик пользователей
func NewUserHandler(users user.Repository) *UserHandler {
	return &UserHandler{users: users}
}

// createUserReq содержит данные о пользователе для создания
type createUserReq struct {
	Email string `json:"email"`
}

// userResponse содержит данные о пользователе
type userResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// Create UserHandler Хендлер для создания пользователя
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "invalid json")
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "email is required")
		return
	}

	u := &user.User{Email: req.Email}
	if err := h.users.Create(r.Context(), u); err != nil {
		log.Printf("failed to create user: %v", err)
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, userResponse{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.UTC(),
	})
}
