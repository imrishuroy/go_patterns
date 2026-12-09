# Retry Pattern

## What is it?

The retry pattern **re-invokes a failing operation a fixed number of times before giving up**. It is designed for transient errors: temporary network blips, brief service restarts, or momentary database connection limits. For permanent errors (bad input, authorization failures), retrying is wasteful and should be avoided.

---

## How it works

```mermaid
sequenceDiagram
    participant Caller
    participant Retry
    participant Downstream

    Caller->>Retry: call
    Retry->>Downstream: attempt 1
    Downstream-->>Retry: error
    Note over Retry: wait delay
    Retry->>Downstream: attempt 2
    Downstream-->>Retry: error
    Note over Retry: wait delay
    Retry->>Downstream: attempt 3
    Downstream-->>Retry: success
    Retry-->>Caller: result
```

A delay between attempts gives the downstream service time to recover. Without it, rapid retries can flood a struggling service and prevent it from recovering.

---

## Code shape

```go
type Effector func(ctx context.Context) (string, error)

func Retry(effector Effector, retries int, delay time.Duration) Effector {
    return func(ctx context.Context) (string, error) {
        for r := 0; ; r++ {
            response, err := effector(ctx)
            if err == nil || r >= retries {
                return response, err
            }
            select {
            case <-time.After(delay):
            case <-ctx.Done():
                return "", ctx.Err()
            }
        }
    }
}
```

Wrapping the original function with the same signature keeps the caller code unchanged:

```go
r := Retry(myEffector, 5, 2*time.Second)
result, err := r(ctx)
```

---

## When to use

- Network calls to external services (HTTP, gRPC, message queues).
- Database connections that may be briefly unavailable during restarts.
- Cloud API calls that return 429 (rate-limited) or 503 (service unavailable).

---

## What to avoid

- **Retrying non-transient errors.** A 400 Bad Request or 404 Not Found will not succeed on retry. Add error classification to skip retries for permanent failures.
- **Fixed delay at high volume.** Under load, all callers retry at the same moment, creating a thundering herd. Use jitter (a random additional delay) to spread retries out.
- **No maximum total time.** Always pair the retry loop with a context deadline so a slow retry sequence cannot run forever.
- **No observability.** Log each retry attempt. Silent retries make incident diagnosis very difficult.

---

## How to run

```bash
# General example (transient failure that succeeds on attempt 3)
go run ./stability/retry/

# Real-world example (database connection retry with context deadline)
go run ./stability/retry/db_connect/
```
