package guard

import (
	"context"
	"strings"

	"github.com/aleconstancio/arandu"
)

// ImmutableFact declares a fact that must appear in LLM output.
type ImmutableFact struct {
	Category string   // e.g. "company", "metric", "person", "regulation"
	Values   []string // values that must be preserved exactly
}

// GroundingConfig configures the grounding validator.
type GroundingConfig struct {
	Facts         []ImmutableFact // immutable facts the LLM must preserve
	Forbidden     []string        // strings that must NOT appear in output
	MaxFabricated int             // max allowed new terms not in facts (0 = strict)
}

// ValidateResult is the output of a grounding check.
type ValidateResult struct {
	Valid          bool
	MissingFacts   []string // facts expected but not found in output
	Fabricated     []string // terms in output not present in any fact
	ForbiddenFound []string // forbidden strings that appeared
}

// GroundingValidator checks LLM output against immutable facts.
type GroundingValidator struct {
	config    GroundingConfig
	factIndex map[string]bool // all allowed values across all facts
}

// NewGroundingValidator creates a validator from the config.
func NewGroundingValidator(cfg GroundingConfig) *GroundingValidator {
	index := make(map[string]bool)
	for _, fact := range cfg.Facts {
		for _, v := range fact.Values {
			// Only whole fact values ground output. Sub-tokens are not
			// indexed, so a standalone fabricated token that happens to be a
			// word inside a declared value (e.g. "Corp") stays ungrounded.
			index[strings.ToLower(v)] = true
		}
	}
	return &GroundingValidator{config: cfg, factIndex: index}
}

// Validate checks that LLM output references only immutable facts.
func (v *GroundingValidator) Validate(llmOutput string) ValidateResult {
	result := ValidateResult{Valid: true}

	outputLower := strings.ToLower(llmOutput)

	// Check that each fact category has at least one value present
	for _, fact := range v.config.Facts {
		found := false
		for _, val := range fact.Values {
			if strings.Contains(outputLower, strings.ToLower(val)) {
				found = true
				break
			}
		}
		if !found {
			result.MissingFacts = append(result.MissingFacts, fact.Category+":"+strings.Join(fact.Values, "|"))
		}
	}

	// Check forbidden strings
	for _, forbidden := range v.config.Forbidden {
		if strings.Contains(outputLower, strings.ToLower(forbidden)) {
			result.ForbiddenFound = append(result.ForbiddenFound, forbidden)
		}
	}

	// Check fabrication (only if MaxFabricated >= 0)
	if v.config.MaxFabricated >= 0 {
		words := extractWords(llmOutput)
		grounded := v.groundedTokens(words)
		for i, word := range words {
			if !grounded[i] && !isCommonWord(word) {
				result.Fabricated = append(result.Fabricated, word)
			}
		}
		if len(result.Fabricated) > v.config.MaxFabricated {
			result.Valid = false
			// Report ungrounded terms as missing too, mirroring
			// engine/core/prompt/grounding: fabricated anchors that exceed
			// the allowance are surfaced alongside missing facts.
			for _, word := range result.Fabricated {
				if !containsString(result.MissingFacts, word) {
					result.MissingFacts = append(result.MissingFacts, word)
				}
			}
		}
	}

	if len(result.MissingFacts) > 0 || len(result.ForbiddenFound) > 0 {
		result.Valid = false
	}

	return result
}

// groundedTokens marks which of the tokenized output words are covered by a
// whole declared fact value. A word is grounded only when it is part of a full
// fact value appearing contiguously in the output; a sub-token appearing on
// its own is not grounded.
func (v *GroundingValidator) groundedTokens(words []string) []bool {
	grounded := make([]bool, len(words))
	if len(words) == 0 {
		return grounded
	}

	lowerWords := make([]string, len(words))
	for i, w := range words {
		lowerWords[i] = strings.ToLower(w)
	}

	for value := range v.factIndex {
		factWords := extractWords(value)
		if len(factWords) == 0 {
			continue
		}
		for i := 0; i+len(factWords) <= len(lowerWords); i++ {
			match := true
			for j, fw := range factWords {
				if lowerWords[i+j] != fw {
					match = false
					break
				}
			}
			if match {
				for j := range factWords {
					grounded[i+j] = true
				}
			}
		}
	}
	return grounded
}

// containsString reports whether list already holds item.
func containsString(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

// extractWords splits text into individual words for fabrication checking.
func extractWords(text string) []string {
	words := strings.FieldsFunc(text, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9')
	})
	return words
}

// isCommonWord filters out common English/Portuguese words from fabrication checks.
func isCommonWord(word string) bool {
	common := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true, "but": true, "comply": true, "uses": true,
		"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
		"with": true, "by": true, "from": true, "is": true, "are": true, "was": true,
		"were": true, "be": true, "been": true, "being": true, "have": true, "has": true,
		"had": true, "do": true, "does": true, "did": true, "will": true, "would": true,
		"could": true, "should": true, "may": true, "might": true, "can": true, "shall": true,
		"not": true, "no": true, "nor": true, "so": true, "if": true, "then": true,
		"else": true, "when": true, "while": true, "where": true, "how": true, "what": true,
		"which": true, "who": true, "whom": true, "this": true, "that": true, "these": true,
		"those": true, "it": true, "its": true, "we": true, "our": true, "they": true,
		"their": true, "them": true, "he": true, "she": true, "his": true, "her": true,
		"my": true, "your": true, "me": true, "us": true,
		"o": true, "os": true, "as": true, "um": true, "uma": true,
		"de": true, "da": true, "dos": true, "das": true, "em": true,
		"na": true, "nos": true, "nas": true, "por": true, "para": true,
		"com": true, "sem": true, "que": true, "se": true, "ou": true, "e": true,
		"mas": true, "até": true, "desde": true, "entre": true, "sobre": true,
	}
	return common[strings.ToLower(word)]
}

// Name returns the verifier identifier.
func (v *GroundingValidator) Name() string { return "grounding" }

// Verify implements arandu.Verifier by converting missing/forbidden/fabricated checks into Violations.
func (v *GroundingValidator) Verify(_ context.Context, output string, _ map[string]any) ([]arandu.Violation, error) {
	res := v.Validate(output)
	if res.Valid {
		return nil, nil
	}
	var out []arandu.Violation
	for _, f := range res.MissingFacts {
		out = append(out, arandu.Violation{Code: "grounding.missing_fact", Message: "missing required fact: " + f})
	}
	for _, f := range res.ForbiddenFound {
		out = append(out, arandu.Violation{Code: "grounding.forbidden", Message: "forbidden term found: " + f})
	}
	for _, f := range res.Fabricated {
		out = append(out, arandu.Violation{Code: "grounding.fabricated", Message: "ungrounded term: " + f})
	}
	return out, nil
}

var _ arandu.Verifier = (*GroundingValidator)(nil)
