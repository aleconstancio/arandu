// Package tokenizer provides token counting implementations for prompt budgeting.
package tokenizer

import (
	"strings"
	"sync"

	"github.com/pkoukk/tiktoken-go"
)

// DefaultTokenRatio is the default tokens-per-word ratio for heuristic counting.
const DefaultTokenRatio = 1.3

// TokenCounter counts tokens in a string for a given model.
type TokenCounter interface {
	Count(text string) int
}

// SimpleTokenCounter estimates tokens using a word-count heuristic.
// This is intentionally rough (~1.3 tokens per word for English/Portuguese).
// Kept as a robust fallback.
type SimpleTokenCounter struct {
	// Ratio is the average tokens-per-word. Default DefaultTokenRatio (reasonable for
	// English and Portuguese text with typical legal vocabulary).
	Ratio float64
}

// Count estimates tokens using a word-count heuristic (~DefaultTokenRatio tokens per word by default).
// Satisfies the TokenCounter interface.
func (c *SimpleTokenCounter) Count(text string) int {
	ratio := c.Ratio
	if ratio <= 0 {
		ratio = DefaultTokenRatio
	}
	words := len(strings.Fields(text))
	return int(float64(words) * ratio)
}

// TiktokenCounter counts tokens accurately using OpenAI's tiktoken library.
type TiktokenCounter struct {
	enc *tiktoken.Tiktoken
}

// NewTiktokenCounter creates an accurate token counter for the specified model.
func NewTiktokenCounter(model string) (*TiktokenCounter, error) {
	enc, err := tiktoken.EncodingForModel(model)
	if err != nil {
		return nil, err
	}
	return &TiktokenCounter{enc: enc}, nil
}

// Count returns the exact token count for the given text using OpenAI's tiktoken encoding.
// Satisfies the TokenCounter interface.
func (t *TiktokenCounter) Count(text string) int {
	return len(t.enc.Encode(text, nil, nil))
}

// CachedTokenCounter wraps a TokenCounter with an in-memory cache.
type CachedTokenCounter struct {
	inner TokenCounter
	mu    sync.RWMutex
	cache map[string]int
}

// NewCachedTokenCounter creates a cached wrapper around the given counter.
func NewCachedTokenCounter(inner TokenCounter) *CachedTokenCounter {
	return &CachedTokenCounter{
		inner: inner,
		cache: make(map[string]int),
	}
}

// Count returns the cached token count, computing and storing it on cache miss.
func (c *CachedTokenCounter) Count(text string) int {
	c.mu.RLock()
	if v, ok := c.cache[text]; ok {
		c.mu.RUnlock()
		return v
	}
	c.mu.RUnlock()

	v := c.inner.Count(text)

	c.mu.Lock()
	c.cache[text] = v
	c.mu.Unlock()
	return v
}

// Compile-time interface compliance check.
var _ TokenCounter = (*SimpleTokenCounter)(nil)
var _ TokenCounter = (*TiktokenCounter)(nil)
var _ TokenCounter = (*CachedTokenCounter)(nil)
