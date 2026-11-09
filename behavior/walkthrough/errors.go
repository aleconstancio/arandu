package walkthrough

import "errors"

var (
	// ErrInvalidRequest is returned when a walkthrough request is missing
	// required revision, metadata or change fields.
	ErrInvalidRequest = errors.New("walkthrough: invalid request")

	// ErrGeneratorRequired is returned when an engine is created or used
	// without a generator.
	ErrGeneratorRequired = errors.New("walkthrough: generator is required")

	// ErrInvalidStop is returned when a generated stop is malformed.
	ErrInvalidStop = errors.New("walkthrough: invalid stop")

	// ErrInvalidAnchor is returned when a stop anchor has no path, an invalid
	// line range or a malformed digest.
	ErrInvalidAnchor = errors.New("walkthrough: invalid anchor")

	// ErrInvalidObservation is returned when an observation has an unknown
	// kind or empty text.
	ErrInvalidObservation = errors.New("walkthrough: invalid observation")

	// ErrDuplicateStop is returned when two stops share an ID.
	ErrDuplicateStop = errors.New("walkthrough: duplicate stop")

	// ErrInvalidWalkthrough is returned when a walkthrough cannot be checked.
	ErrInvalidWalkthrough = errors.New("walkthrough: invalid walkthrough")
)
