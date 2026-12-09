# Drop Pattern

## What is it?

The drop pattern **discards incoming items when the processing buffer is full** instead of blocking or queueing them indefinitely. When the consumer is slower than the producer, excess items are silently dropped rather than causing the producer goroutine to stall.

This is the right trade-off when fresh data is more valuable than complete data, and when backpressure would harm a time-sensitive producer.

---

## How it works

```mermaid
flowchart LR
    P[Producer\nfast burst] -->|"select: send"| B[(Buffered\nchannel)]
    B -->|range| C[Consumer\nslow]
    P -->|"default: drop"| D[/discarded\]

    style P fill:#fef3c7,stroke:#d97706
    style C fill:#dcfce7,stroke:#16a34a
    style D fill:#fee2e2,stroke:#dc2626
```

The `select` with a `default` branch is what makes the drop happen atomically: if the channel is full, the send is skipped immediately without blocking.

---

## Code shape

```go
ch := make(chan T, bufferSize)

// Consumer
go func() {
    for item := range ch {
        process(item)
    }
}()

// Producer (drop if full)
select {
case ch <- item:
    // sent successfully
default:
    // channel is full: drop the item
}
```

---

## When to use

- Metric collection and telemetry: missing a few data points is acceptable, but stalling the application is not.
- Real-time event streams where old events become worthless once newer ones arrive.
- Rate-limiting a hot path without introducing back-pressure that could cause latency spikes.

---

## What to avoid

- **Dropping without observability.** Always count drops and expose them as a metric or log line. Invisible drops make capacity planning impossible.
- **Too small a buffer.** A buffer of 1 or 2 will drop under any burst. Size it to absorb the expected burst duration times the consumer throughput.
- **Using drop where every item must be processed.** If losing even one item is unacceptable, use a blocking send or a queue with persistence instead.

---

## Comparison with related patterns

| Pattern | Behavior when full |
|---------|-------------------|
| Drop | discard immediately |
| Retry | attempt again later |
| Timeout | give up after a duration |
| Circuit Breaker | stop requests temporarily |

---

## How to run

```bash
# General example (producer drops excess items into a slow consumer)
go run ./stability/drop/

# Real-world example (IoT sensor metrics collector with drop under load)
go run ./stability/drop/metrics_collector/
```
