package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/VladislavDraga398/booking-service/internal/domain/booking"
	"github.com/VladislavDraga398/booking-service/internal/domain/resource"
	"github.com/VladislavDraga398/booking-service/internal/http/httputil"
	"github.com/VladislavDraga398/booking-service/internal/http/middleware"
)

type BookingHandler struct {
	bookings  booking.Repository
	resources resource.Repository
}

func NewBookingHandler(bookings booking.Repository, resources resource.Repository) *BookingHandler {
	return &BookingHandler{bookings: bookings, resources: resources}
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

type slotResp struct {
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
}

type conflictResp struct {
	Code        string     `json:"code"`
	Message     string     `json:"message"`
	Suggestions []slotResp `json:"suggestions,omitempty"`
}

type suggestSlotsResp struct {
	Suggestions []slotResp `json:"suggestions"`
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

func toSlotResp(s *booking.Slot) slotResp {
	return slotResp{
		StartAt: s.StartAt.UTC(),
		EndAt:   s.EndAt.UTC(),
	}
}

func toSlotResps(slots []*booking.Slot) []slotResp {
	resp := make([]slotResp, 0, len(slots))
	for _, slot := range slots {
		if slot == nil {
			continue
		}
		resp = append(resp, toSlotResp(slot))
	}
	return resp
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
			slots, sErr := h.bookings.SuggestNextSlots(r.Context(), req.ResourceID, startAt, endAt, 3)
			if sErr == nil {
				suggestions := toSlotResps(slots)
				if len(suggestions) > 0 {
					httputil.WriteJSON(w, http.StatusConflict, conflictResp{
						Code:        httputil.CodeConflict,
						Message:     "time slot is busy",
						Suggestions: suggestions,
					})
					return
				}
			}
			httputil.WriteError(w, http.StatusConflict, httputil.CodeConflict, "time slot is busy")
			return
		case errors.Is(err, booking.ErrResourceNotFound):
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "resource not found")
			return
		case errors.Is(err, booking.ErrOwnerNotFound):
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "owner not found")
			return
		default:
			httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
			return
		}
	}

	httputil.WriteJSON(w, http.StatusCreated, toBookingResp(b))
}

// SuggestSlots GET /api/v1/resources/{id}/slots
func (h *BookingHandler) SuggestSlots(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	resourceID := strings.TrimSpace(chi.URLParam(r, "id"))
	if resourceID == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "resource id is required")
		return
	}

	if _, err := h.resources.GetById(r.Context(), resourceID); err != nil {
		if errors.Is(err, resource.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "resource not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	q := r.URL.Query()
	startStr := strings.TrimSpace(q.Get("start_at"))
	endStr := strings.TrimSpace(q.Get("end_at"))
	if startStr == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "start_at is required")
		return
	}
	if endStr == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "end_at is required")
		return
	}

	startAt, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "start_at must be RFC3339")
		return
	}
	endAt, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "end_at must be RFC3339")
		return
	}
	if !endAt.After(startAt) {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "end_at must be after start_at")
		return
	}

	limit := 3
	if limitStr := strings.TrimSpace(q.Get("limit")); limitStr != "" {
		parsed, err := strconv.Atoi(limitStr)
		if err != nil || parsed <= 0 {
			httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "limit must be positive")
			return
		}
		if parsed > 10 {
			parsed = 10
		}
		limit = parsed
	}

	slots, err := h.bookings.SuggestNextSlots(r.Context(), resourceID, startAt, endAt, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, suggestSlotsResp{
		Suggestions: toSlotResps(slots),
	})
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

// List GET /api/v1/bookings
func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	q := r.URL.Query()
	resourceID := strings.TrimSpace(q.Get("resource_id"))
	status := strings.TrimSpace(q.Get("status"))
	fromStr := strings.TrimSpace(q.Get("from"))
	toStr := strings.TrimSpace(q.Get("to"))

	// status validation
	if status != "" && status != "confirmed" && status != "pending" && status != "cancelled" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "invalid status")
		return
	}

	var fromPtr *time.Time
	if fromStr != "" {
		t, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "from must be RFC3339")
			return
		}
		fromPtr = &t
	}

	var toPtr *time.Time
	if toStr != "" {
		t, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "to must be RFC3339")
			return
		}
		toPtr = &t
	}

	filter := booking.ListFilter{
		ResourceID: resourceID,
		Status:     status,
		From:       fromPtr,
		To:         toPtr,
	}

	items, err := h.bookings.ListByOwner(r.Context(), userID.String(), filter)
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
