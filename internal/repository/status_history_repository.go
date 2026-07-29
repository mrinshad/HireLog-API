package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrinshad/jobtrack-backend/internal/models"
)

type StatusHistoryRepository struct {
	db *pgxpool.Pool
}

func NewStatusHistoryRepository(db *pgxpool.Pool) *StatusHistoryRepository {
	return &StatusHistoryRepository{db: db}
}

func (r *StatusHistoryRepository) Create(ctx context.Context, history *models.ApplicationStatusHistory) error {
	query := `
		INSERT INTO application_status_history (id, application_id, status, notes)
		VALUES ($1, $2, $3, $4)
		RETURNING changed_at
	`
	err := r.db.QueryRow(ctx, query,
		history.ID, history.ApplicationID, history.Status, history.Notes,
	).Scan(&history.ChangedAt)

	return err
}

func (r *StatusHistoryRepository) GetByApplicationID(ctx context.Context, applicationID uuid.UUID) ([]models.ApplicationStatusHistory, error) {
	query := `
		SELECT id, application_id, status, notes, changed_at
		FROM application_status_history
		WHERE application_id = $1
		ORDER BY changed_at DESC
	`
	rows, err := r.db.Query(ctx, query, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var histories []models.ApplicationStatusHistory
	for rows.Next() {
		var h models.ApplicationStatusHistory
		if err := rows.Scan(&h.ID, &h.ApplicationID, &h.Status, &h.Notes, &h.ChangedAt); err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}
	return histories, nil
}
