package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// We define these structs locally since they are specific to dashboard aggregations,
// but you can move them to models/ if you prefer.
type DashboardStats struct {
	TotalApplications int     `json:"total_applications"`
	InInterview       int     `json:"in_interview"`
	Offers            int     `json:"offers"`
	ResponseRate      float64 `json:"response_rate"`
}

type PipelineCount struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

type DashboardRepository struct {
	db *pgxpool.Pool // ✅ Using your correct pgxpool setup
}

func NewDashboardRepository(db *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) GetStats(ctx context.Context) (*DashboardStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE status ILIKE 'interview') as in_interview,
			COUNT(*) FILTER (WHERE status ILIKE 'offer') as offers,
			CASE 
				WHEN COUNT(*) = 0 THEN 0.0
				ELSE ROUND((COUNT(*) FILTER (WHERE status NOT IN ('Interested', 'Planned', 'Applied', 'Withdrawn'))::numeric / COUNT(*)::numeric) * 100, 1)
			END as response_rate
		FROM applications
	`
	var stats DashboardStats
	err := r.db.QueryRow(ctx, query).Scan(
		&stats.TotalApplications,
		&stats.InInterview,
		&stats.Offers,
		&stats.ResponseRate,
	)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *DashboardRepository) GetPipeline(ctx context.Context) ([]PipelineCount, error) {
	query := `
		SELECT status, COUNT(*) as count 
		FROM applications 
		GROUP BY status
		ORDER BY count DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []PipelineCount
	for rows.Next() {
		var pc PipelineCount
		if err := rows.Scan(&pc.Status, &pc.Count); err != nil {
			return nil, err
		}
		counts = append(counts, pc)
	}

	if counts == nil {
		counts = []PipelineCount{}
	}

	return counts, nil
}
