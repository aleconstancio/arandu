package ratelimit

import (
	"net/http"
	"sync"
	"time"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

type entry struct {
	windowStart time.Time
	count       int
}

// RateLimiter limits request rates per-key using a sliding window.
// Use it with client IPs, API keys, or any string-identified caller.
type RateLimiter struct {
	mu              sync.Mutex
	entries         map[string]*entry
	maxPerMin       int
	maxBurst        int
	trustedProxies  map[string]bool
	trustAllProxies bool
}

// Option configures a RateLimiter.
type Option func(*RateLimiter)

// WithTrustedProxies configures specific proxy IPs whose X-Forwarded-For / X-Real-IP headers are trusted.
func WithTrustedProxies(proxies ...string) Option {
	return func(rl *RateLimiter) {
		if rl.trustedProxies == nil {
			rl.trustedProxies = make(map[string]bool)
		}
		for _, p := range proxies {
			rl.trustedProxies[p] = true
		}
	}
}

// WithTrustAllProxies enables trusting proxy headers from any upstream host.
func WithTrustAllProxies(trust bool) Option {
	return func(rl *RateLimiter) {
		rl.trustAllProxies = trust
	}
}

// New creates a RateLimiter. maxPerMin is the steady-state request limit per
// minute per key. The burst limit is set to 2x maxPerMin.
func New(maxPerMin int, opts ...Option) *RateLimiter {
	rl := &RateLimiter{
		entries:         make(map[string]*entry),
		maxPerMin:       maxPerMin,
		maxBurst:        maxPerMin * 2,
		trustedProxies:  make(map[string]bool),
		trustAllProxies: true, // default to true for backwards compatibility with reverse proxies
	}
	for _, opt := range opts {
		opt(rl)
	}
	return rl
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

	if e.count >= rl.maxBurst {
		return false
	}
	e.count++
	return true
}

// Middleware returns an HTTP middleware that rate-limits by client IP.
// Responds with 429 Too Many Requests when the limit is exceeded.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := rl.readClientIP(r)
		if !rl.Allow(ip) {
			w.Header().Set("Retry-After", "60")
			httperror.SendError(w, "RATE_LIMITED", "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// CleanupExpired removes entries that haven't been active in the last 2 minutes.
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

// readClientIP extracts the client IP from the request (trusting proxy headers by default).
func readClientIP(r *http.Request) string {
	rl := &RateLimiter{trustAllProxies: true}
	return rl.readClientIP(r)
}

// readClientIP extracts the client IP from the request.
// If trustAllProxies is false and trustedProxies is specified, proxy headers are only trusted
// when RemoteAddr matches a trusted proxy IP.
func (rl *RateLimiter) readClientIP(r *http.Request) string {
	remoteIP := extractIP(r.RemoteAddr)

	shouldTrust := rl.trustAllProxies
	if !shouldTrust && len(rl.trustedProxies) > 0 {
		shouldTrust = rl.trustedProxies[remoteIP]
	}

	if shouldTrust {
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
	}

	return remoteIP
}

func extractIP(addr string) string {
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i]
		}
	}
	return addr
}
