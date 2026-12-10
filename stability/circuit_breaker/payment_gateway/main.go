// Real-world example: a circuit breaker protecting calls to a payment processor.
//
// When the payment API is degraded, the breaker trips after 3 consecutive failures.
// Subsequent checkout requests are rejected immediately with a fast error rather than
// hanging until a 30-second HTTP timeout fires. After a 2-second cool-down, the breaker
// probes the API; on success it resets and normal checkout resumes.
//
// Key benefit: during an outage, customers see a fast "service temporarily unavailable"
// response instead of a spinner that eventually times out.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// --- Circuit breaker ---

type State int

const (
	StateClosed   State = iota
	StateOpen
	StateHalfOpen
)

var ErrOpen = errors.New("payment service temporarily unavailable")

type CircuitBreaker struct {
	mu           sync.Mutex
	state        State
	failures     int
	maxFailures  int
	openUntil    time.Time
	resetTimeout time.Duration
}

func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{maxFailures: maxFailures, resetTimeout: resetTimeout}
}

func (cb *CircuitBreaker) Call(f func() error) error {
	cb.mu.Lock()
	switch cb.state {
	case StateOpen:
		if time.Now().Before(cb.openUntil) {
			cb.mu.Unlock()
			return ErrOpen
		}
		cb.state = StateHalfOpen
	case StateHalfOpen:
		cb.mu.Unlock()
		return ErrOpen
	}
	cb.mu.Unlock()

	err := f()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		if cb.state == StateHalfOpen {
			cb.failures = 0
			cb.state = StateOpen
			cb.openUntil = time.Now().Add(cb.resetTimeout)
			return err
		}
		cb.failures++
		if cb.failures >= cb.maxFailures {
			cb.state = StateOpen
			cb.openUntil = time.Now().Add(cb.resetTimeout)
		}
		return err
	}

	cb.state = StateClosed
	cb.failures = 0
	return nil
}

// IsOpen returns true whenever the circuit is not fully closed.
// StateOpen means the cool-down is in effect; StateHalfOpen means one probe
// call was allowed through but the circuit has not yet confirmed recovery.
// A health-check endpoint should report degraded for both states.
func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state == StateOpen || cb.state == StateHalfOpen
}

// --- Payment domain ---

type ChargeRequest struct {
	OrderID    string
	CustomerID string
	Amount     float64
	Currency   string
}

type ChargeResult struct {
	TransactionID string
}

// stripeClient simulates an external payment API.
// outage controls whether the simulated API is healthy.
type stripeClient struct {
	mu        sync.Mutex
	callCount int
	outage    bool
}

func (s *stripeClient) SetOutage(on bool) {
	s.mu.Lock()
	s.outage = on
	s.mu.Unlock()
}

func (s *stripeClient) Charge(req ChargeRequest) (ChargeResult, error) {
	s.mu.Lock()
	s.callCount++
	count := s.callCount
	down := s.outage
	s.mu.Unlock()

	if down {
		return ChargeResult{}, fmt.Errorf("HTTP 503: upstream payment API unavailable")
	}
	return ChargeResult{TransactionID: fmt.Sprintf("pi_%06d", count)}, nil
}

// checkout wraps a payment charge with the circuit breaker.
func checkout(cb *CircuitBreaker, client *stripeClient, req ChargeRequest) {
	var result ChargeResult
	err := cb.Call(func() error {
		var e error
		result, e = client.Charge(req)
		return e
	})

	switch {
	case errors.Is(err, ErrOpen):
		fmt.Printf("  %-10s FAST FAIL (circuit open): %v\n", req.OrderID, err)
	case err != nil:
		fmt.Printf("  %-10s ERROR: %v\n", req.OrderID, err)
	default:
		fmt.Printf("  %-10s OK    txn=%-12s amount=%.2f %s\n",
			req.OrderID, result.TransactionID, req.Amount, req.Currency)
	}
}

func main() {
	client := &stripeClient{}
	cb := NewCircuitBreaker(3, 2*time.Second)

	orders := []ChargeRequest{
		{OrderID: "ORD-001", CustomerID: "cust-alice", Amount: 49.99, Currency: "USD"},
		{OrderID: "ORD-002", CustomerID: "cust-bob", Amount: 129.00, Currency: "USD"},
		{OrderID: "ORD-003", CustomerID: "cust-carol", Amount: 9.99, Currency: "GBP"},
	}

	fmt.Println("=== Normal operation ===")
	for _, o := range orders {
		checkout(cb, client, o)
	}

	fmt.Println("\n=== Payment API outage begins: failures accumulate, circuit trips ===")
	client.SetOutage(true)
	for _, o := range orders {
		checkout(cb, client, o)
	}

	fmt.Println("\n=== Circuit OPEN: all checkouts fast-fail without reaching the API ===")
	for _, o := range orders {
		checkout(cb, client, o)
	}

	fmt.Println("\n=== Payment API recovers; waiting for cool-down to elapse ===")
	client.SetOutage(false)
	time.Sleep(2100 * time.Millisecond)

	fmt.Println("=== Circuit probes (Half-Open -> Closed), normal operation resumes ===")
	for _, o := range orders {
		checkout(cb, client, o)
	}
}
