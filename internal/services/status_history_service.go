package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrinshad/jobtrack-backend/internal/models"
	"github.com/mrinshad/jobtrack-backend/internal/repository"
)

type StatusHistoryService struct {
	repo *repository.StatusHistoryRepository
}

func NewStatusHistoryService(repo *repository.StatusHistoryRepository) *StatusHistoryService {
	return &StatusHistoryService{repo: repo}
}

func (s *StatusHistoryService) CreateHistory(ctx context.Context, history *models.ApplicationStatusHistory) error {
	history.ID = uuid.New()
	return s.repo.Create(ctx, history)
}

func (s *StatusHistoryService) GetHistoryByApplication(ctx context.Context, applicationID uuid.UUID) ([]models.ApplicationStatusHistory, error) {
	return s.repo.GetByApplicationID(ctx, applicationID)
}
