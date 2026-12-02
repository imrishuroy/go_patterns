# Mutex

## What is it?

A **mutex** (mutual exclusion lock) ensures that only one goroutine can execute a section of code at a time. Any goroutine that tries to acquire a locked mutex blocks until the current holder releases it.

---

## How it works

```mermaid
sequenceDiagram
    participant A as Goroutine A
    participant Mu as sync.Mutex
    participant B as Goroutine B

    A->>Mu: mu.Lock()
    Note over Mu: Locked by A
    B->>Mu: mu.Lock() -- BLOCKED
    Note over B: B waits here

    A->>Mu: mu.Unlock()
    Note over Mu: Now free
    Mu-->>B: B acquires the lock
    B->>Mu: mu.Unlock()
```

---

## Why you need it: the data race problem

Without a mutex, two goroutines can read and write the same value at the same time and corrupt it:

```
counter = 5

goroutine A: reads 5, adds 1 -->
                                 goroutine B: reads 5, adds 1
goroutine A: writes 6
                                 goroutine B: writes 6   (WRONG: should be 7)
```

With a mutex, only one goroutine reads-then-writes at a time:

```
goroutine A: Lock -> read 5 -> write 6 -> Unlock
goroutine B:         [waiting]          -> Lock -> read 6 -> write 7 -> Unlock
```

You can detect races with Go's built-in race detector:

```bash
go run -race .
```

---

## Mutex vs channel

| Use a mutex when...                 | Use a channel when...              |
|-------------------------------------|------------------------------------|
| Protecting shared state             | Communicating data between goroutines |
| Short, fast critical sections       | Signaling or coordination          |
| Incrementing counters               | Producer/consumer pipelines        |
| Reading/writing maps                | Fan-in, fan-out patterns           |

---

## Rate limiting with a token bucket

A token bucket rate limiter uses a mutex to protect a token count. The bucket refills at a fixed rate. Each request consumes one token.

```mermaid
flowchart LR
    Ticker["Ticker\n(refill rate)"] -->|add tokens| Bucket["Token Bucket\n(protected by mutex)"]
    Request -->|Allow?| Bucket
    Bucket -->|token available| Allow[ALLOW]
    Bucket -->|bucket empty| Deny[DENY]

    style Bucket fill:#f0f4ff,stroke:#6366f1
    style Allow fill:#dcfce7,stroke:#16a34a
    style Deny fill:#fee2e2,stroke:#dc2626
```

---

## When to use

- Protecting a counter, map, or struct from concurrent reads and writes.
- Short critical sections where channel overhead is unnecessary.
- Building higher-level primitives like a rate limiter or semaphore.

---

## What to avoid

- **Do not hold a mutex while doing I/O or slow work.** This blocks all waiting goroutines. Do the slow work outside the lock and only lock for the state update.

- **Avoid nested locks.** If goroutine A holds lock A and waits for lock B, while goroutine B holds lock B and waits for lock A, you have a deadlock.

- **Never copy a mutex.** `sync.Mutex` must be passed by pointer. Copying breaks its internal state.

  ```go
  type Safe struct { mu sync.Mutex }
  s := Safe{}
  f(s)    // WRONG: copies the mutex
  f(&s)   // correct
  ```

- **Always pair Lock with Unlock.** Use `defer` to guarantee Unlock runs even if the function panics:

  ```go
  mu.Lock()
  defer mu.Unlock()
  ```

---

## How to run

```bash
go run ./concurrency/synchronization/mutex/
```
