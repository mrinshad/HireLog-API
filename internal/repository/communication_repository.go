package repository

import (
	"context"
	"fmt"
	"strings"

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

func (r *CommunicationRepository) GetAllPaginated(ctx context.Context, params models.CommunicationQueryParams) ([]models.Communication, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.ApplicationID != "" {
		id, err := uuid.Parse(params.ApplicationID)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("application_id = $%d", argIdx))
			args = append(args, id)
			argIdx++
		}
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	fromClause := "FROM communications"

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) %s %s", fromClause, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectCols := "id, application_id, communication_date, type, direction, subject, content, created_at, updated_at"
	dataQuery := fmt.Sprintf("SELECT %s %s %s ORDER BY communication_date DESC", selectCols, fromClause, whereClause)

	if params.PerPage > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
		args = append(args, params.PerPage, (params.Page-1)*params.PerPage)
	}

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var comms []models.Communication
	for rows.Next() {
		var c models.Communication
		if err := rows.Scan(
			&c.ID, &c.ApplicationID, &c.CommunicationDate, &c.Type,
			&c.Direction, &c.Subject, &c.Content, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		comms = append(comms, c)
	}
	return comms, total, nil
}
