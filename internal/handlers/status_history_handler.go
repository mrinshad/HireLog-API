package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/services"
)

type StatusHistoryHandler struct {
	service *services.StatusHistoryService
}

func NewStatusHistoryHandler(service *services.StatusHistoryService) *StatusHistoryHandler {
	return &StatusHistoryHandler{service: service}
}

func (h *StatusHistoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var history models.ApplicationStatusHistory
	if err := json.NewDecoder(r.Body).Decode(&history); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if history.ApplicationID == uuid.Nil || history.Status == "" {
		http.Error(w, "application_id and status are required", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateHistory(r.Context(), &history); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(history)
}

func (h *StatusHistoryHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	appIDStr := r.URL.Query().Get("application_id")
	if appIDStr == "" {
		http.Error(w, "application_id query parameter is required", http.StatusBadRequest)
		return
	}

	appID, err := uuid.Parse(appIDStr)
	if err != nil {
		http.Error(w, "Invalid application_id format", http.StatusBadRequest)
		return
	}

	histories, err := h.service.GetHistoryByApplication(r.Context(), appID)
	if err != nil {
		http.Error(w, "Failed to fetch status history", http.StatusInternalServerError)
		return
	}

	if histories == nil {
		histories = []models.ApplicationStatusHistory{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(histories)
}
