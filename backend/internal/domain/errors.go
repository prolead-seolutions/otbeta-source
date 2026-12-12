package domain

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound indicates the requested aggregate does not exist.
	ErrNotFound = errors.New("resource not found")
	// ErrInvalidInput indicates malformed or missing caller input.
	ErrInvalidInput = errors.New("invalid input")
	// ErrComplianceBlocked indicates the AHIMA/ACDIS compliance firewall rejected a query.
	ErrComplianceBlocked = errors.New("query blocked by compliance firewall")
	// ErrDuplicateQuery indicates an active or answered query already exists for the same audit and rule.
	ErrDuplicateQuery = errors.New("duplicate active query for rule")
)

// DomainError wraps a sentinel error with contextual detail while preserving errors.Is.
type DomainError struct {
	Sentinel error
	Message  string
}

func (e *DomainError) Error() string {
	if e.Message == "" {
		return e.Sentinel.Error()
	}
	return fmt.Sprintf("%s: %s", e.Sentinel.Error(), e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Sentinel
}
