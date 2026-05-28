package maat

import "fmt"

// Error is the base error type for all Maat operations.
// Wraps an operation name, message, and optional underlying error.
type Error struct {
	Op  string // Operation that failed (e.g., "Assemble", "Allocate")
	Msg string // Human-readable error message
	Err error  // Underlying error, if any
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("maat.%s: %s: %v", e.Op, e.Msg, e.Err)
	}
	return fmt.Sprintf("maat.%s: %s", e.Op, e.Msg)
}

func (e *Error) Unwrap() error { return e.Err }
