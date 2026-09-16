package compliance

import "strings"

// ImmutableFact declares a fact that must appear in LLM output.
// Modeled after ApplyPilot's resume_facts (preserved_companies, preserved_school, etc.)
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
			index[strings.ToLower(v)] = true
			// Index the individual words of multi-word values too, so that
			// fabrication checks (which tokenize output into words) don't
			// flag words that are part of a declared fact.
			for _, word := range extractWords(v) {
				index[strings.ToLower(word)] = true
			}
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
		for _, word := range words {
			if !v.factIndex[strings.ToLower(word)] && !isCommonWord(word) {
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
		return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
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
