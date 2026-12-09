package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type State int

const (
	StateClosed   State = iota // normal: requests flow through, failures tracked
	StateOpen                  // tripped: all requests fail fast, no calls to downstream
	StateHalfOpen              // probing: one request tests whether downstream recovered
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF-OPEN"
	default:
		return "UNKNOWN"
	}
}

// ErrOpen is returned when a call is rejected because the circuit is open.
var ErrOpen = errors.New("circuit breaker: rejected (circuit is open)")

type CircuitBreaker struct {
	mu           sync.Mutex
	state        State
	failures     int
	maxFailures  int
	openUntil    time.Time
	resetTimeout time.Duration
}

func New(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
	}
}

// Call executes f only if the circuit allows it.
// Open state rejects the call immediately so the caller gets a fast error
// instead of waiting for a downstream timeout that will likely fail anyway.
// Half-Open allows one probe call: success closes the circuit, failure re-opens it.
func (cb *CircuitBreaker) Call(f func() error) error {
	cb.mu.Lock()
	switch cb.state {
	case StateOpen:
		if time.Now().Before(cb.openUntil) {
			cb.mu.Unlock()
			return ErrOpen
		}
		// Cool-down elapsed: allow one probe request to test recovery.
		cb.state = StateHalfOpen
		fmt.Printf("  [breaker] -> %s  (probing after cool-down)\n", cb.state)
	case StateHalfOpen:
		// Another probe is already in flight; reject until it resolves.
		cb.mu.Unlock()
		return ErrOpen
	}
	cb.mu.Unlock()

	err := f()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		if cb.state == StateHalfOpen {
			// A failed probe means the downstream is not yet healthy.
			// Reset failures so the next Closed phase starts a fresh count.
			cb.failures = 0
			cb.state = StateOpen
			cb.openUntil = time.Now().Add(cb.resetTimeout)
			fmt.Printf("  [breaker] -> %s  (probe failed, reopening for %v)\n",
				cb.state, cb.resetTimeout)
			return err
		}
		cb.failures++
		if cb.failures >= cb.maxFailures {
			cb.state = StateOpen
			cb.openUntil = time.Now().Add(cb.resetTimeout)
			fmt.Printf("  [breaker] -> %s  (open for %v, failures: %d)\n",
				cb.state, cb.resetTimeout, cb.failures)
		}
		return err
	}

	// Successful call: reset to Closed regardless of previous state.
	if cb.state == StateHalfOpen {
		fmt.Printf("  [breaker] -> CLOSED  (downstream recovered)\n")
	}
	cb.state = StateClosed
	cb.failures = 0
	return nil
}

func (cb *CircuitBreaker) State() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

func main() {
	cb := New(3, 500*time.Millisecond)

	callCount := 0
	// downstream fails for the first 3 calls then recovers.
	downstream := func() error {
		callCount++
		if callCount <= 3 {
			return fmt.Errorf("connection refused (attempt %d)", callCount)
		}
		return nil
	}

	fmt.Println("=== Phase 1: 3 consecutive failures trip the circuit ===")
	for i := 0; i < 3; i++ {
		err := cb.Call(downstream)
		if err != nil {
			fmt.Printf("  call %d: %v\n", i+1, err)
		} else {
			fmt.Printf("  call %d: ok\n", i+1)
		}
	}

	fmt.Println("\n=== Phase 2: circuit OPEN, calls rejected without touching downstream ===")
	for i := 0; i < 3; i++ {
		err := cb.Call(downstream)
		fmt.Printf("  rejected: %v\n", err)
	}

	fmt.Println("\n=== Phase 3: cool-down elapsed, probe fires and succeeds ===")
	time.Sleep(600 * time.Millisecond)
	// callCount is 3 at this point; the next downstream call (#4) succeeds.
	err := cb.Call(downstream)
	if err != nil {
		fmt.Printf("  probe: %v\n", err)
	} else {
		fmt.Println("  probe succeeded")
	}

	fmt.Println("\n=== Phase 4: circuit CLOSED, normal operation ===")
	err = cb.Call(downstream)
	if err != nil {
		fmt.Printf("  call: %v\n", err)
	} else {
		fmt.Println("  call: ok")
	}
}
