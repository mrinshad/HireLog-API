package repository

import (
	"context"
	"fmt"
	"strings"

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

func (r *ApplicationRepository) GetAllPaginated(ctx context.Context, params models.ApplicationQueryParams) ([]models.Application, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.RoleID != "" {
		id, err := uuid.Parse(params.RoleID)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("a.role_id = $%d", argIdx))
			args = append(args, id)
			argIdx++
		}
	}
	if params.Status != "" {
		statuses := strings.Split(params.Status, ",")
		placeholders := make([]string, len(statuses))
		for i, s := range statuses {
			placeholders[i] = fmt.Sprintf("$%d", argIdx)
			args = append(args, strings.TrimSpace(s))
			argIdx++
		}
		conditions = append(conditions, fmt.Sprintf("a.status IN (%s)", strings.Join(placeholders, ", ")))
	}
	if params.ReplyReceived == "true" || params.ReplyReceived == "false" {
		conditions = append(conditions, fmt.Sprintf("a.reply_received = $%d", argIdx))
		args = append(args, params.ReplyReceived == "true")
		argIdx++
	}
	if params.UpdatedFrom != "" {
		conditions = append(conditions, fmt.Sprintf("a.updated_at >= $%d::date", argIdx))
		args = append(args, params.UpdatedFrom)
		argIdx++
	}
	if params.UpdatedTo != "" {
		conditions = append(conditions, fmt.Sprintf("a.updated_at < ($%d::date + interval '1 day')", argIdx))
		args = append(args, params.UpdatedTo)
		argIdx++
	}
	if params.Search != "" {
		searchTerm := "%" + params.Search + "%"
		conditions = append(conditions, fmt.Sprintf("(c.name ILIKE $%d OR r.title ILIKE $%d OR COALESCE(a.notes, '') ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, searchTerm)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	fromClause := "FROM applications a JOIN roles r ON a.role_id = r.id JOIN companies c ON r.company_id = c.id"

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) %s %s", fromClause, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectCols := "a.id, a.role_id, a.status, a.applied_date, a.reply_received, a.last_reply_date, a.contact_person, a.contact_info, a.notes, a.created_at, a.updated_at"
	dataQuery := fmt.Sprintf("SELECT %s %s %s ORDER BY a.created_at DESC", selectCols, fromClause, whereClause)

	if params.PageSize > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
		args = append(args, params.PageSize, params.Offset)
	}

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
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
			return nil, 0, err
		}
		apps = append(apps, app)
	}
	return apps, total, nil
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
