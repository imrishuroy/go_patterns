# Singleflight

## What is it?

Singleflight **de-duplicates concurrent function calls that share the same key**. If N goroutines call an expensive function with the same key simultaneously, only **one** execution runs. The other N-1 goroutines wait and receive the same result when the first call completes.

This is especially useful for preventing **cache stampedes**: when a cache entry expires and many goroutines simultaneously miss the cache and hit the database.

---

## The problem it solves

```mermaid
flowchart TD
    subgraph Without Singleflight
        R1[Request 1] -->|cache miss| DB1[(DB query 1)]
        R2[Request 2] -->|cache miss| DB2[(DB query 2)]
        R3[Request 3] -->|cache miss| DB3[(DB query 3)]
    end

    subgraph With Singleflight
        R4[Request 1] -->|cache miss| DB4[(DB query - only 1 runs)]
        R5[Request 2] -->|wait for Request 1| DB4
        R6[Request 3] -->|wait for Request 1| DB4
        DB4 -->|same result| R4
        DB4 -->|same result| R5
        DB4 -->|same result| R6
    end
```

---

## How it works

Singleflight keeps an internal map of **in-flight calls**, keyed by the request key.

```mermaid
sequenceDiagram
    participant A as Goroutine A
    participant B as Goroutine B
    participant C as Goroutine C
    participant G as Group (map)
    participant DB as Database

    A->>G: Do("user:42", fn)
    Note over G: No entry for "user:42"\nCreate entry, start fn()
    B->>G: Do("user:42", fn)
    Note over G: Entry exists\nDo NOT start fn(), wait
    C->>G: Do("user:42", fn)
    Note over G: Entry exists\nDo NOT start fn(), wait
    G->>DB: fn() executes (1 DB call)
    DB-->>G: result
    G-->>A: result
    G-->>B: same result
    G-->>C: same result
    Note over G: Entry removed from map
```

---

## Singleflight is NOT a cache

```mermaid
flowchart LR
    Call1[First call] -->|in flight| SF[Singleflight\nde-duplicates concurrent calls]
    SF --> DB[(DB / API)]
    DB --> SF
    SF -->|result| Call1
    SF -->|same result| Call2[Second concurrent call]
    SF -->|same result| Call3[Third concurrent call]

    Call4[After first returns] -->|new call, runs fresh| SF

    style SF fill:#f0f4ff,stroke:#6366f1
```

After the first call returns, the entry is removed from the map. The next call will execute the function again. For persistent caching, combine Singleflight with a cache layer.

**Important:** Singleflight only coalesces calls that share the **same key**. Calls for different keys always run concurrently and never block each other. It is not a global lock.

```
group.Do("user:42", fn)   -- coalesced with other "user:42" calls
group.Do("user:99", fn)   -- runs independently, never waits for "user:42"
```


```go
val, ok := cache.Get(key)
if ok {
    return val, nil
}
val, err = group.Do(key, func() (any, error) {
    return db.Fetch(key)   // only one of these runs at a time per key
})
if err == nil {
    cache.Set(key, val)
}
return val, err
```

---

## When to use

- **Cache stampede prevention.** When a cache entry expires, many goroutines simultaneously miss and would all hit the database. Singleflight collapses them into one call.
- **Deduplicating expensive calls.** Concurrent requests for the same user ID, the same file, or the same computation share one execution instead of each running independently.
- **Reducing load on backends.** Protects databases, APIs, and downstream services from duplicate concurrent traffic for identical keys.
- **HTTP handlers for the same resource.** When `/users/42` is hit by many concurrent requests and the lookup is expensive, singleflight ensures only one goroutine performs the lookup while the rest wait and share its result.
- **Expensive computations with the same input.** Any pure function that is costly and frequently called with the same arguments benefits from deduplication.

---

## What to avoid

- **Singleflight shares one result.** If the function returns a pointer or mutable slice, all callers share the same object. Copy the value before mutating.

- **Errors are shared too.** If the function fails, every waiting goroutine gets that error. Avoid using Singleflight for inherently unreliable operations.

- **It is not a cache.** Sequential calls always execute the function again.

---

## Comparison with related patterns

| | Singleflight | Mutex | sync.Once | Cache (TTL) |
|--|--|--|--|--|
| **Scope** | Per key | Global critical section | Global, one time | Per key, persistent |
| **Concurrent keys** | Run in parallel | Serialized regardless of key | N/A | Run in parallel |
| **Duration** | Until in-flight call completes | Until Unlock | Forever | Until TTL expires |
| **Repeated calls** | Each new call after completion runs fresh | Every call enters the lock | Skipped after first | Served from cache until expiry |
| **Best for** | Deduplicating concurrent identical requests | Protecting shared mutable state | One-time initialization | Avoiding repeated work over time |

**vs Mutex:** A mutex serializes all callers into the critical section one at a time, regardless of what key they are operating on. Singleflight only coalesces callers that share the same key -- callers with different keys run concurrently.

**vs sync.Once:** `sync.Once` guarantees a function runs exactly once for the entire lifetime of the program. Singleflight has no such permanence: once the in-flight call for a key completes, the next call for that same key triggers a fresh execution.

**vs Caching:** A cache avoids repeated work **across time** by storing results. Singleflight avoids redundant concurrent work **at a single point in time**. They solve different problems and are often combined: singleflight protects the cache-population step so that on a cache miss, only one goroutine refetches the value while the rest wait, then all read from the cache.

---

## Production alternative

`golang.org/x/sync/singleflight` provides a production-ready `Group` with extra features (`Forget`, `DoChan`). The implementation in `main.go` shows the same logic without external dependencies, so you can understand what is happening under the hood.

---

## How to run

```bash
# General example (custom Group implementation, sequential vs concurrent)
go run ./concurrency/synchronization/singleflight/

# Cache stampede with simulated in-memory cache (no Redis needed)
go run ./concurrency/synchronization/singleflight/cache_stampede/

# Cache stampede with real Redis (requires Redis running on localhost:6379)
#   docker run -p 6379:6379 redis:alpine
go run ./concurrency/synchronization/singleflight/redis_cache/
```
