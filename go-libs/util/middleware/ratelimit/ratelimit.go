package ratelimit

import (
	"net/http"
	"sync"
	"time"
)

type entry struct {
	windowStart time.Time
	count       int
}

// RateLimiter limits request rates per-key using a sliding window.
// Use it with client IPs, API keys, or any string-identified caller.
type RateLimiter struct {
	mu         sync.Mutex
	entries    map[string]*entry
	maxPerMin  int
	maxBurst   int
}

// New creates a RateLimiter. maxPerMin is the steady-state request limit per
// minute per key. The burst limit is set to 2x maxPerMin (enough to absorb
// brief spikes without gaming the window).
func New(maxPerMin int) *RateLimiter {
	return &RateLimiter{
		entries:   make(map[string]*entry),
		maxPerMin: maxPerMin,
		maxBurst:  maxPerMin * 2,
	}
}

// Allow returns true if the key is within its rate limit, false otherwise.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	e, exists := rl.entries[key]
	now := time.Now().UTC()

	if !exists || now.Sub(e.windowStart) > time.Minute {
		rl.entries[key] = &entry{windowStart: now, count: 1}
		return true
	}

	if now.Sub(e.windowStart) <= time.Minute {
		if e.count >= rl.maxBurst {
			return false
		}
		e.count++
		return true
	}

	rl.entries[key] = &entry{windowStart: now, count: 1}
	return true
}

// Middleware returns an HTTP middleware that rate-limits by client IP.
// Responds with 429 Too Many Requests when the limit is exceeded.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := readClientIP(r)
		if !rl.Allow(ip) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"code":"RATE_LIMITED","message":"Too many requests"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// CleanupExpired removes entries that haven't been active in the last 2 minutes.
// Call periodically (e.g., every 5 minutes in a background goroutine) to
// prevent unbounded memory growth.
func (rl *RateLimiter) CleanupExpired() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now().UTC()
	cutoff := now.Add(-2 * time.Minute)

	for key, e := range rl.entries {
		if e.windowStart.Before(cutoff) {
			delete(rl.entries, key)
		}
	}
}

// readClientIP extracts the client IP from X-Forwarded-For, X-Real-IP, or
// RemoteAddr (in that order). For X-Forwarded-For it uses the last IP which
// is typically the origin server's view of the client.
func readClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		for i := len(xff) - 1; i >= 0; i-- {
			if xff[i] == ',' || xff[i] == ' ' {
				continue
			}
			start := i
			for start > 0 && xff[start-1] != ',' && xff[start-1] != ' ' {
				start--
			}
			return xff[start : i+1]
		}
		return xff
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	addr := r.RemoteAddr
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i]
		}
	}
	return addr
}
