package text2sql

import (
	"sync"
	"time"
)

// CircuitBreaker prevents cascading failures by temporarily disabling LLM calls
// after a threshold of consecutive failures is reached.
type CircuitBreaker struct {
	mu              sync.RWMutex
	failures        int
	lastFailureTime time.Time
	threshold       int
	resetDuration   time.Duration
	state           CircuitState
}

// CircuitState represents the current state of the circuit breaker
type CircuitState int

const (
	StateClosed   CircuitState = iota // Normal operation
	StateOpen                         // Failing, requests blocked
	StateHalfOpen                     // Testing if service recovered
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(threshold int, resetSeconds int) *CircuitBreaker {
	return &CircuitBreaker{
		threshold:     threshold,
		resetDuration: time.Duration(resetSeconds) * time.Second,
		state:         StateClosed,
	}
}

// Allow returns true if the request should be allowed through
func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		if time.Since(cb.lastFailureTime) > cb.resetDuration {
			cb.state = StateHalfOpen
			return true
		}
		return false
	case StateHalfOpen:
		return true
	}
	return false
}

// RecordSuccess records a successful call
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures = 0
	if cb.state == StateHalfOpen {
		cb.state = StateClosed
	}
}

// RecordFailure records a failed call
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailureTime = time.Now()

	if cb.failures >= cb.threshold {
		cb.state = StateOpen
	}
}

// State returns the current state of the circuit breaker
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Stats returns current statistics for observability
func (cb *CircuitBreaker) Stats() (failures int, state string) {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	stateStr := "closed"
	switch cb.state {
	case StateOpen:
		stateStr = "open"
	case StateHalfOpen:
		stateStr = "half_open"
	}

	return cb.failures, stateStr
}
