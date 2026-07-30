package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/repository"
)

type ApplicationService struct {
	repo *repository.ApplicationRepository
}

func NewApplicationService(repo *repository.ApplicationRepository) *ApplicationService {
	return &ApplicationService{repo: repo}
}

func (s *ApplicationService) CreateApplication(ctx context.Context, app *models.Application) error {
	app.ID = uuid.New()

	if app.Status == "" {
		app.Status = "Interested" // Default status as per your design
	}

	return s.repo.Create(ctx, app)
}

func (s *ApplicationService) GetAllApplications(ctx context.Context) ([]models.Application, error) {
	return s.repo.GetAll(ctx)
}

func (s *ApplicationService) GetAllApplicationsPaginated(ctx context.Context, params models.ApplicationQueryParams) ([]models.Application, int, error) {
	return s.repo.GetAllPaginated(ctx, params)
}

// Add this method to ApplicationService

func (s *ApplicationService) GetApplicationByID(ctx context.Context, id uuid.UUID) (*models.Application, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ApplicationService) UpdateApplicationStatus(ctx context.Context, appID uuid.UUID, newStatus string, notes *string) error {
	// You could add business validation here, e.g., checking if the status is one of your predefined statuses.
	return s.repo.UpdateStatus(ctx, appID, newStatus, notes)
}
