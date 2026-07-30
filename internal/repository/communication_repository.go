package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrinshad/jobtrack-backend/internal/models"
)

type CommunicationRepository struct {
	db *pgxpool.Pool
}

func NewCommunicationRepository(db *pgxpool.Pool) *CommunicationRepository {
	return &CommunicationRepository{db: db}
}

func (r *CommunicationRepository) Create(ctx context.Context, comm *models.Communication) error {
	query := `
		INSERT INTO communications (id, application_id, communication_date, type, direction, subject, content)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		comm.ID, comm.ApplicationID, comm.CommunicationDate,
		comm.Type, comm.Direction, comm.Subject, comm.Content,
	).Scan(&comm.CreatedAt, &comm.UpdatedAt)

	return err
}

func (r *CommunicationRepository) GetByApplicationID(ctx context.Context, applicationID uuid.UUID) ([]models.Communication, error) {
	query := `
		SELECT id, application_id, communication_date, type, direction, subject, content, created_at, updated_at
		FROM communications
		WHERE application_id = $1
		ORDER BY communication_date DESC
	`
	rows, err := r.db.Query(ctx, query, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comms []models.Communication
	for rows.Next() {
		var c models.Communication
		if err := rows.Scan(
			&c.ID, &c.ApplicationID, &c.CommunicationDate, &c.Type,
			&c.Direction, &c.Subject, &c.Content, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		comms = append(comms, c)
	}
	return comms, nil
}

func (r *CommunicationRepository) GetAll(ctx context.Context) ([]models.Communication, error) {
	query := `
		SELECT id, application_id, communication_date, type, direction, subject, content, created_at, updated_at
		FROM communications
		ORDER BY communication_date DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comms []models.Communication
	for rows.Next() {
		var c models.Communication
		if err := rows.Scan(
			&c.ID, &c.ApplicationID, &c.CommunicationDate, &c.Type,
			&c.Direction, &c.Subject, &c.Content, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		comms = append(comms, c)
	}
	return comms, nil
}
