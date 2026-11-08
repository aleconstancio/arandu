package sessionimport

import "errors"

var (
	// ErrInvalidRequest reports a missing or malformed scan/import field.
	ErrInvalidRequest = errors.New("session import: invalid request")
	// ErrInvalidSession reports a source session with missing or mismatched
	// provider/session identity.
	ErrInvalidSession = errors.New("session import: invalid provider session")
	// ErrUnknownProvider reports a provider absent from the registry.
	ErrUnknownProvider = errors.New("session import: unknown provider")
	// ErrDuplicateProvider reports a provider registered twice.
	ErrDuplicateProvider = errors.New("session import: duplicate provider")
	// ErrSessionNotFound reports a provider session missing from a source.
	ErrSessionNotFound = errors.New("session import: provider session not found")
	// ErrImportConflict reports changed content for an already imported
	// provider session without explicit replace.
	ErrImportConflict = errors.New("session import: provider session changed")
	// ErrNoSink reports an import without a persistence sink.
	ErrNoSink = errors.New("session import: no import sink")
)
