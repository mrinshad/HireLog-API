package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/repository"
)

type CompanyService struct {
	repo *repository.CompanyRepository
}

func NewCompanyService(repo *repository.CompanyRepository) *CompanyService {
	return &CompanyService{repo: repo}
}

func (s *CompanyService) CreateCompany(ctx context.Context, req *models.Company) error {
	req.ID = uuid.New() // Assign new UUID
	return s.repo.Create(ctx, req)
}

func (s *CompanyService) GetAllCompanies(ctx context.Context) ([]models.Company, error) {
	return s.repo.GetAll(ctx)
}

func (s *CompanyService) GetAllCompaniesPaginated(ctx context.Context, params models.CompanyQueryParams) ([]models.Company, int, error) {
	return s.repo.GetAllPaginated(ctx, params)
}

func (s *CompanyService) UpdateCompany(ctx context.Context, c *models.Company) error {
	return s.repo.Update(ctx, c)
}

func (s *CompanyService) DeleteCompany(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *CompanyService) GetCompanyByID(ctx context.Context, id uuid.UUID) (*models.Company, error) {
	return s.repo.GetByID(ctx, id)
}
