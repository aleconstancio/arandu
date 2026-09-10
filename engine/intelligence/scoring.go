/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import "strings"

// ScoringStrategy controls how categories are scored against content.
type ScoringStrategy interface {
	// Score returns the score for a category given content and its weighted keywords.
	Score(category Category, content string, keywords weightedKeywords) float64
}

// DefaultScoring implements weighted keyword + Levenshtein fuzzy matching.
// Primary keywords receive weight 5; secondary keywords receive weight 1.
// Fuzzy matching is applied when exact substring match fails.
type DefaultScoring struct {
	// FuzzyThreshold is the maximum Levenshtein distance for a fuzzy match.
	// If 0, defaults to 1 for keywords <8 chars and 2 for >=8 chars.
	FuzzyThreshold int
}

// Score replicates the original classification scoring logic.
func (ds *DefaultScoring) Score(category Category, content string, keywords weightedKeywords) float64 {
	c := strings.ToLower(content)
	tokens := Tokenize(c)
	total := 0.0

	for _, kw := range keywords.Primary {
		if strings.Contains(c, kw) {
			total += 5
			continue
		}
		if len(kw) >= 4 && !strings.Contains(kw, " ") {
			for _, token := range tokens {
				if ds.fuzzyMatch(token, kw) {
					total += 5
					break
				}
			}
		}
	}

	for _, kw := range keywords.Secondary {
		if strings.Contains(c, kw) {
			total += 1
			continue
		}
		if len(kw) >= 4 && !strings.Contains(kw, " ") {
			for _, token := range tokens {
				if ds.fuzzyMatch(token, kw) {
					total += 1
					break
				}
			}
		}
	}

	return total
}

func (ds *DefaultScoring) fuzzyMatch(token, kw string) bool {
	tLen := len(token)
	kwLen := len(kw)

	diff := tLen - kwLen
	if diff < 0 {
		diff = -diff
	}
	if diff > 3 {
		return false
	}

	if tLen < 4 || kwLen < 4 {
		return false
	}

	if stopwords[token] {
		return false
	}

	dist := LevenshteinDistance(token, kw)
	threshold := 1
	if ds.FuzzyThreshold > 0 {
		threshold = ds.FuzzyThreshold
	} else if kwLen >= 8 {
		threshold = 2
	}

	return dist <= threshold
}
