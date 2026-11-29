package memory

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

// NormalizerFunc transforms a matched raw string into a canonical identifier.
type NormalizerFunc func(raw string) string

// DeterministicCanonicalizer normalizes rigid domain entities (IDs, dates, paths,
// numbers, emails) without any LLM calls to prevent semantic fragmentation.
type DeterministicCanonicalizer struct {
	mu     sync.RWMutex
	custom map[string]NormalizerFunc
}

// NewDeterministicCanonicalizer creates a zero-LLM entity canonicalizer with built-in rules.
func NewDeterministicCanonicalizer() *DeterministicCanonicalizer {
	return &DeterministicCanonicalizer{
		custom: make(map[string]NormalizerFunc),
	}
}

// Register installs a custom deterministic normalizer for an entity kind (e.g., from a Domain Pack).
func (c *DeterministicCanonicalizer) Register(kind string, fn NormalizerFunc) {
	if kind == "" || fn == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.custom[strings.ToLower(strings.TrimSpace(kind))] = fn
}

var (
	reNonDigits   = regexp.MustCompile(`\D+`)
	reDateDMY     = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{4})$`)
	reDateYMD     = regexp.MustCompile(`^(\d{4})[-/](\d{1,2})[-/](\d{1,2})(?:[T\s].*)?$`)
	reMultiSpaces = regexp.MustCompile(`\s+`)
)

// Canonicalize implements EntityCanonicalizer deterministically.
func (c *DeterministicCanonicalizer) Canonicalize(_ context.Context, kind, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	k := strings.ToLower(strings.TrimSpace(kind))

	c.mu.RLock()
	fn, ok := c.custom[k]
	c.mu.RUnlock()
	if ok {
		return fn(trimmed), nil
	}

	switch k {
	case "date", "deadline", "timestamp":
		return canonicalDate(trimmed), nil
	case "cpf", "cnpj", "tax_id":
		return canonicalTaxID(trimmed), nil
	case "email":
		return strings.ToLower(trimmed), nil
	case "path", "file", "uri":
		if strings.Contains(trimmed, "://") {
			return strings.TrimRight(trimmed, "/"), nil
		}
		return filepath.Clean(trimmed), nil
	case "number", "currency", "amount":
		return canonicalNumber(trimmed), nil
	default:
		return canonicalText(trimmed), nil
	}
}

func canonicalDate(s string) string {
	if m := reDateDMY.FindStringSubmatch(s); len(m) == 4 {
		return pad2(m[3]) + "-" + pad2(m[2]) + "-" + pad2(m[1])
	}
	if m := reDateYMD.FindStringSubmatch(s); len(m) == 4 {
		return m[1] + "-" + pad2(m[2]) + "-" + pad2(m[3])
	}
	return canonicalText(s)
}

func pad2(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

func canonicalTaxID(s string) string {
	digits := reNonDigits.ReplaceAllString(s, "")
	switch len(digits) {
	case 11:
		return "cpf:" + digits
	case 14:
		return "cnpj:" + digits
	default:
		return "id:" + digits
	}
}

func canonicalNumber(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) || r == '.' || r == '-' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		return canonicalText(s)
	}
	return out
}

func canonicalText(s string) string {
	lower := strings.ToLower(strings.TrimSpace(s))
	return reMultiSpaces.ReplaceAllString(lower, " ")
}

var _ EntityCanonicalizer = (*DeterministicCanonicalizer)(nil)
