package resilience

import (
	"sync"
	"time"
)

type TokenBucket struct {
	mu       sync.Mutex
	key      string
	rate     float64
	capacity int
	tokens   float64
	last     time.Time
}

func NewTokenBucket(key string, rate float64, capacity int) *TokenBucket {
	return &TokenBucket{
		key:      key,
		rate:     rate,
		capacity: capacity,
		tokens:   float64(capacity),
		last:     time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {
	return tb.AllowN(1)
}

func (tb *TokenBucket) AllowN(n int) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.last).Seconds()
	tb.last = now

	tb.tokens += elapsed * tb.rate
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity)
	}

	if tb.tokens >= float64(n) {
		tb.tokens -= float64(n)
		return true
	}
	return false
}

func (tb *TokenBucket) Tokens() float64 {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.last).Seconds()
	tokens := tb.tokens + elapsed*tb.rate
	if tokens > float64(tb.capacity) {
		tokens = float64(tb.capacity)
	}
	return tokens
}

func (tb *TokenBucket) Key() string {
	return tb.key
}
