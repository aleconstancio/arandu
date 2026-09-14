package errors

import (
	"fmt"
	"testing"
)

func TestSentinels(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"ErrNotFound", ErrNotFound, "not found"},
		{"ErrAlreadyExists", ErrAlreadyExists, "already exists"},
		{"ErrUnauthorized", ErrUnauthorized, "unauthorized"},
		{"ErrForbidden", ErrForbidden, "forbidden"},
		{"ErrConflict", ErrConflict, "conflict"},
		{"ErrValidation", ErrValidation, "validation failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.want {
				t.Errorf("%s.Error() = %q, want %q", tt.name, tt.err.Error(), tt.want)
			}
		})
	}
}

func TestIs(t *testing.T) {
	err := fmt.Errorf("wrap: %w", ErrNotFound)
	if !Is(err, ErrNotFound) {
		t.Error("Is() should match wrapped ErrNotFound")
	}
	if Is(err, ErrAlreadyExists) {
		t.Error("Is() should not match ErrAlreadyExists")
	}
}
