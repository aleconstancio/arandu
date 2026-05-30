package maat

import (
	"testing"
)

func TestSimpleTokenCounterDefaultRatio(t *testing.T) {
	c := &SimpleTokenCounter{}
	tests := []struct {
		name     string
		text     string
		min, max int
	}{
		{"empty", "", 0, 0},
		{"single word", "hello", 1, 2},
		{"two words", "hello world", 2, 3},
		{"five words", "the quick brown fox jumps", 6, 7},
		{"unicode", "olá mundo como vai", 4, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count := c.Count(tt.text)
			if count < tt.min || count > tt.max {
				t.Errorf("Count(%q) = %d, expected between %d and %d", tt.text, count, tt.min, tt.max)
			}
		})
	}
}

func TestSimpleTokenCounterCustomRatio(t *testing.T) {
	c := &SimpleTokenCounter{Ratio: 2.0}
	// 5 words × 2.0 = 10
	if count := c.Count("one two three four five"); count != 10 {
		t.Errorf("Count with ratio 2.0 = %d, want 10", count)
	}
}

func TestSimpleTokenCounterZeroRatioUsesDefault(t *testing.T) {
	c := &SimpleTokenCounter{Ratio: 0}
	count := c.Count("hello world")
	if count < 1 || count > 5 {
		t.Errorf("Count with zero ratio = %d, expected between 1 and 5", count)
	}
}

func TestSimpleTokenCounterNegativeRatioUsesDefault(t *testing.T) {
	c := &SimpleTokenCounter{Ratio: -1}
	count := c.Count("hello world")
	if count < 1 || count > 5 {
		t.Errorf("Count with negative ratio = %d, expected between 1 and 5", count)
	}
}

func TestSimpleTokenCounterLongText(t *testing.T) {
	c := &SimpleTokenCounter{}
	// 17 words × 1.3 = 22.1 → 22
	text := "this is a longer text with several words that should produce a reasonable token count estimate indeed"
	count := c.Count(text)
	if count != 22 {
		t.Errorf("Count(long text) = %d, want 22 (17 words × 1.3)", count)
	}
}

func TestSimpleTokenCounterMultiLine(t *testing.T) {
	c := &SimpleTokenCounter{}
	text := "line one\nline two\nline three"
	count := c.Count(text)
	// 6 words × 1.3 = 7.8 → 7
	if count != 7 {
		t.Errorf("Count(multi-line) = %d, want 7", count)
	}
}

func TestTiktokenCounterGPT4o(t *testing.T) {
	c, err := NewTiktokenCounter("gpt-4o")
	if err != nil {
		t.Skipf("tiktoken encoding not available: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil counter")
	}
	count := c.Count("hello world")
	if count <= 0 {
		t.Errorf("expected positive token count, got %d", count)
	}
}

func TestTiktokenCounterInvalidModel(t *testing.T) {
	_, err := NewTiktokenCounter("nonexistent-model-12345")
	if err == nil {
		t.Fatal("expected error for invalid model")
	}
}

func TestTiktokenCounterEmpty(t *testing.T) {
	c, err := NewTiktokenCounter("gpt-4o")
	if err != nil {
		t.Skipf("tiktoken encoding not available: %v", err)
	}
	count := c.Count("")
	if count != 0 {
		t.Errorf("expected 0 tokens for empty, got %d", count)
	}
}

func TestTiktokenCounterPortuguese(t *testing.T) {
	c, err := NewTiktokenCounter("gpt-4o")
	if err != nil {
		t.Skipf("tiktoken encoding not available: %v", err)
	}
	count := c.Count("O réu foi condenado com base no artigo 5 da Constituição Federal")
	if count <= 0 {
		t.Errorf("expected positive token count for Portuguese, got %d", count)
	}
}

func TestTiktokenCounterClaude3(t *testing.T) {
	c, err := NewTiktokenCounter("cl100k_base")
	if err != nil {
		t.Skipf("tiktoken encoding not available: %v", err)
	}
	count := c.Count("hello world")
	if count <= 0 {
		t.Errorf("expected positive token count, got %d", count)
	}
}
