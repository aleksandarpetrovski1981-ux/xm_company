package errors

import "errors"

var (
	// ErrCompanyNotFound is returned when a company is not found
	ErrCompanyNotFound = errors.New("company not found")

	// ErrCompanyNameRequired is returned when company name is empty
	ErrCompanyNameRequired = errors.New("company name is required")

	// ErrInvalidCompanyType is returned when company type is invalid
	ErrInvalidCompanyType = errors.New("invalid company type")

	// ErrInvalidEmployeeCount is returned when employee count is negative
	ErrInvalidEmployeeCount = errors.New("employee count must be non-negative")

	// ErrDuplicateCompanyName is returned when company name already exists
	ErrDuplicateCompanyName = errors.New("company name already exists")

	// ErrUnauthorized is returned when authentication fails
	ErrUnauthorized = errors.New("unauthorized")

	// ErrInvalidToken is returned when JWT token is invalid
	ErrInvalidToken = errors.New("invalid token")

	// ErrMissingToken is returned when JWT token is missing
	ErrMissingToken = errors.New("missing authorization token")
)
