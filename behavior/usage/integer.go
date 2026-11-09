package usage

import (
	"math"
	"math/bits"
)

// addInt64 returns a+b and reports overflow instead of wrapping.
func addInt64(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, ErrOverflow
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, ErrOverflow
	}
	return a + b, nil
}

// mulDivRound computes round(a*b/denominator) for non-negative inputs using a
// 128-bit intermediate. It reports overflow instead of wrapping.
func mulDivRound(a, b, denominator int64) (int64, error) {
	if a < 0 || b < 0 || denominator <= 0 {
		return 0, ErrOverflow
	}
	if a == 0 || b == 0 {
		return 0, nil
	}

	high, low := bits.Mul64(uint64(a), uint64(b))
	if high >= uint64(denominator) {
		return 0, ErrOverflow
	}

	half := uint64(denominator) / 2
	var carry uint64
	low, carry = bits.Add64(low, half, 0)
	high += carry
	if high >= uint64(denominator) {
		return 0, ErrOverflow
	}

	quotient, _ := bits.Div64(high, low, uint64(denominator))
	if quotient > math.MaxInt64 {
		return 0, ErrOverflow
	}
	return int64(quotient), nil
}
