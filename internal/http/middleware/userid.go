package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/VladislavDraga398/booking-service/internal/http/httputil"
	"github.com/google/uuid"
)

type ctxKey string

const userIDKey ctxKey = "userID"

// WithUserid проверяет, присутствует ли заголовок X-User-ID в запросе
func WithUserid(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "user id is required")
			return
		}
		id, err := uuid.Parse(userID)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "user id must be uuid")
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserIDFromContext возвращает ID пользователя из контекста
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	v := ctx.Value(userIDKey)
	id, ok := v.(uuid.UUID)
	return id, ok
}
