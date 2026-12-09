# Circuit Breaker Pattern

## What is it?

A circuit breaker **wraps calls to an unreliable service and stops forwarding them when failures cross a threshold**. Instead of letting each caller wait for a timeout that will likely fail anyway, the breaker returns an error immediately. After a cool-down period, it allows one probe call to check whether the service has recovered.

The pattern borrows the name from an electrical circuit breaker: when too much current flows, the breaker trips and breaks the circuit to protect downstream components.

---

## How it works

```mermaid
stateDiagram-v2
    [*] --> Closed

    state "CLOSED: normal, failures tracked" as Closed
    state "OPEN: all calls rejected immediately" as Open
    state "HALF-OPEN: one probe allowed" as HalfOpen

    Closed --> Open : failures >= threshold
    Open --> HalfOpen : cool-down elapsed
    HalfOpen --> Closed : probe succeeds
    HalfOpen --> Open : probe fails
```

**State transitions:**

| From | Trigger | To |
|------|---------|-----|
| Closed | failures >= maxFailures | Open |
| Open | cool-down elapsed | Half-Open |
| Half-Open | probe succeeds | Closed |
| Half-Open | probe fails | Open |

---

## Code shape

```go
cb := NewCircuitBreaker(maxFailures, resetTimeout)

err := cb.Call(func() error {
    return downstream.DoWork()
})
if errors.Is(err, ErrOpen) {
    // Circuit is open: fail fast without waiting for downstream.
}
```

The breaker is safe for concurrent use. The mutex is held only during state inspection and state update, not during the actual call to the wrapped function.

---

## When to use

- Calling external services (HTTP APIs, databases, message brokers) that can become temporarily unavailable.
- Preventing cascading failures: if service A depends on service B, a breaker in A stops it from amplifying B's outage into A's own failure.
- Giving a struggling downstream service time to recover without being flooded by retry storms.

---

## What to avoid

- **Too low a threshold.** A single transient error should not trip the breaker. Use a threshold of 3 to 5 consecutive failures.
- **Too short a reset timeout.** If the downstream needs 30 seconds to restart, a 1-second cool-down just means repeated probe failures and repeated re-opening.
- **One breaker for many services.** Each downstream dependency should have its own breaker. A failure in the payment API should not block the inventory API.
- **Skipping the Half-Open state.** Without it the breaker can only open or close. Half-Open allows safe probing without immediately flooding a recovering service.

---

## How to run

```bash
# General example (3-state machine with simulated failure and recovery)
go run ./stability/circuit_breaker/

# Real-world example (payment gateway protected by a circuit breaker)
go run ./stability/circuit_breaker/payment_gateway/
```
