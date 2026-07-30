package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrinshad/jobtrack-backend/internal/models"
)

type CompanyRepository struct {
	db *pgxpool.Pool
}

func NewCompanyRepository(db *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{db: db}
}

func (r *CompanyRepository) Create(ctx context.Context, c *models.Company) error {
	query := `
		INSERT INTO companies (id, name, website, career_page_url, contact_page_url, location, recruiter_name, hr_email, other_emails, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		c.ID, c.Name, c.Website, c.CareerPageURL, c.ContactPageURL,
		c.Location, c.RecruiterName, c.HREmail, c.OtherEmails, c.Notes,
	).Scan(&c.CreatedAt, &c.UpdatedAt)

	return err
}

func (r *CompanyRepository) GetAll(ctx context.Context) ([]models.Company, error) {
	query := `SELECT id, name, website, location, created_at FROM companies ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var companies []models.Company
	for rows.Next() {
		var c models.Company
		if err := rows.Scan(&c.ID, &c.Name, &c.Website, &c.Location, &c.CreatedAt); err != nil {
			return nil, err
		}
		companies = append(companies, c)
	}
	return companies, nil
}

// Add these methods to CompanyRepository

func (r *CompanyRepository) GetAllPaginated(ctx context.Context, params models.CompanyQueryParams) ([]models.Company, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.Search != "" {
		searchTerm := "%" + params.Search + "%"
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR COALESCE(recruiter_name, '') ILIKE $%d OR COALESCE(notes, '') ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, searchTerm)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	fromClause := "FROM companies"

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) %s %s", fromClause, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectCols := "id, name, website, career_page_url, contact_page_url, location, recruiter_name, hr_email, other_emails, notes, created_at, updated_at"
	dataQuery := fmt.Sprintf("SELECT %s %s %s ORDER BY created_at DESC", selectCols, fromClause, whereClause)

	if params.PerPage > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
		args = append(args, params.PerPage, (params.Page-1)*params.PerPage)
	}

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var companies []models.Company
	for rows.Next() {
		var c models.Company
		if err := rows.Scan(
			&c.ID, &c.Name, &c.Website, &c.CareerPageURL, &c.ContactPageURL,
			&c.Location, &c.RecruiterName, &c.HREmail, &c.OtherEmails, &c.Notes,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		companies = append(companies, c)
	}
	return companies, total, nil
}

func (r *CompanyRepository) Update(ctx context.Context, c *models.Company) error {
	query := `
		UPDATE companies 
		SET name = $1, website = $2, career_page_url = $3, contact_page_url = $4, 
		    location = $5, recruiter_name = $6, hr_email = $7, other_emails = $8, 
		    notes = $9, updated_at = NOW()
		WHERE id = $10
	`
	commandTag, err := r.db.Exec(ctx, query,
		c.Name, c.Website, c.CareerPageURL, c.ContactPageURL,
		c.Location, c.RecruiterName, c.HREmail, c.OtherEmails, c.Notes, c.ID,
	)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return context.DeadlineExceeded // Or a custom "Not Found" error
	}

	return nil
}

func (r *CompanyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM companies WHERE id = $1`
	commandTag, err := r.db.Exec(ctx, query, id)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return context.DeadlineExceeded // Or a custom "Not Found" error
	}

	return nil
}

func (r *CompanyRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Company, error) {
	query := `
		SELECT id, name, location, website, notes, created_at, updated_at 
		FROM companies 
		WHERE id = $1
	`
	var c models.Company
	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Location, &c.Website, &c.Notes, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
