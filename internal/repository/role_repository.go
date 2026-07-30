package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/mrinshad/jobtrack-backend/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoleRepository struct {
	db *pgxpool.Pool
}

func NewRoleRepository(db *pgxpool.Pool) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) Create(ctx context.Context, role *models.Role) error {
	query := `
		INSERT INTO roles (id, company_id, title, job_url, location, source, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		role.ID, role.CompanyID, role.Title, role.JobURL, role.Location, role.Source, role.Notes,
	).Scan(&role.CreatedAt, &role.UpdatedAt)

	return err
}

func (r *RoleRepository) GetByCompanyID(ctx context.Context, companyID uuid.UUID) ([]models.Role, error) {
	query := `
		SELECT id, company_id, title, job_url, location, source, notes, created_at, updated_at 
		FROM roles 
		WHERE company_id = $1 
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(
			&role.ID, &role.CompanyID, &role.Title, &role.JobURL,
			&role.Location, &role.Source, &role.Notes, &role.CreatedAt, &role.UpdatedAt,
		); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *RoleRepository) GetAll(ctx context.Context) ([]models.Role, error) {
	query := `
		SELECT id, company_id, title, job_url, location, source, notes, created_at, updated_at 
		FROM roles 
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(
			&role.ID, &role.CompanyID, &role.Title, &role.JobURL,
			&role.Location, &role.Source, &role.Notes, &role.CreatedAt, &role.UpdatedAt,
		); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (r *RoleRepository) GetAllPaginated(ctx context.Context, params models.RoleQueryParams) ([]models.Role, int, error) {
	conditions := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.CompanyID != "" {
		id, err := uuid.Parse(params.CompanyID)
		if err == nil {
			conditions = append(conditions, fmt.Sprintf("r.company_id = $%d", argIdx))
			args = append(args, id)
			argIdx++
		}
	}
	if params.Source != "" {
		conditions = append(conditions, fmt.Sprintf("r.source ILIKE $%d", argIdx))
		args = append(args, "%"+params.Source+"%")
		argIdx++
	}
	if params.CreatedFrom != "" {
		conditions = append(conditions, fmt.Sprintf("r.created_at >= $%d::date", argIdx))
		args = append(args, params.CreatedFrom)
		argIdx++
	}
	if params.CreatedTo != "" {
		conditions = append(conditions, fmt.Sprintf("r.created_at < ($%d::date + interval '1 day')", argIdx))
		args = append(args, params.CreatedTo)
		argIdx++
	}
	if params.Search != "" {
		searchTerm := "%" + params.Search + "%"
		conditions = append(conditions, fmt.Sprintf("(c.name ILIKE $%d OR r.title ILIKE $%d OR COALESCE(r.notes, '') ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, searchTerm)
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	fromClause := "FROM roles r JOIN companies c ON r.company_id = c.id"

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) %s %s", fromClause, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	selectCols := "r.id, r.company_id, r.title, r.job_url, r.location, r.source, r.notes, r.created_at, r.updated_at"
	dataQuery := fmt.Sprintf("SELECT %s %s %s ORDER BY r.created_at DESC", selectCols, fromClause, whereClause)

	if params.PerPage > 0 {
		dataQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
		args = append(args, params.PerPage, (params.Page-1)*params.PerPage)
	}

	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(
			&role.ID, &role.CompanyID, &role.Title, &role.JobURL,
			&role.Location, &role.Source, &role.Notes, &role.CreatedAt, &role.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		roles = append(roles, role)
	}
	return roles, total, nil
}

func (r *RoleRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Role, error) {
	query := `
		SELECT id, company_id, title, job_url, location, source, notes, created_at, updated_at 
		FROM roles 
		WHERE id = $1
	`
	var role models.Role
	err := r.db.QueryRow(ctx, query, id).Scan(
		&role.ID, &role.CompanyID, &role.Title, &role.JobURL,
		&role.Location, &role.Source, &role.Notes, &role.CreatedAt, &role.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &role, nil
}
