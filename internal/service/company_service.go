package service

import (
	"context"

	"github.com/aleksandarpetrovski1981-ux/xm_company/internal"
	"github.com/aleksandarpetrovski1981-ux/xm_company/internal/repository"
	"github.com/aleksandarpetrovski1981-ux/xm_company/pkg/errors"
)

// CompanyService defines the interface for company business logic
type CompanyService interface {
	Create(ctx context.Context, req *models.CreateCompanyRequest) (*models.Company, error)
	GetByUUID(ctx context.Context, uuid string) (*models.Company, error)
	Patch(ctx context.Context, uuid string, req *models.PatchCompanyRequest) (*models.Company, error)
	Delete(ctx context.Context, uuid string) error
}

// companyService implements CompanyService
type companyService struct {
	repo repository.CompanyRepository
}

// NewCompanyService creates a new company service
func NewCompanyService(repo repository.CompanyRepository) CompanyService {
	return &companyService{
		repo: repo,
	}
}

// Create creates a new company with validation
func (s *companyService) Create(ctx context.Context, req *models.CreateCompanyRequest) (*models.Company, error) {
	// Validation
	if req.Name == "" {
		return nil, errors.ErrCompanyNameRequired
	}
	if req.Employees < 0 {
		return nil, errors.ErrInvalidEmployeeCount
	}
	if !req.Type.IsValid() {
		return nil, errors.ErrInvalidCompanyType
	}

	company := &models.Company{
		Name:        req.Name,
		Description: req.Description,
		Employees:   req.Employees,
		Registered:  req.Registered,
		Type:        req.Type,
	}

	created, err := s.repo.Create(ctx, company)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// GetByUUID retrieves a company by UUID
func (s *companyService) GetByUUID(ctx context.Context, uuid string) (*models.Company, error) {
	return s.repo.FindByUUID(ctx, uuid)
}

// Patch partially updates a company
func (s *companyService) Patch(ctx context.Context, uuid string, req *models.PatchCompanyRequest) (*models.Company, error) {
	// Fetch existing company
	existing, err := s.repo.FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}

	// Apply patches
	if req.Name != nil {
		if *req.Name == "" {
			return nil, errors.ErrCompanyNameRequired
		}
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Employees != nil {
		if *req.Employees < 0 {
			return nil, errors.ErrInvalidEmployeeCount
		}
		existing.Employees = *req.Employees
	}
	if req.Registered != nil {
		existing.Registered = *req.Registered
	}
	if req.Type != nil {
		if !req.Type.IsValid() {
			return nil, errors.ErrInvalidCompanyType
		}
		existing.Type = *req.Type
	}

	// Update in database
	updated, err := s.repo.Update(ctx, existing)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// Delete deletes a company
func (s *companyService) Delete(ctx context.Context, uuid string) error {
	return s.repo.Delete(ctx, uuid)
}
