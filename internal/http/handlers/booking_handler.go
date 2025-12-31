package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/VladislavDraga398/booking-service/internal/domain/booking"
	"github.com/VladislavDraga398/booking-service/internal/http/httputil"
	"github.com/VladislavDraga398/booking-service/internal/http/middleware"
)

type BookingHandler struct {
	bookings booking.Repository
}

func NewBookingHandler(repo booking.Repository) *BookingHandler {
	return &BookingHandler{bookings: repo}
}

type createBookingReq struct {
	ResourceID string `json:"resource_id"`
	StartAt    string `json:"start_at"` // RFC3339
	EndAt      string `json:"end_at"`   // RFC3339
}

type bookingResp struct {
	ID         string    `json:"id"`
	OwnerID    string    `json:"owner_id"`
	ResourceID string    `json:"resource_id"`
	StartAt    time.Time `json:"start_at"`
	EndAt      time.Time `json:"end_at"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

func toBookingResp(b *booking.Booking) bookingResp {
	return bookingResp{
		ID:         b.ID,
		OwnerID:    b.OwnerID,
		ResourceID: b.ResourceID,
		StartAt:    b.StartAt.UTC(),
		EndAt:      b.EndAt.UTC(),
		Status:     b.Status,
		CreatedAt:  b.CreatedAt.UTC(),
	}
}

// Create POST /api/v1/bookings
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	var req createBookingReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "invalid json")
		return
	}

	req.ResourceID = strings.TrimSpace(req.ResourceID)
	if req.ResourceID == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "resource_id is required")
		return
	}

	startAt, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "start_at must be RFC3339")
		return
	}
	endAt, err := time.Parse(time.RFC3339, req.EndAt)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "end_at must be RFC3339")
		return
	}
	if !endAt.After(startAt) {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "end_at must be after start_at")
		return
	}

	b := &booking.Booking{
		OwnerID:    userID.String(),
		ResourceID: req.ResourceID,
		StartAt:    startAt,
		EndAt:      endAt,
		Status:     "confirmed",
	}

	if err := h.bookings.Create(r.Context(), b); err != nil {
		switch {
		case errors.Is(err, booking.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, httputil.CodeConflict, "time slot is busy")
			return
		case errors.Is(err, booking.ErrResourceNotFound):
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "resource not found")
			return
		default:
			httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
			return
		}
	}

	httputil.WriteJSON(w, http.StatusCreated, toBookingResp(b))
}

// ListByResource GET /api/v1/resources/{id}/bookings
func (h *BookingHandler) ListByResource(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	resourceID := chi.URLParam(r, "id")
	if strings.TrimSpace(resourceID) == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "resource id is required")
		return
	}

	items, err := h.bookings.ListByResourceOwner(r.Context(), resourceID, userID.String())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	resp := make([]bookingResp, 0, len(items))
	for _, b := range items {
		resp = append(resp, toBookingResp(b))
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Cancel DELETE /api/v1/bookings/{id}
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	bookingID := chi.URLParam(r, "id")
	if strings.TrimSpace(bookingID) == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "booking id is required")
		return
	}

	if err := h.bookings.Cancel(r.Context(), bookingID, userID.String()); err != nil {
		if errors.Is(err, booking.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "booking not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Get GET /api/v1/bookings/{id}
func (h *BookingHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	bookingID := chi.URLParam(r, "id")
	if strings.TrimSpace(bookingID) == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "booking id is required")
		return
	}

	b, err := h.bookings.GetByIDOwner(r.Context(), bookingID, userID.String())
	if err != nil {
		if errors.Is(err, booking.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "booking not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, toBookingResp(b))
}
