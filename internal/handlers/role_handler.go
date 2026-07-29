package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/services"

	"github.com/google/uuid"
)

type RoleHandler struct {
	service *services.RoleService
}

func NewRoleHandler(service *services.RoleService) *RoleHandler {
	return &RoleHandler{service: service}
}

func (h *RoleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var role models.Role
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Basic validation
	if role.CompanyID == uuid.Nil || role.Title == "" {
		http.Error(w, "company_id and title are required", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateRole(r.Context(), &role); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

func (h *RoleHandler) GetRoles(w http.ResponseWriter, r *http.Request) {
	companyIDStr := r.URL.Query().Get("company_id")

	var roles []models.Role
	var err error

	if companyIDStr == "" {

		roles, err = h.service.GetAllRoles(r.Context())
	} else {

		var companyID uuid.UUID
		companyID, err = uuid.Parse(companyIDStr)
		if err != nil {
			http.Error(w, "Invalid company_id format", http.StatusBadRequest)
			return
		}
		roles, err = h.service.GetRolesByCompany(r.Context(), companyID)
	}

	if err != nil {
		http.Error(w, "Failed to fetch roles", http.StatusInternalServerError)
		return
	}

	if roles == nil {
		roles = []models.Role{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
}

func (h *RoleHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id") // Or r.PathValue("id") depending on your router
	roleID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid role ID format", http.StatusBadRequest)
		return
	}

	role, err := h.service.GetRoleByID(r.Context(), roleID)
	if err != nil {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(role)
}
