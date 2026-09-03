package prompt

import (
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/tokenizer"
)

// Re-export tokenizer types for backward compatibility.
type TokenCounter = tokenizer.TokenCounter
type SimpleTokenCounter = tokenizer.SimpleTokenCounter
type TiktokenCounter = tokenizer.TiktokenCounter
type CachedTokenCounter = tokenizer.CachedTokenCounter

const DefaultTokenRatio = tokenizer.DefaultTokenRatio

var NewTiktokenCounter = tokenizer.NewTiktokenCounter
var NewCachedTokenCounter = tokenizer.NewCachedTokenCounter
