package tokenizer

import (
	"testing"
)

func TestSimpleTokenCounter(t *testing.T) {
	c := &SimpleTokenCounter{}

	t.Run("empty string", func(t *testing.T) {
		if c.Count("") != 0 {
			t.Error("expected 0 for empty string")
		}
	})

	t.Run("single word", func(t *testing.T) {
		count := c.Count("hello")
		if count < 1 {
			t.Errorf("expected >= 1, got %d", count)
		}
	})

	t.Run("multiple words", func(t *testing.T) {
		count := c.Count("hello world this is a test")
		if count == 0 {
			t.Error("expected non-zero count")
		}
	})

	t.Run("custom ratio", func(t *testing.T) {
		c := &SimpleTokenCounter{Ratio: 2.0}
		count := c.Count("one two three")
		if count != 6 {
			t.Errorf("expected 6 (3 words * 2.0), got %d", count)
		}
	})

	t.Run("zero ratio uses default", func(t *testing.T) {
		c := &SimpleTokenCounter{Ratio: 0}
		count := c.Count("hello world")
		if count == 0 {
			t.Error("expected non-zero count with default ratio fallback")
		}
	})
}

func TestCachedTokenCounter(t *testing.T) {
	inner := &SimpleTokenCounter{}
	cached := NewCachedTokenCounter(inner)

	text := "hello world"

	// First call computes
	count1 := cached.Count(text)
	// Second call uses cache
	count2 := cached.Count(text)

	if count1 != count2 {
		t.Errorf("expected same count, got %d and %d", count1, count2)
	}

	// Different text with different word count should compute separately
	count3 := cached.Count("one two three four five")
	if count3 == count1 {
		t.Errorf("expected different count for different text, both got %d", count1)
	}
}

func TestInterfaceCompliance(t *testing.T) {
	// Compile-time checks are in the source, runtime check here too
	var _ TokenCounter = &SimpleTokenCounter{}
	var _ TokenCounter = &CachedTokenCounter{}
}
