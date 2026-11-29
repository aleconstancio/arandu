package guard

import (
	"context"
	"fmt"
	"regexp"

	"github.com/aleconstancio/arandu"
)

var citationAnchorRegex = regexp.MustCompile(`\[((?:clm|ev|art)[_-][a-zA-Z0-9_-]+)\]`)

// CitationConfig configures deterministic primary-source citation verification.
type CitationConfig struct {
	AllowedIDs   map[string]bool
	MinCitations int
}

// CitationVerifier validates that model outputs and artifacts cite only verified
// source IDs ([clm-...], [ev-...], [art-...]) present in the current turn's context,
// rejecting hallucinated or unauthorized references.
type CitationVerifier struct {
	cfg CitationConfig
}

var _ arandu.Verifier = (*CitationVerifier)(nil)

// NewCitationVerifier creates a CitationVerifier from cfg.
func NewCitationVerifier(cfg CitationConfig) *CitationVerifier {
	allowed := make(map[string]bool, len(cfg.AllowedIDs))
	for k, v := range cfg.AllowedIDs {
		if v {
			allowed[k] = true
		}
	}
	return &CitationVerifier{
		cfg: CitationConfig{
			AllowedIDs:   allowed,
			MinCitations: cfg.MinCitations,
		},
	}
}

// Name returns the verifier identifier.
func (v *CitationVerifier) Name() string { return "citations" }

// Verify checks all citation anchors in output against AllowedIDs and MinCitations.
func (v *CitationVerifier) Verify(_ context.Context, output string, _ map[string]any) ([]arandu.Violation, error) {
	matches := citationAnchorRegex.FindAllStringSubmatch(output, -1)
	var violations []arandu.Violation
	validCount := 0
	seenInvalid := make(map[string]bool)

	for _, m := range matches {
		id := m[1]
		if v.cfg.AllowedIDs[id] {
			validCount++
			continue
		}
		if !seenInvalid[id] {
			seenInvalid[id] = true
			violations = append(violations, arandu.Violation{
				Code:    "citation.unknown_source",
				Message: fmt.Sprintf("cited source %q is not present in verified context", id),
			})
		}
	}

	if v.cfg.MinCitations > 0 && validCount < v.cfg.MinCitations {
		violations = append(violations, arandu.Violation{
			Code:    "citation.insufficient",
			Message: fmt.Sprintf("expected at least %d verified source citations, got %d", v.cfg.MinCitations, validCount),
		})
	}
	return violations, nil
}

// ExtractCitations returns the unique verified citation IDs found in text.
func ExtractCitations(text string) []string {
	matches := citationAnchorRegex.FindAllStringSubmatch(text, -1)
	seen := make(map[string]bool, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}
