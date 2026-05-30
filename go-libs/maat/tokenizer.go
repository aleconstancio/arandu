package maat

import (
	"strings"

	"github.com/pkoukk/tiktoken-go"
)

// DefaultTokenRatio is the default tokens-per-word ratio for heuristic counting.
const DefaultTokenRatio = 1.3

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
