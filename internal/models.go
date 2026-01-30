package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// CompanyType represents the type of company as an enum
type CompanyType string

const (
	CompanyTypeCorporations       CompanyType = "Corporations"
	CompanyTypeNonProfit          CompanyType = "NonProfit"
	CompanyTypeCooperative        CompanyType = "Cooperative"
	CompanyTypeSoleProprietorship CompanyType = "Sole Proprietorship"
)

// Valid company types
var validCompanyTypes = map[CompanyType]bool{
	CompanyTypeCorporations:       true,
	CompanyTypeNonProfit:          true,
	CompanyTypeCooperative:        true,
	CompanyTypeSoleProprietorship: true,
}

// IsValid checks if the company type is valid
func (ct CompanyType) IsValid() bool {
	return validCompanyTypes[ct]
}

// String returns the string representation
func (ct CompanyType) String() string {
	return string(ct)
}

// Scan implements sql.Scanner interface
func (ct *CompanyType) Scan(value interface{}) error {
	if value == nil {
		return fmt.Errorf("company type cannot be null")
	}
	
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("company type must be a string")
	}
	
	*ct = CompanyType(str)
	if !ct.IsValid() {
		return fmt.Errorf("invalid company type: %s", str)
	}
	
	return nil
}

// Value implements driver.Valuer interface
func (ct CompanyType) Value() (driver.Value, error) {
	if !ct.IsValid() {
		return nil, fmt.Errorf("invalid company type: %s", ct)
	}
	return string(ct), nil
}

// Company represents a company entity
type Company struct {
	ID          int         `json:"-" db:"id"`
	UUID        string      `json:"uuid" db:"uuid"`
	Name        string      `json:"name" db:"name"`
	Description string      `json:"description,omitempty" db:"description"`
	Employees   int         `json:"amountOfEmployees" db:"amount_of_employees"`
	Registered  bool        `json:"registered" db:"registered"`
	Type        CompanyType `json:"type" db:"type"`
}

// CreateCompanyRequest represents the request to create a company
type CreateCompanyRequest struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Employees   int         `json:"amountOfEmployees"`
	Registered  bool        `json:"registered"`
	Type        CompanyType `json:"type"`
}

// PatchCompanyRequest represents the request to partially update a company
type PatchCompanyRequest struct {
	Name        *string      `json:"name,omitempty"`
	Description *string      `json:"description,omitempty"`
	Employees   *int         `json:"amountOfEmployees,omitempty"`
	Registered  *bool        `json:"registered,omitempty"`
	Type        *CompanyType `json:"type,omitempty"`
}

// Event represents an event triggered by API operations
type Event struct {
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	URL       string    `json:"url" db:"url"`
	Method    string    `json:"method" db:"method"`
	Request   string    `json:"request" db:"request"`
	Response  string    `json:"response" db:"response"`
}
