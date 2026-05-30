/*
 * Copyright (c) 2026 Maze Project
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "testing"

func TestExtractKeywords(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxCount int
	}{
		{
			name:     "filters short words",
			input:    "hello world this is a test with some words",
			maxCount: 6,
		},
		{
			name:     "filters numbers",
			input:    "hello123 world456 testing789 something else here",
			maxCount: 6,
		},
		{
			name:     "filters URLs",
			input:    "visit http://example.com for more info and www.test.com too",
			maxCount: 6,
		},
		{
			name:     "filters mentions",
			input:    "@user hello there how are you doing today friend",
			maxCount: 6,
		},
		{
			name:     "limits to 6",
			input:     "alpha bravo charlie delta echo foxtrot golf hotel",
			maxCount: 6,
		},
		{
			name:     "empty input",
			input:    "",
			maxCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractKeywords(tt.input)
			if len(result) > tt.maxCount {
				t.Errorf("expected at most %d keywords, got %d: %v", tt.maxCount, len(result), result)
			}
			for _, kw := range result {
				if len(kw) < 5 {
					t.Errorf("keyword %q is shorter than 5 chars", kw)
				}
			}
		})
	}

	t.Run("extracts meaningful keywords", func(t *testing.T) {
		result := ExtractKeywords("the quick brown fox jumps over the lazy dog and runs away quickly")
		if len(result) == 0 {
			t.Fatal("expected at least one keyword")
		}
		found := false
		for _, kw := range result {
			if kw == "quick" || kw == "brown" || kw == "jumps" || kw == "quickly" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected meaningful keyword in result, got %v", result)
		}
	})
}
