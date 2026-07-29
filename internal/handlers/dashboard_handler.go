package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mrinshad/jobtrack-backend/internal/services" // adjust module path as needed
)

type DashboardHandler struct {
	service *services.DashboardService
}

func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

func (h *DashboardHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetDashboardStats(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch dashboard stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *DashboardHandler) GetPipeline(w http.ResponseWriter, r *http.Request) {
	counts, err := h.service.GetPipelineCounts(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch pipeline counts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(counts)
}
