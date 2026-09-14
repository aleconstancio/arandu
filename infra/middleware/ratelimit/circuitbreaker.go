package ratelimit

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

// ErrCircuitOpen is returned when the circuit breaker is open.
var ErrCircuitOpen = errors.New("circuit breaker is open")

// CBState represents the circuit breaker state.
type CBState int

const (
	CBStateClosed   CBState = iota
	CBStateOpen
	CBStateHalfOpen
)

// CircuitBreaker implements the circuit breaker pattern.
type CircuitBreaker struct {
	mu               sync.Mutex
	state            CBState
	failCount        int
	threshold        int
	cooldown         time.Duration
	lastFailure      time.Time
	halfOpenInFlight atomic.Int32
}

// NewCircuitBreaker creates a circuit breaker that opens after threshold
// failures and resets after cooldown.
func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:     CBStateClosed,
		threshold: threshold,
		cooldown:  cooldown,
	}
}

// State returns the current state.
func (cb *CircuitBreaker) State() CBState {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// Execute runs fn if the circuit is closed or half-open.
// Returns ErrCircuitOpen if the circuit is open.
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	cb.mu.Lock()

	switch cb.state {
	case CBStateOpen:
		if time.Since(cb.lastFailure) >= cb.cooldown {
			cb.state = CBStateHalfOpen
		} else {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
	case CBStateHalfOpen:
		if cb.halfOpenInFlight.Load() > 0 {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.halfOpenInFlight.Add(1)
	}

	wasHalfOpen := cb.state == CBStateHalfOpen
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if wasHalfOpen {
		cb.halfOpenInFlight.Add(-1)
		if err != nil {
			cb.state = CBStateOpen
			cb.lastFailure = time.Now()
			cb.failCount = cb.threshold
		} else {
			cb.state = CBStateClosed
			cb.failCount = 0
		}
	} else if cb.state == CBStateClosed {
		if err != nil {
			cb.failCount++
			if cb.failCount >= cb.threshold {
				cb.state = CBStateOpen
				cb.lastFailure = time.Now()
			}
		} else {
			cb.failCount = 0
		}
	}

	return err
}

// Reset resets the circuit breaker to closed state.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = CBStateClosed
	cb.failCount = 0
	cb.halfOpenInFlight.Store(0)
}

// Middleware returns HTTP middleware that rejects requests when the circuit is open.
func (cb *CircuitBreaker) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cb.State() == CBStateOpen {
			w.Header().Set("Retry-After", "30")
			httperror.SendError(w, "CIRCUIT_OPEN", "Service temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}
