# Error Group

## What is it?

`errgroup` (from `golang.org/x/sync/errgroup`) runs a group of goroutines in parallel and collects the **first error** any of them returns. It is a structured alternative to managing goroutines and errors manually with `sync.WaitGroup` + an error channel.

There are two modes:

- **Without context (`errgroup.Group`):** all goroutines run to completion regardless of errors. The first non-nil error is returned by `Wait()`.
- **With context (`errgroup.WithContext`):** a shared `context.Context` is cancelled the moment any goroutine returns an error, signalling all others to stop early.

---

## How it works

```mermaid
sequenceDiagram
    participant Main
    participant G as errgroup.Group
    participant G1 as Goroutine 1
    participant G2 as Goroutine 2
    participant G3 as Goroutine 3

    Main->>G: g.Go(task1)
    Main->>G: g.Go(task2)
    Main->>G: g.Go(task3)

    par All goroutines start
        G->>G1: run task1
        G->>G2: run task2
        G->>G3: run task3
    end

    G2-->>G: returns error
    Note over G: first error captured
    G1-->>G: returns nil
    G3-->>G: returns nil (or cancelled if WithContext)

    Main->>G: g.Wait()
    G-->>Main: first error (or nil)
```

---

## With vs without context

```mermaid
flowchart TD
    A{Use WithContext?} -->|No| B["errgroup.Group\nAll goroutines run to completion\nFirst error returned by Wait"]
    A -->|Yes| C["errgroup.WithContext\nFirst error cancels shared ctx\nOther goroutines should check ctx.Done"]

    style B fill:#fef9c3,stroke:#ca8a04
    style C fill:#f0f4ff,stroke:#6366f1
```

**Without context** -- use when goroutines are independent and there is no way to cancel in-flight work (e.g., the goroutine is making an atomic DB write that must complete).

**With context** -- use when goroutines can and should stop early when a sibling fails (e.g., fetching multiple URLs where you do not need all results if one fails).

---

## Limiting concurrency with SetLimit

`g.SetLimit(n)` caps how many goroutines run at once. `g.TryGo(fn)` submits a goroutine only if the limit allows; it returns false if the slot is unavailable.

```go
g.SetLimit(5) // at most 5 goroutines run simultaneously
for _, url := range urls {
    url := url
    g.Go(func() error {
        return fetch(url)
    })
}
```

This replaces a separate semaphore or worker pool when error handling is also needed.

---

## When to use

- **Parallel independent tasks where any failure matters.** Fan out N tasks, wait for all, return the first error.
- **Early cancellation on failure.** Use `WithContext` when a failed subtask should stop the remaining ones.
- **Concurrent I/O.** Multiple API calls, DB queries, or file reads that can run in parallel.
- **Replacing manual WaitGroup + error channel plumbing.** `errgroup` removes the boilerplate of tracking goroutines and errors separately.

---

## What to avoid

- **Capturing loop variables by reference in `g.Go`.** Shadow the variable before the closure: `url := url`.
- **Ignoring the error from `g.Wait()`.** It carries the first error from any goroutine.
- **Mutating shared state inside goroutines without synchronization.** `errgroup` does not protect shared data.

---

## Comparison with related patterns

| | errgroup | WaitGroup | Worker Pool |
|--|--|--|--|
| **Error handling** | Built in -- first error returned | Manual | Manual -- results channel |
| **Cancellation** | Via `WithContext` | Manual | Via context passed to workers |
| **Concurrency limit** | `SetLimit(n)` | None | Fixed worker count |
| **Best for** | Parallel tasks needing error propagation | Coordination only | High-throughput batch jobs |

---

## How to run

```bash
go run ./concurrency/parallel/error_group/
```
