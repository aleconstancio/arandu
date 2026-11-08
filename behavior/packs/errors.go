package packs

import "errors"

var (
	// ErrPromptNotFound is returned when no prompt with the requested ID is
	// visible from the resolution scope.
	ErrPromptNotFound = errors.New("packs: prompt not found")

	// ErrVersionNotFound is returned when a prompt exists but the pinned
	// version is not available.
	ErrVersionNotFound = errors.New("packs: prompt version not found")

	// ErrInvalidPack is returned when a pack fails validation.
	ErrInvalidPack = errors.New("packs: invalid pack")

	// ErrInvalidPrompt is returned when a prompt fails validation.
	ErrInvalidPrompt = errors.New("packs: invalid prompt")

	// ErrInvalidOverride is returned when an override fails validation.
	ErrInvalidOverride = errors.New("packs: invalid override")

	// ErrInvalidScope is returned for an unknown scope or an invalid
	// scope/owner combination.
	ErrInvalidScope = errors.New("packs: invalid scope")

	// ErrInvalidVersion is returned when a version is not MAJOR.MINOR.PATCH.
	ErrInvalidVersion = errors.New("packs: invalid version")

	// ErrInvalidPlaceholder is returned when prompt placeholders are
	// malformed or do not match the supplied values.
	ErrInvalidPlaceholder = errors.New("packs: invalid placeholder")

	// ErrInvalidSchema is returned when a structured output schema reference
	// is incomplete or invalid.
	ErrInvalidSchema = errors.New("packs: invalid output schema")

	// ErrDuplicatePack is returned when the same pack ID and version are
	// registered twice at the same scope and owner.
	ErrDuplicatePack = errors.New("packs: duplicate pack")
)
