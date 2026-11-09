package control

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

const (
	defaultMaxInputBytes     = 64 * 1024
	defaultMaxListLimit      = 100
	defaultListLimit         = 20
	defaultMaxKnowledgeLimit = 50
	defaultKnowledgeLimit    = 20
	maxStartAttempts         = 10
	defaultStartAttempts     = 1
	maxIDBytes               = 128
	maxKindBytes             = 64
	maxInstructionBytes      = 8 * 1024
	maxReasonBytes           = 500
	maxIdempotencyKeyBytes   = 128
	maxQueryBytes            = 512
	maxRoutineNameBytes      = 200
	maxPayloadDepth          = 8
)

var forbiddenTokens = map[string]struct{}{
	"approve":   {},
	"approval":  {},
	"argv":      {},
	"bash":      {},
	"cmd":       {},
	"command":   {},
	"delete":    {},
	"endpoint":  {},
	"esign":     {},
	"exec":      {},
	"execute":   {},
	"fetch":     {},
	"file":      {},
	"filing":    {},
	"http":      {},
	"https":     {},
	"sh":        {},
	"shell":     {},
	"sign":      {},
	"signature": {},
	"uri":       {},
	"url":       {},
	"urls":      {},
}

func validateTenantID(tenantID string) error {
	if strings.TrimSpace(tenantID) == "" {
		return ErrTenantRequired
	}
	if len(tenantID) > maxIDBytes {
		return fmt.Errorf("%w: tenant id exceeds %d bytes", ErrLimitExceeded, maxIDBytes)
	}
	if hasUnsafeSpaceOrControl(tenantID) {
		return fmt.Errorf("%w: tenant id contains whitespace or control characters", ErrInvalidInput)
	}
	return nil
}

func validateID(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s is required", ErrInvalidInput, field)
	}
	if len(value) > maxIDBytes {
		return fmt.Errorf("%w: %s exceeds %d bytes", ErrLimitExceeded, field, maxIDBytes)
	}
	if hasUnsafeSpaceOrControl(value) {
		return fmt.Errorf("%w: %s contains whitespace or control characters", ErrInvalidInput, field)
	}
	return nil
}

func validateText(field, value string, maxBytes int, required bool) (string, error) {
	trimmed := strings.TrimSpace(value)
	if required && trimmed == "" {
		return "", fmt.Errorf("%w: %s is required", ErrInvalidInput, field)
	}
	if len(value) > maxBytes {
		return "", fmt.Errorf("%w: %s exceeds %d bytes", ErrLimitExceeded, field, maxBytes)
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return "", fmt.Errorf("%w: %s contains control characters", ErrInvalidInput, field)
		}
	}
	return value, nil
}

func validateKind(kind string) (string, error) {
	trimmed := strings.TrimSpace(kind)
	if trimmed == "" {
		return "", fmt.Errorf("%w: kind is required", ErrInvalidInput)
	}
	if len(trimmed) > maxKindBytes {
		return "", fmt.Errorf("%w: kind exceeds %d bytes", ErrLimitExceeded, maxKindBytes)
	}
	if hasUnsafeSpaceOrControl(trimmed) {
		return "", fmt.Errorf("%w: kind contains whitespace or control characters", ErrInvalidInput)
	}
	return trimmed, nil
}

func validateReservedKind(kind string) error {
	for _, token := range splitTokens(kind) {
		if _, reserved := forbiddenTokens[token]; reserved {
			return fmt.Errorf("%w: %q", ErrReservedKind, kind)
		}
	}
	return nil
}

func validatePayload(field string, raw json.RawMessage, maxBytes int) (json.RawMessage, error) {
	if isNilRaw(raw) {
		return nil, nil
	}
	if len(raw) > maxBytes {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrLimitExceeded, field, maxBytes)
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, fmt.Errorf("%w: %s must be valid JSON: %w", ErrInvalidInput, field, err)
	}
	if _, ok := value.(map[string]any); !ok {
		return nil, fmt.Errorf("%w: %s must be a JSON object", ErrInvalidInput, field)
	}
	if err := scanForbidden(value, 0); err != nil {
		return nil, err
	}
	return append(json.RawMessage(nil), raw...), nil
}

func scanForbidden(value any, depth int) error {
	if depth > maxPayloadDepth {
		return fmt.Errorf("%w: payload nesting exceeds %d", ErrLimitExceeded, maxPayloadDepth)
	}
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			for _, token := range splitTokens(key) {
				if _, forbidden := forbiddenTokens[token]; forbidden {
					return fmt.Errorf("%w: key %q", ErrForbiddenPayload, key)
				}
			}
			if err := scanForbidden(child, depth+1); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range typed {
			if err := scanForbidden(child, depth+1); err != nil {
				return err
			}
		}
	case string:
		// Reject an exact operation value such as {"action":"approve"} without
		// rejecting prose that merely mentions the word.
		normalized := strings.ToLower(strings.TrimSpace(typed))
		if _, forbidden := forbiddenTokens[normalized]; forbidden {
			return fmt.Errorf("%w: value %q", ErrForbiddenPayload, typed)
		}
	}
	return nil
}

func splitTokens(value string) []string {
	tokens := make([]string, 0, 4)
	var current strings.Builder
	previousLowerOrDigit := false
	flush := func() {
		if current.Len() == 0 {
			return
		}
		tokens = append(tokens, current.String())
		current.Reset()
	}
	for _, r := range value {
		if r == '_' || r == '-' || r == '.' || r == '/' || unicode.IsSpace(r) {
			flush()
			previousLowerOrDigit = false
			continue
		}
		if unicode.IsUpper(r) && previousLowerOrDigit {
			flush()
		}
		current.WriteRune(unicode.ToLower(r))
		previousLowerOrDigit = unicode.IsLower(r) || unicode.IsDigit(r)
	}
	flush()
	return tokens
}

func validateIdempotencyKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return "", nil
	}
	if len(key) > maxIdempotencyKeyBytes {
		return "", fmt.Errorf("%w: idempotency key exceeds %d bytes", ErrLimitExceeded, maxIdempotencyKeyBytes)
	}
	if hasUnsafeSpaceOrControl(key) {
		return "", fmt.Errorf("%w: idempotency key contains whitespace or control characters", ErrInvalidInput)
	}
	return key, nil
}

func normalizeLimit(limit, defaultValue, maxValue int) (int, error) {
	if limit < 0 {
		return 0, fmt.Errorf("%w: limit cannot be negative", ErrInvalidInput)
	}
	if limit == 0 {
		return defaultValue, nil
	}
	if limit > maxValue {
		return maxValue, nil
	}
	return limit, nil
}

func hasUnsafeSpaceOrControl(value string) bool {
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func isNilRaw(raw json.RawMessage) bool {
	return len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}
