/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

import (
	"strings"
)

// Tokenize splits text into lowercase words, removing punctuation.
func Tokenize(s string) []string {
	s = strings.ToLower(s)
	// Preserve Discord custom emojis and unicode emojis
	replacer := strings.NewReplacer(
		".", " ", ",", " ", ";", " ", "!", " ", "?", " ",
		"(", " ", ")", " ", "\"", " ", "'", " ", "\n", " ", "\r", " ", "\t", " ",
	)
	s = replacer.Replace(s)

	// If it's a custom emoji, don't split by colon
	return strings.Fields(s)
}

// CollapseWhitespace removes redundant spaces and newlines.
func CollapseWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// LevenshteinDistance calculates the minimum number of edits to turn s into t.
func LevenshteinDistance(s, t string) int {
	rs, rt := []rune(s), []rune(t)
	n, m := len(rs), len(rt)
	if n == 0 {
		return m
	}
	if m == 0 {
		return n
	}

	matrix := make([][]int, n+1)
	for i := range matrix {
		matrix[i] = make([]int, m+1)
	}

	for i := 0; i <= n; i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= m; j++ {
		matrix[0][j] = j
	}

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			cost := 0
			if rs[i-1] != rt[j-1] {
				cost = 1
			}
			matrix[i][j] = min(
				matrix[i-1][j]+1,
				matrix[i][j-1]+1,
				matrix[i-1][j-1]+cost,
			)
		}
	}
	return matrix[n][m]
}

// FuzzyMatchToken is a CPU-optimized wrapper for LevenshteinDistance with length guards.
func FuzzyMatchToken(token, kw string) bool {
	tLen := len(token)
	kwLen := len(kw)

	// CPU Safeguard: if length difference is too large, it's not a fuzzy match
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
	if kwLen >= 8 {
		threshold = 2
	}

	return dist <= threshold
}

// ContainsAny returns true if the text contains any of the provided phrases.
func ContainsAny(text string, phrases []string) bool {
	for _, phrase := range phrases {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
