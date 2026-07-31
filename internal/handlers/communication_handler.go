package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/services"
)

type CommunicationHandler struct {
	service *services.CommunicationService
}

func NewCommunicationHandler(service *services.CommunicationService) *CommunicationHandler {
	return &CommunicationHandler{service: service}
}

func (h *CommunicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var comm models.Communication
	if err := json.NewDecoder(r.Body).Decode(&comm); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if comm.ApplicationID == uuid.Nil || comm.Type == "" || comm.Direction == "" {
		http.Error(w, "application_id, type, and direction are required", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateCommunication(r.Context(), &comm); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(comm)
}

func (h *CommunicationHandler) GetCommunications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	offset, _ := strconv.Atoi(q.Get("offset"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	if offset < 0 {
		offset = 0
	}
	if pageSize < 1 && q.Get("page_size") != "0" {
		pageSize = 20
	}

	params := models.CommunicationQueryParams{
		Offset:        offset,
		PageSize:      pageSize,
		ApplicationID: q.Get("application_id"),
	}

	comms, total, err := h.service.GetAllCommunicationsPaginated(r.Context(), params)
	if err != nil {
		http.Error(w, "Failed to fetch communications", http.StatusInternalServerError)
		return
	}

	if comms == nil {
		comms = []models.Communication{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.PaginatedResponse{
		Data:     comms,
		Total:    total,
		Offset:   offset,
		PageSize: pageSize,
	})
}
