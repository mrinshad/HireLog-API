package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/services"
)

type ApplicationHandler struct {
	service *services.ApplicationService
}

func NewApplicationHandler(service *services.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{service: service}
}

func (h *ApplicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var app models.Application
	if err := json.NewDecoder(r.Body).Decode(&app); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if app.RoleID == uuid.Nil {
		http.Error(w, "role_id is required", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateApplication(r.Context(), &app); err != nil {
		// If it violates the UNIQUE constraint on role_id, PG returns an error we can catch later.
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(app)
}

func (h *ApplicationHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	offset, _ := strconv.Atoi(q.Get("offset"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	if offset < 0 {
		offset = 0
	}
	if pageSize < 1 && q.Get("page_size") != "0" {
		pageSize = 20
	}
	const maxPageSize = 100
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	params := models.ApplicationQueryParams{
		Offset:        offset,
		PageSize:      pageSize,
		Search:        q.Get("search"),
		RoleID:        q.Get("role_id"),
		Status:        q.Get("status"),
		ReplyReceived: q.Get("reply_received"),
		UpdatedFrom:   q.Get("updated_from"),
		UpdatedTo:     q.Get("updated_to"),
	}

	apps, total, err := h.service.GetAllApplicationsPaginated(r.Context(), params)
	if err != nil {
		http.Error(w, "Failed to fetch applications", http.StatusInternalServerError)
		return
	}
	if apps == nil {
		apps = []models.Application{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.PaginatedResponse{
		Data:     apps,
		Total:    total,
		Offset:   offset,
		PageSize: pageSize,
	})
}

// Add these to ApplicationHandler

func (h *ApplicationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid application ID format", http.StatusBadRequest)
		return
	}

	app, err := h.service.GetApplicationByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Application not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(app)
}

// Create a small struct just for the status update request
type UpdateStatusRequest struct {
	Status string  `json:"status"`
	Notes  *string `json:"notes,omitempty"`
}

func (h *ApplicationHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	// Extract the {id} from the URL using chi URLParam
	appIDStr := chi.URLParam(r, "id")
	appID, err := uuid.Parse(appIDStr)
	if err != nil {
		http.Error(w, "Invalid application ID format", http.StatusBadRequest)
		return
	}

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if req.Status == "" {
		http.Error(w, "status is required", http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateApplicationStatus(r.Context(), appID, req.Status, req.Notes); err != nil {
		http.Error(w, "Failed to update status", http.StatusInternalServerError)
		return
	}

	// Return a 200 OK response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Status updated successfully",
	})
}
