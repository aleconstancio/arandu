package usage

import (
	"errors"
	"math"
	"testing"
)

func TestNewModelRateFromUSD(t *testing.T) {
	rate, err := NewModelRate("openrouter", "alpha", USDPerMillion{
		Input:      3.00,
		Output:     15.00,
		Reasoning:  15.00,
		CacheRead:  0.30,
		CacheWrite: 3.75,
	})
	if err != nil {
		t.Fatalf("NewModelRate: %v", err)
	}

	prices := []struct {
		name string
		got  int64
		want int64
	}{
		{"input", rate.InputMicroCentsPerMillion, 300_000_000},
		{"output", rate.OutputMicroCentsPerMillion, 1_500_000_000},
		{"reasoning", rate.ReasoningMicroCentsPerMillion, 1_500_000_000},
		{"cache read", rate.CacheReadMicroCentsPerMillion, 30_000_000},
		{"cache write", rate.CacheWriteMicroCentsPerMillion, 375_000_000},
	}
	for _, price := range prices {
		if price.got != price.want {
			t.Errorf("%s = %d micro-cents, want %d", price.name, price.got, price.want)
		}
	}

	cost, err := rate.Cost(Tokens{
		InputTokens:      1_000_000,
		OutputTokens:     200_000,
		ReasoningTokens:  100_000,
		CacheReadTokens:  1_000_000,
		CacheWriteTokens: 400_000,
	})
	if err != nil {
		t.Fatalf("Cost: %v", err)
	}
	const wantCost int64 = 930_000_000
	if cost != wantCost {
		t.Errorf("cost = %d micro-cents, want %d", cost, wantCost)
	}
}

func TestMicroCentsFromUSD(t *testing.T) {
	tests := []struct {
		name string
		usd  float64
		want int64
	}{
		{"zero", 0, 0},
		{"one dollar", 1, 100_000_000},
		{"cents", 1.25, 125_000_000},
		{"micro cent", 0.000001, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MicroCentsFromUSD(tt.usd)
			if err != nil {
				t.Fatalf("MicroCentsFromUSD: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}

	for _, usd := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64} {
		if _, err := MicroCentsFromUSD(usd); !errors.Is(err, ErrInvalidAmount) && !errors.Is(err, ErrOverflow) {
			t.Errorf("MicroCentsFromUSD(%v) error = %v, want ErrInvalidAmount or ErrOverflow", usd, err)
		}
	}
}

func TestSetReportedCostUSD(t *testing.T) {
	record := UsageRecord{}
	if err := record.SetReportedCostUSD(0.25); err != nil {
		t.Fatalf("SetReportedCostUSD: %v", err)
	}
	if record.CostMicroCents != 25_000_000 || !record.CostReported {
		t.Errorf("record cost = %d reported=%v, want 25000000 true", record.CostMicroCents, record.CostReported)
	}

	if err := record.SetReportedCostUSD(-1); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("negative cost error = %v, want ErrInvalidAmount", err)
	}
	if record.CostMicroCents != 25_000_000 {
		t.Errorf("failed conversion changed cost to %d", record.CostMicroCents)
	}
}

func TestModelRateCostRoundsToNearestMicroCent(t *testing.T) {
	rate, err := NewModelRate("", "rounding", USDPerMillion{Input: 0.005})
	if err != nil {
		t.Fatalf("NewModelRate: %v", err)
	}
	cost, err := rate.Cost(Tokens{InputTokens: 1})
	if err != nil {
		t.Fatalf("Cost: %v", err)
	}
	if cost != 1 {
		t.Errorf("cost = %d, want 1 micro-cent after rounding", cost)
	}
}

func TestModelRateRejectsBadPrices(t *testing.T) {
	tests := []struct {
		name  string
		rate  ModelRate
		price USDPerMillion
	}{
		{name: "missing model", rate: ModelRate{}},
		{name: "negative input", rate: ModelRate{Model: "m", InputMicroCentsPerMillion: -1}},
		{name: "negative output", rate: ModelRate{Model: "m", OutputMicroCentsPerMillion: -1}},
		{name: "negative cache read", rate: ModelRate{Model: "m", CacheReadMicroCentsPerMillion: -1}},
		{name: "negative cache write", rate: ModelRate{Model: "m", CacheWriteMicroCentsPerMillion: -1}},
		{name: "negative USD price", price: USDPerMillion{Input: -0.01}},
		{name: "NaN USD price", price: USDPerMillion{Output: math.NaN()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.price != (USDPerMillion{}) {
				if _, err := NewModelRate("", "m", tt.price); !errors.Is(err, ErrInvalidRate) {
					t.Fatalf("NewModelRate error = %v, want ErrInvalidRate", err)
				}
				return
			}
			if err := tt.rate.Validate(); !errors.Is(err, ErrInvalidRate) {
				t.Fatalf("Validate error = %v, want ErrInvalidRate", err)
			}
		})
	}
}

func TestModelRateCostOverflow(t *testing.T) {
	rate := ModelRate{
		Model:                         "overflow",
		InputMicroCentsPerMillion:     math.MaxInt64,
		OutputMicroCentsPerMillion:    math.MaxInt64,
		ReasoningMicroCentsPerMillion: math.MaxInt64,
	}
	if _, err := rate.Cost(Tokens{InputTokens: math.MaxInt64}); !errors.Is(err, ErrOverflow) {
		t.Fatalf("Cost error = %v, want ErrOverflow", err)
	}
}
