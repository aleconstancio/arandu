package maat

import (
	"strings"

	"github.com/pkoukk/tiktoken-go"
)

// SimpleTokenCounter estimates tokens using a word-count heuristic.
// This is intentionally rough (~1.3 tokens per word for English/Portuguese).
// Kept as a robust fallback.
type SimpleTokenCounter struct {
	// Ratio is the average tokens-per-word. Default 1.3 (reasonable for
	// English and Portuguese text with typical legal vocabulary).
	Ratio float64
}

func (c *SimpleTokenCounter) Count(text string) int {
	ratio := c.Ratio
	if ratio <= 0 {
		ratio = 1.3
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

func (t *TiktokenCounter) Count(text string) int {
	return len(t.enc.Encode(text, nil, nil))
}
