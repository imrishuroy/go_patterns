# Timeout Pattern

## What is it?

A timeout **limits how long an operation is allowed to run**. If the operation does not complete within the allotted time, it is cancelled and an error is returned. Without timeouts, a single slow dependency can hold a goroutine (and its resources) indefinitely, eventually exhausting the pool.

---

## How it works

```mermaid
sequenceDiagram
    participant Caller
    participant Context
    participant Op as Slow Operation

    Caller->>Context: WithTimeout(200ms)
    Caller->>Op: call with ctx
    Note over Op: working (500ms)...
    Context-->>Op: Done() fires (200ms elapsed)
    Op-->>Caller: context.DeadlineExceeded
    Note over Caller: cancel() frees the timer goroutine
```

---

## Two approaches

### 1. context.WithTimeout (recommended)

Idiomatic Go. The context propagates through the call stack, so nested HTTP requests, DB queries, and RPC calls are all cancelled automatically when the deadline fires.

```go
ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
defer cancel()

result, err := slowOperation(ctx)
if errors.Is(err, context.DeadlineExceeded) {
    // timed out
}
```

### 2. select with time.After

Simpler but does not propagate cancellation into the work function. Use it when calling code that does not accept a context.

```go
done := make(chan string, 1) // buffered to prevent goroutine leak if we time out

go func() {
    done <- doWork()
}()

select {
case result := <-done:
    // completed in time
case <-time.After(200 * time.Millisecond):
    // timed out
}
```

---

## When to use

- Every outbound network call (HTTP, gRPC, SQL, Redis).
- Any operation that blocks on external input.
- As a safety net around operations whose maximum duration is well understood.

---

## What to avoid

- **Forgetting `defer cancel()`** after `context.WithTimeout`. The cancel function releases the internal timer goroutine; skipping it leaks resources until the timeout fires naturally.
- **Too short a timeout.** A timeout tighter than the 99th-percentile latency of the downstream service will cause false failures under normal load. Measure first, then set the deadline.
- **Ignoring `context.DeadlineExceeded` vs `context.Canceled`.** DeadlineExceeded means your deadline fired; Canceled means a parent context was cancelled. They require different handling.
- **Unbuffered channels with select + time.After.** If your goroutine tries to send on an unbuffered channel after you have already timed out and moved on, the goroutine blocks forever. Always use a buffered channel of size 1.

---

## How to run

```bash
# General example (context.WithTimeout and select/time.After, both paths)
go run ./stability/timeout/

# Real-world example (HTTP client with per-request timeout)
go run ./stability/timeout/http_client/
```
