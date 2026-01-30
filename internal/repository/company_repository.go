package repository

import (
	"context"
	"database/sql"

	models "github.com/aleksandarpetrovski1981-ux/xm_company/internal"
	"github.com/aleksandarpetrovski1981-ux/xm_company/pkg/errors"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

// CompanyRepository defines the interface for company data access
type CompanyRepository interface {
	Create(ctx context.Context, company *models.Company) (*models.Company, error)
	FindByUUID(ctx context.Context, uuid string) (*models.Company, error)
	Update(ctx context.Context, company *models.Company) (*models.Company, error)
	Delete(ctx context.Context, uuid string) error
}

// postgresCompanyRepository implements CompanyRepository for PostgreSQL
type postgresCompanyRepository struct {
	db *sqlx.DB
}

// NewPostgresCompanyRepository creates a new PostgreSQL company repository
func NewPostgresCompanyRepository(db *sqlx.DB) CompanyRepository {
	return &postgresCompanyRepository{db: db}
}

// Create inserts a new company into the database
func (r *postgresCompanyRepository) Create(ctx context.Context, company *models.Company) (*models.Company, error) {
	// Generate UUID
	company.UUID = uuid.New().String()

	// Convert bool to int for database (0 or 1)
	registered := 0
	if company.Registered {
		registered = 1
	}

	query := `
		INSERT INTO test.company (uuid, name, description, amount_of_employees, registered, type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, uuid, name, description, amount_of_employees, registered, type
	`

	var result struct {
		ID          int    `db:"id"`
		UUID        string `db:"uuid"`
		Name        string `db:"name"`
		Description string `db:"description"`
		Employees   int    `db:"amount_of_employees"`
		Registered  int    `db:"registered"`
		Type        string `db:"type"`
	}

	err := r.db.QueryRowxContext(
		ctx,
		query,
		company.UUID,
		company.Name,
		company.Description,
		company.Employees,
		registered,
		company.Type.String(),
	).StructScan(&result)

	if err != nil {
		// Check for duplicate name error
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return nil, errors.ErrDuplicateCompanyName
			}
		}
		return nil, err
	}

	company.ID = result.ID
	company.Registered = result.Registered == 1
	company.Type = models.CompanyType(result.Type)

	return company, nil
}

// FindByUUID retrieves a company by its UUID
func (r *postgresCompanyRepository) FindByUUID(ctx context.Context, uuid string) (*models.Company, error) {
	query := `
		SELECT id, uuid, name, description, amount_of_employees, registered, type
		FROM test.company
		WHERE uuid = $1
	`

	var result struct {
		ID          int    `db:"id"`
		UUID        string `db:"uuid"`
		Name        string `db:"name"`
		Description string `db:"description"`
		Employees   int    `db:"amount_of_employees"`
		Registered  int    `db:"registered"`
		Type        string `db:"type"`
	}

	err := r.db.GetContext(ctx, &result, query, uuid)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrCompanyNotFound
		}
		return nil, err
	}

	company := &models.Company{
		ID:          result.ID,
		UUID:        result.UUID,
		Name:        result.Name,
		Description: result.Description,
		Employees:   result.Employees,
		Registered:  result.Registered == 1,
		Type:        models.CompanyType(result.Type),
	}

	return company, nil
}

// Update updates an existing company
func (r *postgresCompanyRepository) Update(ctx context.Context, company *models.Company) (*models.Company, error) {
	registered := 0
	if company.Registered {
		registered = 1
	}

	query := `
		UPDATE test.company
		SET name = $1, description = $2, amount_of_employees = $3, registered = $4, type = $5
		WHERE uuid = $6
		RETURNING id, uuid, name, description, amount_of_employees, registered, type
	`

	var result struct {
		ID          int    `db:"id"`
		UUID        string `db:"uuid"`
		Name        string `db:"name"`
		Description string `db:"description"`
		Employees   int    `db:"amount_of_employees"`
		Registered  int    `db:"registered"`
		Type        string `db:"type"`
	}

	err := r.db.QueryRowxContext(
		ctx,
		query,
		company.Name,
		company.Description,
		company.Employees,
		registered,
		company.Type.String(),
		company.UUID,
	).StructScan(&result)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.ErrCompanyNotFound
		}
		// Check for duplicate name error
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return nil, errors.ErrDuplicateCompanyName
			}
		}
		return nil, err
	}

	company.ID = result.ID
	company.Registered = result.Registered == 1
	company.Type = models.CompanyType(result.Type)

	return company, nil
}

// Delete removes a company from the database
func (r *postgresCompanyRepository) Delete(ctx context.Context, uuid string) error {
	query := `DELETE FROM test.company WHERE uuid = $1`

	result, err := r.db.ExecContext(ctx, query, uuid)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.ErrCompanyNotFound
	}

	return nil
}
