package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/repository"
)

type CommunicationService struct {
	repo *repository.CommunicationRepository
}

func NewCommunicationService(repo *repository.CommunicationRepository) *CommunicationService {
	return &CommunicationService{repo: repo}
}

func (s *CommunicationService) CreateCommunication(ctx context.Context, comm *models.Communication) error {
	comm.ID = uuid.New()

	// If no specific communication date was provided, assume it happened now
	if comm.CommunicationDate.IsZero() {
		comm.CommunicationDate = time.Now()
	}

	return s.repo.Create(ctx, comm)
}

func (s *CommunicationService) GetCommunicationsByApplication(ctx context.Context, applicationID uuid.UUID) ([]models.Communication, error) {
	return s.repo.GetByApplicationID(ctx, applicationID)
}

func (s *CommunicationService) GetAllCommunications(ctx context.Context) ([]models.Communication, error) {
	return s.repo.GetAll(ctx)
}

func (s *CommunicationService) GetAllCommunicationsPaginated(ctx context.Context, params models.CommunicationQueryParams) ([]models.Communication, int, error) {
	return s.repo.GetAllPaginated(ctx, params)
}
