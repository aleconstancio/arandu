// Package tiktoken adapts pkoukk/tiktoken-go to prompt.Tokenizer as an isolated leaf dependency.
package tiktoken

import (
	"fmt"

	tik "github.com/pkoukk/tiktoken-go"

	"github.com/aleconstancio/arandu/prompt"
)

// Counter implements prompt.Tokenizer using BPE encoding.
type Counter struct {
	bpe *tik.Tiktoken
}

var _ prompt.Tokenizer = (*Counter)(nil)

// New creates a tiktoken Counter for the given encoding (e.g. "cl100k_base", "o200k_base").
func New(encoding string) (*Counter, error) {
	if encoding == "" {
		encoding = "cl100k_base"
	}
	bpe, err := tik.GetEncoding(encoding)
	if err != nil {
		return nil, fmt.Errorf("tiktoken: %w", err)
	}
	return &Counter{bpe: bpe}, nil
}

// Count returns the exact BPE token count for text.
func (c *Counter) Count(text string) int {
	return len(c.bpe.Encode(text, nil, nil))
}
