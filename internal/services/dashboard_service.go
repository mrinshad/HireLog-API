package services

import (
	"context"

	"github.com/mrinshad/jobtrack-backend/internal/repository"
)

type DashboardService struct {
	repo *repository.DashboardRepository
}

func NewDashboardService(repo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) GetDashboardStats(ctx context.Context) (*repository.DashboardStats, error) {
	return s.repo.GetStats(ctx)
}

func (s *DashboardService) GetPipelineCounts(ctx context.Context) ([]repository.PipelineCount, error) {
	return s.repo.GetPipeline(ctx)
}
