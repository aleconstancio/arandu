package usage

import (
	"fmt"
	"math"
)

const (
	// MicroCentsPerCent is the number of micro-cents in one cent.
	MicroCentsPerCent int64 = 1_000_000
	// MicroCentsPerUSD is the number of micro-cents in one US dollar.
	MicroCentsPerUSD int64 = 100 * MicroCentsPerCent
	// TokensPerMillion is the token denominator used by ModelRate.
	TokensPerMillion int64 = 1_000_000

	// maxInt64Exclusive is 2^63 as a float64, the first value that does not fit
	// in an int64. float64(math.MaxInt64) rounds to the same value.
	maxInt64Exclusive = 9223372036854775808.0
)

// USDPerMillion holds provider-reported prices in US dollars per million
// tokens. It is the only float-based type in the package: convert it once at
// the provider boundary with NewModelRate, then work with integer micro-cents.
type USDPerMillion struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	Reasoning  float64 `json:"reasoning,omitempty"`
	CacheRead  float64 `json:"cache_read,omitempty"`
	CacheWrite float64 `json:"cache_write,omitempty"`
}

// ModelRate is the integer price of one model. Prices are micro-cents per
// million tokens, so a call costs tokens * price / 1,000,000 micro-cents.
//
// An empty Provider makes the rate a wildcard for that model. A provider-
// specific rate always wins over the wildcard.
type ModelRate struct {
	Provider                       string `json:"provider,omitempty"`
	Model                          string `json:"model"`
	InputMicroCentsPerMillion      int64  `json:"input_micro_cents_per_million"`
	OutputMicroCentsPerMillion     int64  `json:"output_micro_cents_per_million"`
	ReasoningMicroCentsPerMillion  int64  `json:"reasoning_micro_cents_per_million,omitempty"`
	CacheReadMicroCentsPerMillion  int64  `json:"cache_read_micro_cents_per_million,omitempty"`
	CacheWriteMicroCentsPerMillion int64  `json:"cache_write_micro_cents_per_million,omitempty"`
}

// NewModelRate converts provider-reported USD prices into integer micro-cents.
// It is the boundary where float prices enter the system; the returned rate and
// all subsequent arithmetic are integer-only.
func NewModelRate(provider, model string, prices USDPerMillion) (ModelRate, error) {
	input, err := MicroCentsFromUSD(prices.Input)
	if err != nil {
		return ModelRate{}, fmt.Errorf("%w: input price: %w", ErrInvalidRate, err)
	}
	output, err := MicroCentsFromUSD(prices.Output)
	if err != nil {
		return ModelRate{}, fmt.Errorf("%w: output price: %w", ErrInvalidRate, err)
	}
	reasoning, err := MicroCentsFromUSD(prices.Reasoning)
	if err != nil {
		return ModelRate{}, fmt.Errorf("%w: reasoning price: %w", ErrInvalidRate, err)
	}
	cacheRead, err := MicroCentsFromUSD(prices.CacheRead)
	if err != nil {
		return ModelRate{}, fmt.Errorf("%w: cache read price: %w", ErrInvalidRate, err)
	}
	cacheWrite, err := MicroCentsFromUSD(prices.CacheWrite)
	if err != nil {
		return ModelRate{}, fmt.Errorf("%w: cache write price: %w", ErrInvalidRate, err)
	}

	rate := ModelRate{
		Provider:                       provider,
		Model:                          model,
		InputMicroCentsPerMillion:      input,
		OutputMicroCentsPerMillion:     output,
		ReasoningMicroCentsPerMillion:  reasoning,
		CacheReadMicroCentsPerMillion:  cacheRead,
		CacheWriteMicroCentsPerMillion: cacheWrite,
	}
	if err := rate.Validate(); err != nil {
		return ModelRate{}, err
	}
	return rate, nil
}

// MicroCentsFromUSD converts a provider-reported USD amount into integer
// micro-cents, rounded to the nearest micro-cent. It rejects negative, NaN,
// infinite and overflowing amounts. This is a boundary helper; aggregation
// never handles floats.
func MicroCentsFromUSD(usd float64) (int64, error) {
	if math.IsNaN(usd) || math.IsInf(usd, 0) {
		return 0, fmt.Errorf("%w: %v", ErrInvalidAmount, usd)
	}
	if usd < 0 {
		return 0, fmt.Errorf("%w: negative amount", ErrInvalidAmount)
	}
	if usd == 0 {
		return 0, nil
	}
	if usd > maxInt64Exclusive/float64(MicroCentsPerUSD) {
		return 0, fmt.Errorf("%w: USD amount %v", ErrOverflow, usd)
	}

	scaled := math.Round(usd * float64(MicroCentsPerUSD))
	if scaled >= maxInt64Exclusive {
		return 0, fmt.Errorf("%w: USD amount %v", ErrOverflow, usd)
	}
	return int64(scaled), nil
}

// SetReportedCostUSD converts a provider-reported USD cost at the boundary and
// marks the record as already priced.
func (r *UsageRecord) SetReportedCostUSD(usd float64) error {
	cost, err := MicroCentsFromUSD(usd)
	if err != nil {
		return err
	}
	r.CostMicroCents = cost
	r.CostReported = true
	return nil
}

// Validate reports whether the rate has a model and non-negative integer
// prices.
func (r *ModelRate) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: rate is required", ErrInvalidRate)
	}
	if err := validateIdentifier("provider", r.Provider, false); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRate, err)
	}
	if err := validateIdentifier("model", r.Model, true); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRate, err)
	}
	prices := []struct {
		name  string
		value int64
	}{
		{"input", r.InputMicroCentsPerMillion},
		{"output", r.OutputMicroCentsPerMillion},
		{"reasoning", r.ReasoningMicroCentsPerMillion},
		{"cache read", r.CacheReadMicroCentsPerMillion},
		{"cache write", r.CacheWriteMicroCentsPerMillion},
	}
	for _, price := range prices {
		if price.value < 0 {
			return fmt.Errorf("%w: negative %s price", ErrInvalidRate, price.name)
		}
	}
	return nil
}

// Cost prices one token report. Every bucket is priced independently and each
// component is rounded to the nearest micro-cent; a zero rate is a free bucket.
// Cost returns ErrOverflow when a product or the sum exceeds int64.
func (r *ModelRate) Cost(tokens Tokens) (int64, error) {
	if err := r.Validate(); err != nil {
		return 0, err
	}
	if err := tokens.Validate(); err != nil {
		return 0, err
	}

	components := []struct {
		name   string
		tokens int64
		rate   int64
	}{
		{"input", tokens.InputTokens, r.InputMicroCentsPerMillion},
		{"output", tokens.OutputTokens, r.OutputMicroCentsPerMillion},
		{"reasoning", tokens.ReasoningTokens, r.ReasoningMicroCentsPerMillion},
		{"cache read", tokens.CacheReadTokens, r.CacheReadMicroCentsPerMillion},
		{"cache write", tokens.CacheWriteTokens, r.CacheWriteMicroCentsPerMillion},
	}

	var total int64
	for _, component := range components {
		cost, err := mulDivRound(component.tokens, component.rate, TokensPerMillion)
		if err != nil {
			return 0, fmt.Errorf("%w: %s cost", ErrOverflow, component.name)
		}
		total, err = addInt64(total, cost)
		if err != nil {
			return 0, fmt.Errorf("%w: total cost", ErrOverflow)
		}
	}
	return total, nil
}
