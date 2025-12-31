package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/VladislavDraga398/booking-service/internal/domain/resource"
	"github.com/VladislavDraga398/booking-service/internal/http/httputil"
	"github.com/VladislavDraga398/booking-service/internal/http/middleware"
)

type ResourceHandler struct {
	resources resource.Repository
}

func NewResourceHandler(resources resource.Repository) *ResourceHandler {
	return &ResourceHandler{resources: resources}
}

type createResourceReq struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

type resourceResponse struct {
	ID        string    `json:"id"`
	OwnerID   string    `json:"owner_id"`
	Name      string    `json:"name"`
	Location  string    `json:"location"`
	CreatedAt time.Time `json:"created_at"`
}

// writeResource преобразует ресурс в ответ.
func writeResource(r *resource.Resource) resourceResponse {
	return resourceResponse{
		ID:        r.ID,
		OwnerID:   r.OwnerID,
		Name:      r.Name,
		Location:  r.Location,
		CreatedAt: r.CreatedAt.UTC(),
	}
}

// Create POST/api/v1/resources
func (h *ResourceHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, httputil.CodeUnauthorized, "unauthorized")
		return
	}

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req createResourceReq
	if err := dec.Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "invalid json")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Location = strings.TrimSpace(req.Location)

	if req.Name == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "name is required")
		return
	}

	res := &resource.Resource{
		OwnerID:  userID.String(),
		Name:     req.Name,
		Location: req.Location,
	}

	if err := h.resources.Create(r.Context(), res); err != nil {
		log.Printf("failed to create resource: %v", err)
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, writeResource(res))
}

// List GET /api/v1/resources
func (h *ResourceHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.resources.List(r.Context())
	if err != nil {
		log.Printf("failed to list resources: %v", err)
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	resp := make([]resourceResponse, 0, len(list))
	for _, rr := range list {
		resp = append(resp, writeResource(rr))
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Get GET /api/v1/resources/{id}
func (h *ResourceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if strings.TrimSpace(id) == "" {
		httputil.WriteError(w, http.StatusBadRequest, httputil.CodeValidation, "id is required")
		return
	}

	res, err := h.resources.GetById(r.Context(), id)
	if err != nil {
		if errors.Is(err, resource.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, httputil.CodeNotFound, "resource not found")
			return
		}
		log.Printf("failed to get resource: %v", err)
		httputil.WriteError(w, http.StatusInternalServerError, httputil.CodeInternal, "internal error")
		return
	}

	httputil.WriteJSON(w, http.StatusOK, writeResource(res))
}
