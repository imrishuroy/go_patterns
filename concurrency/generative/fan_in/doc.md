# Fan-In Pattern

## What is it?

Fan-In **merges multiple input channels into a single output channel**. When you have N goroutines each producing data, fan-in lets you read all their output from one place.

The order of values in the output is **not guaranteed**. Whichever source sends first arrives first.

---

## How it works

```mermaid
flowchart LR
    A[Goroutine A] -->|ch1| FI["Fan-In\nmerge goroutines"]
    B[Goroutine B] -->|ch2| FI
    C[Goroutine C] -->|ch3| FI
    FI -->|merged channel| Consumer

    style FI fill:#f0f4ff,stroke:#6366f1
```

**Inside fan-in:**

```mermaid
flowchart TD
    Start([Start]) --> ForEach["For each source channel\nstart a forwarder goroutine"]
    ForEach --> Fwd["Forwarder reads from source\nsends to merged channel"]
    Fwd --> Done{"All forwarders\ndone?"}
    Done -->|No| Fwd
    Done -->|Yes| Close["Close merged channel"]
    Close --> End([End])
```

**Timing example:** (service B finishes first)

```
t=0    service-A starts (takes 300ms)
t=0    service-B starts (takes 100ms)
t=0    service-C starts (takes 200ms)

t=100  service-B result arrives in merged channel
t=200  service-C result arrives in merged channel
t=300  service-A result arrives in merged channel
t=300  merged channel closes (all sources done)

Total: ~300ms   vs   sequential: 600ms
```

---

## Code shape

```go
func fanIn(sources ...<-chan T) <-chan T {
    merged := make(chan T)
    var wg sync.WaitGroup
    wg.Add(len(sources))

    for _, src := range sources {
        go func(c <-chan T) {
            defer wg.Done()
            for v := range c {
                merged <- v     // forward each value to merged
            }
        }(src)
    }

    // Close merged only after every forwarder goroutine has exited.
    go func() {
        wg.Wait()
        close(merged)
    }()

    return merged
}
```

---

## Fan-In + Fan-Out together

Fan-In is the reverse of Fan-Out. They are frequently used together:

```mermaid
flowchart LR
    Input -->|fan-out| W1[Worker 1]
    Input -->|fan-out| W2[Worker 2]
    Input -->|fan-out| W3[Worker 3]
    W1 -->|fan-in| Results
    W2 -->|fan-in| Results
    W3 -->|fan-in| Results

    style Results fill:#f0f4ff,stroke:#6366f1
```

---

## When to use

- Collecting results from multiple concurrent workers.
- Aggregating logs or events from multiple services.
- "First response wins": query multiple redundant sources and use the first reply.
- Any pattern where N producers feed one consumer.

---

## What to avoid

- **Do not close an input channel from inside the fan-in function.** Only the goroutine that created the channel should close it.
- **Do not assume ordering.** If order matters, fan-in is not the right tool.
- Do not start forwarder goroutines before the source channels exist.

---

## How to run

```bash
# General example (3 simulated services, timing demo)
go run ./concurrency/generative/fan_in/

# Real-world example (log aggregation from 3 microservices)
go run ./concurrency/generative/fan_in/log_aggregator/
```
