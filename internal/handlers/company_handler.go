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

type CompanyHandler struct {
	service *services.CompanyService
}

func NewCompanyHandler(service *services.CompanyService) *CompanyHandler {
	return &CompanyHandler{service: service}
}

func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var company models.Company
	if err := json.NewDecoder(r.Body).Decode(&company); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := h.service.CreateCompany(r.Context(), &company); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(company)
}

func (h *CompanyHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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

	params := models.CompanyQueryParams{
		Offset:   offset,
		PageSize: pageSize,
		Search:   q.Get("search"),
	}

	companies, total, err := h.service.GetAllCompaniesPaginated(r.Context(), params)
	if err != nil {
		http.Error(w, "Failed to fetch companies", http.StatusInternalServerError)
		return
	}

	// Ensure we return an empty array instead of null for the frontend
	if companies == nil {
		companies = []models.Company{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.PaginatedResponse{
		Data:     companies,
		Total:    total,
		Offset:   offset,
		PageSize: pageSize,
	})
}

// Remember to add this import at the top of your file if it's not there:
// "github.com/go-chi/chi/v5"

// Add these methods to CompanyHandler

func (h *CompanyHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid company ID format", http.StatusBadRequest)
		return
	}

	var company models.Company
	if err := json.NewDecoder(r.Body).Decode(&company); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Ensure the ID in the URL is the one we are updating
	company.ID = id

	if err := h.service.UpdateCompany(r.Context(), &company); err != nil {
		http.Error(w, "Failed to update company", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Company updated successfully"})
}

func (h *CompanyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid company ID format", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteCompany(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete company", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Company deleted successfully"})
}

func (h *CompanyHandler) GetCompany(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")

	companyID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid company ID format", http.StatusBadRequest)
		return
	}

	company, err := h.service.GetCompanyByID(r.Context(), companyID)
	if err != nil {
		http.Error(w, "Company not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(company)
}
