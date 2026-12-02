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

After the first call returns, the entry is removed from the map. The next call will execute the function again. For persistent caching, combine Singleflight with a cache layer:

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

- Database reads for the same record under high concurrency.
- Cache stampede prevention: many goroutines miss the cache for the same key.
- Expensive computations frequently requested with the same input.
- API calls where duplicate requests are costly or rate-limited.

---

## What to avoid

- **Singleflight shares one result.** If the function returns a pointer or mutable slice, all callers share the same object. Copy the value before mutating.

- **Errors are shared too.** If the function fails, every waiting goroutine gets that error. Avoid using Singleflight for inherently unreliable operations.

- **It is not a cache.** Sequential calls always execute the function again.

---

## Production alternative

`golang.org/x/sync/singleflight` provides a production-ready `Group` with extra features (`Forget`, `DoChan`). The implementation in `main.go` shows the same logic without external dependencies, so you can understand what is happening under the hood.

---

## How to run

```bash
go run ./concurrency/synchronization/singleflight/
```
