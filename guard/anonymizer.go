package guard

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// PIICategory classifies the type of PII detected.
type PIICategory string

// Built-in PII categories.
const (
	PIIName    PIICategory = "name"
	PIIEmail   PIICategory = "email"
	PIIPhone   PIICategory = "phone"
	PIIAddress PIICategory = "address"
	PIIURL     PIICategory = "url"
)

// TokenEntry records one anonymization replacement.
type TokenEntry struct {
	Original string      `json:"original"`
	Category PIICategory `json:"category"`
	Token    string      `json:"token"`
}

// TokenMap is the reversible mapping from tokens back to original PII.
type TokenMap struct {
	entries map[string]TokenEntry
	counter int
}

// NewTokenMap creates an empty TokenMap.
func NewTokenMap() *TokenMap {
	return &TokenMap{entries: make(map[string]TokenEntry)}
}

// NewTokenMapFromEntries restores a TokenMap from serialized entries.
func NewTokenMapFromEntries(entries map[string]TokenEntry) *TokenMap {
	cp := make(map[string]TokenEntry, len(entries))
	for k, v := range entries {
		cp[k] = v
	}
	return &TokenMap{entries: cp, counter: len(cp)}
}

// Entries returns a shallow copy of the token mappings for checkpoint serialization.
func (tm *TokenMap) Entries() map[string]TokenEntry {
	if tm == nil || len(tm.entries) == 0 {
		return nil
	}
	cp := make(map[string]TokenEntry, len(tm.entries))
	for k, v := range tm.entries {
		cp[k] = v
	}
	return cp
}

// Get returns the TokenEntry for a given token.
func (tm *TokenMap) Get(token string) (TokenEntry, bool) {
	e, ok := tm.entries[token]
	return e, ok
}

// Len returns the number of entries in the map.
func (tm *TokenMap) Len() int {
	return len(tm.entries)
}

// Range iterates over all entries, calling fn for each.
func (tm *TokenMap) Range(fn func(token string, entry TokenEntry)) {
	for k, v := range tm.entries {
		fn(k, v)
	}
}

// add inserts a new entry and returns the generated token.
func (tm *TokenMap) add(original string, category PIICategory) string {
	token := fmt.Sprintf("{{PII_%s_%d}}", strings.ToUpper(string(category)), tm.counter)
	tm.entries[token] = TokenEntry{
		Original: original,
		Category: category,
		Token:    token,
	}
	tm.counter++
	return token
}

// AnonymizeRule defines a PII detection pattern and its replacement.
type AnonymizeRule struct {
	Category   PIICategory
	Pattern    *regexp.Regexp
	TokenFunc  func(original string, index int) string // if nil, uses default format
	FilterFunc func(original string) bool              // if non-nil, returns true to skip anonymization
}

// Anonymizer strips PII from text and returns a reversible token map.
type Anonymizer struct {
	rules []AnonymizeRule
}

// NewAnonymizer creates an anonymizer with the given rules.
// If rules is nil, DefaultRules() is used.
func NewAnonymizer(rules []AnonymizeRule) *Anonymizer {
	if rules == nil {
		rules = DefaultRules()
	}
	return &Anonymizer{rules: rules}
}

// AnonymizePII scans text for PII, replaces matches with tokens, returns the token map.
// This is the original implementation that returns a reversible TokenMap.
func (a *Anonymizer) AnonymizePII(text string) (string, *TokenMap) {
	tm := NewTokenMap()
	result := text

	for _, rule := range a.rules {
		matches := rule.Pattern.FindAllStringIndex(result, -1)
		if len(matches) == 0 {
			continue
		}

		// Replace from end to preserve indices
		for i := len(matches) - 1; i >= 0; i-- {
			start, end := matches[i][0], matches[i][1]
			original := result[start:end]

			// Check if this match should be filtered out
			if rule.FilterFunc != nil && rule.FilterFunc(original) {
				continue
			}

			var token string
			if rule.TokenFunc != nil {
				token = rule.TokenFunc(original, tm.Len())
				tm.entries[token] = TokenEntry{
					Original: original,
					Category: rule.Category,
					Token:    token,
				}
				tm.counter++
			} else {
				token = tm.add(original, rule.Category)
			}

			result = result[:start] + token + result[end:]
		}
	}

	return result, tm
}

// Deanonymize replaces tokens in text with their original PII values.
func (a *Anonymizer) Deanonymize(text string, tm *TokenMap) string {
	if tm == nil || len(tm.entries) == 0 {
		return text
	}
	result := text
	tm.Range(func(token string, entry TokenEntry) {
		result = strings.ReplaceAll(result, token, entry.Original)
	})
	return result
}

// Anonymize anonymizes PII in text and discards the token map.
// This satisfies the compliance.Anonymizer interface.
func (a *Anonymizer) Anonymize(_ context.Context, text string) (string, error) {
	result, _ := a.AnonymizePII(text)
	return result, nil
}
