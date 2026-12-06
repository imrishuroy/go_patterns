# Map-Reduce

## What is it?

Map-Reduce is a two-phase parallel pattern:

1. **Map phase:** split input data into independent chunks and process each chunk in parallel (one goroutine per chunk).
2. **Reduce phase:** combine the partial results from all goroutines into a single final value.

The key insight is that map and reduce are **separable** -- the map phase must finish before the reduce phase can aggregate. This makes the pattern ideal when results cannot be written to a pre-indexed slice (for example, when counting words, summing variable-length results, or building a merged collection).

---

## How it works

```mermaid
flowchart LR
    Input["Input Data\n[chunk 1, chunk 2, chunk N]"] --> MP["Map Phase\nGoroutines"]

    MP -->|goroutine| W1["Worker 1\npartial result"]
    MP -->|goroutine| W2["Worker 2\npartial result"]
    MP -->|goroutine| WN["Worker N\npartial result"]

    W1 -->|send| IRC["Intermediate\nResults Channel"]
    W2 -->|send| IRC
    WN -->|send| IRC

    IRC --> RP["Reduce Phase\nAggregate Results"]
    RP --> FR["Final Result"]

    style Input fill:#fef3c7,stroke:#d97706
    style IRC fill:#fef9c3,stroke:#ca8a04
    style FR fill:#f0f4ff,stroke:#6366f1
```

Each worker sends its partial result to a shared channel. The reduce phase drains the channel and combines all partial results.

```
Input:    [1, 2, 3, 4, 5, 6]
           |           |
Map:      [1+2+3=6]   [4+5+6=15]   (parallel)
           |           |
Reduce:   6 + 15 = 21              (sequential)
```

---

## When to use

- **Large datasets that can be processed independently in parts.** Word count, log analysis, aggregating metrics.
- **CPU-bound aggregation.** When the computation on each chunk is expensive and can saturate multiple cores.
- **Results that need combining.** Summing, merging maps, concatenating slices -- any operation where partial outputs must be folded into a final value.
- **Variable-sized output.** When you cannot pre-allocate a result slice indexed by goroutine (use Map-Reduce; for indexed output, use Parallel For Loop instead).

---

## Map-Reduce vs Parallel For Loop

| | Map-Reduce | Parallel For Loop |
|--|--|--|
| **Output** | One combined final value | One result per input item |
| **Reduce step** | Required -- partial results must be aggregated | None |
| **Channel** | Yes -- workers send partial results to a channel | No -- workers write to their own slice index |
| **Use when** | You need a single aggregated answer | You need one output per input |

---

## What to avoid

- **Starting the reduce phase before all map goroutines finish.** Close the results channel only after all map goroutines complete (use `sync.WaitGroup`). The reduce loop must range over the closed channel.
- **Sharing mutable state across goroutines in the map phase.** Each goroutine should operate on its own chunk and send results via the channel.

---

## How to run

```bash
go run ./concurrency/parallel/map_reduce/
```
