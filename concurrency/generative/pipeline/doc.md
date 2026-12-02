# Pipeline Pattern

## What is it?

A pipeline is a **chain of processing stages connected by channels**. Data flows from one stage to the next. Each stage reads from its input channel, transforms the data, and writes the result to its output channel.

Each stage runs as an independent goroutine.

---

## How it works

```mermaid
flowchart LR
    Source -->|ch1| S1[Stage 1\nfilter]
    S1 -->|ch2| S2[Stage 2\nsquare]
    S2 -->|ch3| S3[Stage 3\nhalve]
    S3 -->|ch4| Sink[Consumer\nprint]

    style Source fill:#fef3c7,stroke:#d97706
    style Sink fill:#dcfce7,stroke:#16a34a
```

**Example: processing integers 0 to 8**

```
Input:         0  1  2  3  4  5  6  7  8
filterOdd:     0     2     4     6     8
square:        0     4     16    36    64
half:          0     2     8     18    32
```

---

## Stage structure

Every stage follows the same shape. This makes stages easy to compose and test independently:

```go
func stageName(in <-chan T) <-chan U {
    out := make(chan U)
    go func() {
        defer close(out)       // tell the next stage we are done
        for v := range in {    // read until the previous stage closes
            out <- transform(v)
        }
    }()
    return out
}
```

Stages chain together cleanly:

```go
out1 := stage1(source)
out2 := stage2(out1)
out3 := stage3(out2)
for v := range out3 { ... }
```

---

## Backpressure (automatic)

Channels provide backpressure for free. If a downstream stage is slow, the upstream stage blocks on its send. No data piles up unboundedly.

```mermaid
sequenceDiagram
    participant Source
    participant Stage1 as Stage 1 (fast)
    participant Stage2 as Stage 2 (slow)

    Source->>Stage1: send value
    Stage1->>Stage2: send result (BLOCKS)
    Note over Stage1: Stage 1 waits here
    Note over Stage2: Stage 2 is busy processing previous value
    Stage2-->>Stage1: ready
    Stage1->>Stage2: send result (unblocked)
```

---

## Early termination

If the consumer stops reading, upstream goroutines block forever trying to send. This is a goroutine leak. Use `context.Context` to signal cancellation to every stage:

```go
func stage(ctx context.Context, in <-chan T) <-chan U {
    out := make(chan U)
    go func() {
        defer close(out)
        for v := range in {
            select {
            case out <- transform(v):
            case <-ctx.Done():
                return
            }
        }
    }()
    return out
}
```

---

## When to use

- Multi-step data transformation where each step is independent.
- ETL (extract, transform, load) pipelines.
- Compiler stages: lex -> parse -> analyze -> code generation.
- Image processing: decode -> resize -> filter -> encode.
- Log processing: read -> parse -> enrich -> write.

---

## What to avoid

- **Too much logic in one stage.** Each stage should do one thing. This keeps stages testable in isolation.
- **Forgetting to close the output channel.** The next stage's `range` will block forever without it.
- **Sharing state between stages.** Each stage should only read its input and write its output. No shared variables.

---

## How to run

```bash
# General example (filter -> square -> halve)
go run ./concurrency/generative/pipeline/

# Real-world example (ETL pipeline: extract -> parse -> enrich -> load)
go run ./concurrency/generative/pipeline/etl/
```
