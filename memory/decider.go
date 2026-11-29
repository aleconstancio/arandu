package memory

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode"
)

// HeuristicDecider provides a zero-network, deterministic EpistemicDecider for
// offline mode, low-cost pre-filtering, and deterministic unit tests.
type HeuristicDecider struct{}

// Entails checks lexical containment and polarity parity between quote and claim.
func (HeuristicDecider) Entails(_ context.Context, quote, claim string) (float64, error) {
	qTokens := contentTokens(quote)
	cTokens := contentTokens(claim)
	if len(cTokens) == 0 || len(qTokens) == 0 {
		return 0, nil
	}
	if hasNegation(quote) != hasNegation(claim) {
		return 0.1, nil
	}
	qSet := make(map[string]bool, len(qTokens))
	for _, t := range qTokens {
		qSet[t] = true
	}
	hits := 0
	for _, t := range cTokens {
		if qSet[t] {
			hits++
		}
	}
	return float64(hits) / float64(len(cTokens)), nil
}

// Contradicts checks for polarity inversion or mutually exclusive numeric/token divergence.
func (HeuristicDecider) Contradicts(_ context.Context, existing, incoming string) (ContradictionVerdict, float64, error) {
	eNorm := canonicalText(existing)
	iNorm := canonicalText(incoming)
	if eNorm == iNorm {
		return VerdictConsistent, 1.0, nil
	}
	if hasNegation(existing) != hasNegation(incoming) {
		return VerdictContradicts, 0.9, nil
	}
	// If claims differ meaningfully on the same subject/predicate slot, treat as an update/conflict.
	return VerdictUpdates, 0.85, nil
}

var negationWords = map[string]bool{
	"not": true, "no": true, "never": true, "neither": true, "nor": true,
	"cannot": true, "can't": true, "won't": true, "don't": true, "doesn't": true,
	"didn't": true, "isn't": true, "aren't": true, "wasn't": true, "weren't": true,
	"não": true, "nao": true, "nunca": true, "jamais": true, "nem": true,
	"sem": true, "revoked": true, "revogado": true, "cancelado": true, "proibido": true,
}

func hasNegation(s string) bool {
	for _, tok := range strings.Fields(strings.ToLower(s)) {
		clean := strings.Trim(tok, ".,;:!?\"'()[]{}")
		if negationWords[clean] {
			return true
		}
	}
	return false
}

func contentTokens(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if len(f) >= 2 {
			out = append(out, f)
		}
	}
	return out
}

var (
	_ EpistemicDecider = (*FallbackDecider)(nil)
	_ EpistemicDecider = HeuristicDecider{}
)

// FallbackDecider wraps a primary semantic EpistemicDecider
// with a bounded timeout and deterministic fallback (HeuristicDecider) so transient
// outages never stall QuarantineGate writes.
type FallbackDecider struct {
	Primary  EpistemicDecider
	Fallback EpistemicDecider
	Timeout  time.Duration
	Logger   *slog.Logger
}

// NewResilientDecider wraps primary with HeuristicDecider fallback,
// or returns HeuristicDecider directly when primary is nil.
func NewResilientDecider(primary EpistemicDecider, logger *slog.Logger) EpistemicDecider {
	if primary == nil {
		return HeuristicDecider{}
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &FallbackDecider{
		Primary:  primary,
		Fallback: HeuristicDecider{},
		Timeout:  4 * time.Second,
		Logger:   logger,
	}
}

func (f *FallbackDecider) fallback() EpistemicDecider {
	if f.Fallback != nil {
		return f.Fallback
	}
	return HeuristicDecider{}
}

func (f *FallbackDecider) log() *slog.Logger {
	if f.Logger != nil {
		return f.Logger
	}
	return slog.Default()
}

// Entails queries Primary with a bounded timeout and falls back on error.
func (f *FallbackDecider) Entails(ctx context.Context, quote, claim string) (float64, error) {
	if f.Primary == nil {
		return f.fallback().Entails(ctx, quote, claim)
	}
	tctx, cancel := f.withTimeout(ctx)
	defer cancel()
	score, err := f.Primary.Entails(tctx, quote, claim)
	if err == nil {
		return score, nil
	}
	f.log().Warn("epistemic decider entailment fallback", "error", err)
	return f.fallback().Entails(ctx, quote, claim)
}

// Contradicts queries Primary with a bounded timeout and falls back on error.
func (f *FallbackDecider) Contradicts(ctx context.Context, existing, incoming string) (ContradictionVerdict, float64, error) {
	if f.Primary == nil {
		return f.fallback().Contradicts(ctx, existing, incoming)
	}
	tctx, cancel := f.withTimeout(ctx)
	defer cancel()
	verdict, conf, err := f.Primary.Contradicts(tctx, existing, incoming)
	if err == nil {
		return verdict, conf, nil
	}
	f.log().Warn("epistemic decider contradiction fallback", "error", err)
	return f.fallback().Contradicts(ctx, existing, incoming)
}

func (f *FallbackDecider) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	timeout := f.Timeout
	if timeout <= 0 {
		timeout = 4 * time.Second
	}
	return context.WithTimeout(ctx, timeout)
}
