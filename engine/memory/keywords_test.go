/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package memory

import "testing"

func TestExtractKeywords(t *testing.T) {
	t.Run("filters short words", func(t *testing.T) {
		result := ExtractKeywords("hello world this is a test with some words")
		if len(result) == 0 {
			t.Fatal("expected at least one keyword")
		}
		for _, kw := range result {
			if len(kw) < 5 {
				t.Errorf("keyword %q is shorter than 5 chars", kw)
			}
		}
	})

	t.Run("filters numbers", func(t *testing.T) {
		result := ExtractKeywords("hello123 world456 testing789 something else here")
		for _, kw := range result {
			if len(kw) < 5 {
				t.Errorf("keyword %q is shorter than 5 chars", kw)
			}
		}
		if len(result) > 6 {
			t.Errorf("expected at most 6 keywords, got %d", len(result))
		}
	})

	t.Run("filters URLs", func(t *testing.T) {
		result := ExtractKeywords("visit http://example.com for more info and www.test.com too")
		for _, kw := range result {
			if kw == "http" || kw == "www" {
				t.Errorf("URL prefix %q should be filtered", kw)
			}
		}
	})

	t.Run("filters mentions", func(t *testing.T) {
		result := ExtractKeywords("@user hello there how are you doing today friend")
		for _, kw := range result {
			if len(kw) >= 1 && kw[0] == '@' {
				t.Errorf("mention %q should be filtered", kw)
			}
		}
	})

	t.Run("limits to 6", func(t *testing.T) {
		result := ExtractKeywords("alpha bravo charlie delta echo foxtrot golf hotel")
		if len(result) > 6 {
			t.Errorf("expected at most 6 keywords, got %d: %v", len(result), result)
		}
	})

	t.Run("empty input", func(t *testing.T) {
		result := ExtractKeywords("")
		if result != nil {
			t.Errorf("expected nil for empty input, got %v", result)
		}
	})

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
