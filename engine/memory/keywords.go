/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import (
	"sort"
	"strings"
	"unicode"
)

// ExtractKeywords extracts up to top-6 keywords from text.
// Filters: min 5 chars, no numbers, no URLs (http/www prefix), no @mentions.
func ExtractKeywords(text string) []string {
	if text == "" {
		return nil
	}

	words := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})

	freq := make(map[string]int)
	for _, w := range words {
		lower := strings.ToLower(w)
		if len(lower) < 5 {
			continue
		}
		if hasNumber(lower) {
			continue
		}
		if strings.HasPrefix(lower, "http") || strings.HasPrefix(lower, "www") {
			continue
		}
		if strings.HasPrefix(lower, "@") {
			continue
		}
		freq[lower]++
	}

	type kv struct {
		Key   string
		Count int
	}
	var sorted []kv
	for k, v := range freq {
		sorted = append(sorted, kv{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Count != sorted[j].Count {
			return sorted[i].Count > sorted[j].Count
		}
		return sorted[i].Key < sorted[j].Key
	})

	var result []string
	for _, kv := range sorted {
		if len(result) >= 6 {
			break
		}
		result = append(result, kv.Key)
	}
	return result
}

func hasNumber(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
