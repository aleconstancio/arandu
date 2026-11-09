package variants

import "errors"

var (
	// ErrInvalidScope is returned when a tenant or workspace scope is missing
	// or malformed.
	ErrInvalidScope = errors.New("variants: invalid scope")

	// ErrInvalidGroup is returned when a variant group request is inconsistent.
	ErrInvalidGroup = errors.New("variants: invalid group")

	// ErrInvalidVariant is returned when a variant request or outcome is
	// inconsistent.
	ErrInvalidVariant = errors.New("variants: invalid variant")

	// ErrInvalidFusion is returned when a fusion request cannot be applied.
	ErrInvalidFusion = errors.New("variants: invalid fusion")

	// ErrGroupNotFound is returned when a group does not exist in the scope.
	ErrGroupNotFound = errors.New("variants: group not found")

	// ErrVariantNotFound is returned when a variant does not exist in the
	// scope or group.
	ErrVariantNotFound = errors.New("variants: variant not found")

	// ErrFusionNotFound is returned when a fusion result does not exist in the
	// scope.
	ErrFusionNotFound = errors.New("variants: fusion not found")

	// ErrDuplicateVariant is returned when a group repeats a run ID or label.
	ErrDuplicateVariant = errors.New("variants: duplicate variant")

	// ErrVariantTerminal is returned when an operation needs a non-terminal
	// variant.
	ErrVariantTerminal = errors.New("variants: variant is terminal")
)
