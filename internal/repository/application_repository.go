package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrinshad/jobtrack-backend/internal/models"
)

type ApplicationRepository struct {
	db *pgxpool.Pool
}

func NewApplicationRepository(db *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) Create(ctx context.Context, app *models.Application) error {
	query := `
		INSERT INTO applications (id, role_id, status, applied_date, reply_received, last_reply_date, contact_person, contact_info, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		app.ID, app.RoleID, app.Status, app.AppliedDate,
		app.ReplyReceived, app.LastReplyDate, app.ContactPerson, app.ContactInfo, app.Notes,
	).Scan(&app.CreatedAt, &app.UpdatedAt)

	return err
}

func (r *ApplicationRepository) GetAll(ctx context.Context) ([]models.Application, error) {
	query := `
		SELECT id, role_id, status, applied_date, reply_received, last_reply_date, contact_person, contact_info, notes, created_at, updated_at
		FROM applications
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var app models.Application
		if err := rows.Scan(
			&app.ID, &app.RoleID, &app.Status, &app.AppliedDate,
			&app.ReplyReceived, &app.LastReplyDate, &app.ContactPerson, &app.ContactInfo, &app.Notes,
			&app.CreatedAt, &app.UpdatedAt,
		); err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	return apps, nil
}

func (r *ApplicationRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Application, error) {
	query := `
		SELECT id, role_id, status, applied_date, reply_received, last_reply_date, contact_person, contact_info, notes, created_at, updated_at
		FROM applications
		WHERE id = $1
	`
	var app models.Application
	err := r.db.QueryRow(ctx, query, id).Scan(
		&app.ID, &app.RoleID, &app.Status, &app.AppliedDate,
		&app.ReplyReceived, &app.LastReplyDate, &app.ContactPerson, &app.ContactInfo, &app.Notes,
		&app.CreatedAt, &app.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *ApplicationRepository) UpdateStatus(ctx context.Context, appID uuid.UUID, newStatus string, notes *string) error {
	// 1. Begin the transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	// Ensure rollback is called if we exit with an error.
	// If tx.Commit() is called first, Rollback() does nothing.
	defer tx.Rollback(ctx)

	// 2. Update the Application's status and updated_at
	updateAppQuery := `
		UPDATE applications 
		SET status = $1, updated_at = NOW() 
		WHERE id = $2
	`
	commandTag, err := tx.Exec(ctx, updateAppQuery, newStatus, appID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return context.DeadlineExceeded // Or a custom "not found" error
	}

	// 3. Insert the Status History record
	insertHistoryQuery := `
		INSERT INTO application_status_history (id, application_id, status, notes)
		VALUES ($1, $2, $3, $4)
	`
	historyID := uuid.New()
	_, err = tx.Exec(ctx, insertHistoryQuery, historyID, appID, newStatus, notes)
	if err != nil {
		return err
	}

	// 4. Commit the transaction
	return tx.Commit(ctx)
}
