# Semaphore

## What is it?

A **semaphore** limits the number of goroutines that can execute a section of code **at the same time**. A mutex allows exactly 1 concurrent holder. A semaphore allows up to **N**.

Think of it as N parking spots. When all spots are taken, newcomers wait in line until one frees up.

---

## How it works

**Lifecycle of a single goroutine:**

```mermaid
flowchart LR
    A([Start Task]) --> B[Acquire Semaphore\nsem <- struct{}]
    B --> C{Slot\navailable?}
    C -->|Yes| D[Do Work]
    C -->|No, BLOCKED| B
    D --> E[Release Semaphore\n<-sem]
    E --> F([Done])

    style B fill:#fef3c7,stroke:#d97706
    style D fill:#dcfce7,stroke:#16a34a
    style E fill:#f0f4ff,stroke:#6366f1
```

**How N goroutines interact with the semaphore:**

```mermaid
flowchart TD
    G1[Goroutine 1] -->|acquire| Sem
    G2[Goroutine 2] -->|acquire| Sem
    G3[Goroutine 3] -->|acquire| Sem
    G4[Goroutine 4] -->|acquire BLOCKED| Sem
    G5[Goroutine 5] -->|acquire BLOCKED| Sem

    Sem["Semaphore\n[ slot 1 | slot 2 | slot 3 ]\n(N = 3, all taken)"]

    Sem -->|release slot 1| Free["Goroutine 4 unblocks\nand acquires"]

    style Sem fill:#f0f4ff,stroke:#6366f1
    style Free fill:#dcfce7,stroke:#16a34a
```

---

## Implementation in Go

In Go, a buffered channel of capacity N is a natural semaphore:

```go
sem := make(chan struct{}, N)   // N = max concurrent goroutines

// Acquire: send into the channel.
// Blocks when the buffer is full (N goroutines are already running).
sem <- struct{}{}

// Release: receive from the channel.
// Frees one slot, unblocking one waiting goroutine.
<-sem
```

**Why this works:** The channel holds up to N items. When full, the next send blocks. Receiving frees a slot.

```mermaid
sequenceDiagram
    participant G1 as Goroutine 1
    participant G2 as Goroutine 2
    participant G3 as Goroutine 3
    participant Sem as Semaphore (N=2)

    G1->>Sem: acquire (slot 1)
    G2->>Sem: acquire (slot 2)
    G3->>Sem: acquire -- BLOCKED (full)
    G1->>Sem: release (slot 1 free)
    Sem-->>G3: G3 acquires slot 1
    G2->>Sem: release
    G3->>Sem: release
```

---

## Semaphore vs mutex

| | Mutex | Semaphore |
|-|-------|-----------|
| Max concurrent holders | 1 | N (configurable) |
| Who can unlock | Same goroutine that locked | Any goroutine |
| Use case | Exclusive access to shared state | Limiting concurrency |

---

## Timing impact

With 10 goroutines, each taking 200ms, and a semaphore of N=3:

```
Without semaphore: all 10 run at once  =>  ~200ms total
With semaphore(3): ceil(10/3) batches  =>  ~800ms total  (but only 3 resources used at once)
```

The right N depends on your resource constraints (DB connections, memory, API rate limits).

---

## Context cancellation

A waiting goroutine can give up if it times out or is cancelled:

```go
func (s *Semaphore) AcquireCtx(ctx context.Context) error {
    select {
    case s.ch <- struct{}{}:
        return nil
    case <-ctx.Done():
        return ctx.Err()   // goroutine gives up instead of blocking forever
    }
}
```

---

## When to use

- **Limiting concurrent operations.** Restrict the number of simultaneous DB queries, HTTP requests, or file reads so the target resource is not overloaded.
- **Rate-limiting external services.** Prevent hammering an external API or service that has its own concurrency or rate limits.
- **Managing resource-intensive tasks.** When each task consumes significant CPU, memory, or network, running too many in parallel degrades overall performance. A semaphore caps the active count.
- **Avoiding system overload.** Applications that spawn many background jobs benefit from a semaphore that keeps active goroutines within a safe bound.
- **Controlling access to shared resource pools.** Limit access to a pool of open connections, file descriptors, or memory buffers without full locking.

---

## What to avoid

- **Always release with defer** to guarantee the slot is freed even on error:
  ```go
  sem <- struct{}{}
  defer func() { <-sem }()
  ```
- **Setting N too high.** If N equals the number of goroutines, the semaphore does nothing.
- Semaphores are **not fair**. Under heavy contention, some goroutines may wait longer than others.

---

## How to run

```bash
go run ./concurrency/synchronization/semaphore/
```
