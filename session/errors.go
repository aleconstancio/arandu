package session

import "errors"

var (
	// ErrSessionNotFound is returned when a session does not exist.
	ErrSessionNotFound = errors.New("session not found")

	// ErrSessionExpired is returned when a session has exceeded its max age.
	ErrSessionExpired = errors.New("session expired")

	// ErrMaxTurnsExceeded is returned when a session exceeds MaxTurns.
	ErrMaxTurnsExceeded = errors.New("max turns exceeded")

	// ErrUnauthorizedAccess is returned when organizationID doesn't match session.
	ErrUnauthorizedAccess = errors.New("unauthorized access to session")
)
