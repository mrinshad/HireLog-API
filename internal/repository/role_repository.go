package repository

import (
	"context"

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
