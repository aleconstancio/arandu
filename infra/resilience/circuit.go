package resilience

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

type CircuitBreaker struct {
	mu              sync.Mutex
	state           State
	failCount       int
	successCount    int
	threshold       int
	cooldown        time.Duration
	lastFailure     time.Time
	halfOpenInFlight atomic.Int32
}

func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:     StateClosed,
		threshold: threshold,
		cooldown:  cooldown,
	}
}

func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	cb.mu.Lock()

	switch cb.state {
	case StateOpen:
		if time.Since(cb.lastFailure) >= cb.cooldown {
			cb.state = StateHalfOpen
			cb.successCount = 0
		} else {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
	case StateHalfOpen:
		if cb.halfOpenInFlight.Load() > 0 {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.halfOpenInFlight.Add(1)
	case StateClosed:
		// Normal path
	}

	wasHalfOpen := cb.state == StateHalfOpen

	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if wasHalfOpen {
		cb.halfOpenInFlight.Add(-1)
		if err != nil {
			cb.state = StateOpen
			cb.lastFailure = time.Now()
			cb.failCount = cb.threshold
		} else {
			cb.state = StateClosed
			cb.failCount = 0
			cb.successCount = 0
		}
	} else if cb.state == StateClosed {
		if err != nil {
			cb.failCount++
			if cb.failCount >= cb.threshold {
				cb.state = StateOpen
				cb.lastFailure = time.Now()
			}
		} else {
			cb.failCount = 0
		}
	}

	return err
}

func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = StateClosed
	cb.failCount = 0
	cb.successCount = 0
	cb.halfOpenInFlight.Store(0)
}
