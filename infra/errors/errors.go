// Package errors provides sentinel errors for common application conditions.
package errors

import "errors"

var (
	// ErrNotFound indicates the requested resource does not exist.
	ErrNotFound = errors.New("not found")
	// ErrAlreadyExists indicates a resource with the same identifier already exists.
	ErrAlreadyExists = errors.New("already exists")
	// ErrUnauthorized indicates the caller is not authenticated.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden indicates the caller does not have permission.
	ErrForbidden = errors.New("forbidden")
	// ErrConflict indicates a state conflict (e.g., concurrent modification).
	ErrConflict = errors.New("conflict")
	// ErrValidation indicates the input failed validation.
	ErrValidation = errors.New("validation failed")
)

// Is wraps errors.Is for sentinel error comparison.
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As wraps errors.As for error type extraction.
func As(err error, target any) bool {
	return errors.As(err, target)
}
