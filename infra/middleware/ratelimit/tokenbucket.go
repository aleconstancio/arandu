package ratelimit

import (
	"net/http"
	"sync"
	"time"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

// TokenBucketLimiter limits request rates per-key using a token bucket.
type TokenBucketLimiter struct {
	mu       sync.Mutex
	rate     float64 // tokens per second
	capacity int     // max burst
	entries  map[string]*tokenBucketEntry
}

type tokenBucketEntry struct {
	tokens float64
	last   time.Time
}

// NewTokenBucketLimiter creates a token bucket rate limiter.
// rate is tokens per second, capacity is the max burst size.
func NewTokenBucketLimiter(rate float64, capacity int) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		rate:     rate,
		capacity: capacity,
		entries:  make(map[string]*tokenBucketEntry),
	}
}

// Allow returns true if the key is within its rate limit.
func (tb *TokenBucketLimiter) Allow(key string) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	e, exists := tb.entries[key]
	if !exists {
		tb.entries[key] = &tokenBucketEntry{tokens: float64(tb.capacity) - 1, last: now}
		return true
	}

	elapsed := now.Sub(e.last).Seconds()
	e.last = now
	e.tokens += elapsed * tb.rate
	if e.tokens > float64(tb.capacity) {
		e.tokens = float64(tb.capacity)
	}

	if e.tokens >= 1 {
		e.tokens--
		return true
	}
	return false
}

// CleanupExpired removes entries that haven't been accessed for the given duration.
func (tb *TokenBucketLimiter) CleanupExpired(maxAge time.Duration) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	cutoff := time.Now().Add(-maxAge)
	for key, entry := range tb.entries {
		if entry.last.Before(cutoff) {
			delete(tb.entries, key)
		}
	}
}

// Middleware returns HTTP middleware that rate-limits by client IP.
func (tb *TokenBucketLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := readClientIP(r)
		if !tb.Allow(ip) {
			w.Header().Set("Retry-After", "1")
			httperror.SendError(w, "RATE_LIMITED", "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
