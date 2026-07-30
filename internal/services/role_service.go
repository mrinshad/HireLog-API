package services

import (
	"context"

	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/repository"

	"github.com/google/uuid"
)

type RoleService struct {
	repo *repository.RoleRepository
}

func NewRoleService(repo *repository.RoleRepository) *RoleService {
	return &RoleService{repo: repo}
}

func (s *RoleService) CreateRole(ctx context.Context, req *models.Role) error {
	req.ID = uuid.New()
	return s.repo.Create(ctx, req)
}

func (s *RoleService) GetRolesByCompany(ctx context.Context, companyID uuid.UUID) ([]models.Role, error) {
	return s.repo.GetByCompanyID(ctx, companyID)
}

func (s *RoleService) GetAllRoles(ctx context.Context) ([]models.Role, error) {
	return s.repo.GetAll(ctx)
}

func (s *RoleService) GetAllRolesPaginated(ctx context.Context, params models.RoleQueryParams) ([]models.Role, int, error) {
	return s.repo.GetAllPaginated(ctx, params)
}

func (s *RoleService) GetRoleByID(ctx context.Context, id uuid.UUID) (*models.Role, error) {
	return s.repo.GetByID(ctx, id)
}
