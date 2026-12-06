# Parallel For Loop

## What is it?

A parallel for loop runs each iteration of a loop **concurrently in a separate goroutine**. Because each iteration is independent (no shared mutable state between iterations), all of them can run at the same time, reducing total wall-clock time.

A `sync.WaitGroup` coordinates completion: each goroutine calls `wg.Done()` when it finishes, and the main goroutine calls `wg.Wait()` to block until all are done.

---

## How it works

```mermaid
flowchart LR
    Input["Input Slice\n[a, b, c, d]"] --> Loop

    Loop -->|goroutine| G1["goroutine 0\nprocess a"]
    Loop -->|goroutine| G2["goroutine 1\nprocess b"]
    Loop -->|goroutine| G3["goroutine 2\nprocess c"]
    Loop -->|goroutine| G4["goroutine 3\nprocess d"]

    G1 -->|"results[0]"| Out["Output Slice\n[f(a), f(b), f(c), f(d)]"]
    G2 -->|"results[1]"| Out
    G3 -->|"results[2]"| Out
    G4 -->|"results[3]"| Out

    style Input fill:#fef3c7,stroke:#d97706
    style Out fill:#f0f4ff,stroke:#6366f1
```

Each goroutine writes to a **distinct index** in the results slice, so there is no data race -- no two goroutines touch the same memory location.

```
Sequential:  [--a--][--b--][--c--][--d--]   total = 4x
Parallel:    [--a--]
             [--b--]
             [--c--]
             [--d--]                          total = 1x (if fully parallel)
```

---

## When to use

- **Independent iterations.** Each item can be processed without reading or writing what another goroutine is doing.
- **CPU-bound work.** Mathematical transforms, hashing, encryption -- work where more cores means more throughput.
- **I/O-bound work.** File reads, HTTP calls -- goroutines wait on I/O so many can run concurrently without consuming extra CPU.
- **Known, bounded input size.** You know the slice size upfront, so you can pre-allocate the results slice and assign by index safely.

---

## What to avoid

- **Writing to the same index from multiple goroutines.** This is a data race. Each goroutine must own a unique index.
- **Closing over loop variables without passing them.** In Go 1.21 and earlier, goroutines in a `for i, v := range slice` loop that capture `i` or `v` directly will all see the final value. Pass them as function arguments instead.
- **Unbounded parallelism on large inputs.** Spawning one goroutine per item in a million-item slice creates a million goroutines. For large inputs, combine with a worker pool or semaphore to cap concurrency.

---

## Parallel For Loop vs Map-Reduce

| | Parallel For Loop | Map-Reduce |
|--|--|--|
| **Result** | Each goroutine writes to its own output slot | Each goroutine produces a partial result |
| **Aggregation** | None -- results live in a pre-indexed slice | Explicit reduce step combines partial results |
| **When to use** | When output index = input index | When you need a combined/aggregated final value |

---

## How to run

```bash
go run ./concurrency/parallel/parallel_for_loop/
```
