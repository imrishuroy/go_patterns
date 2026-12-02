# Buffered Channel

## What is it?

A buffered channel has a fixed capacity to **store values in memory**. The sender does not need a receiver to be ready right away. It can keep sending as long as there is space in the buffer.

- Send blocks only when the buffer is **full**.
- Receive blocks only when the buffer is **empty**.

This decouples the sender and receiver in time.

---

## How it works

```mermaid
flowchart LR
    P(Producer) -->|send| B["Buffer [ _ | _ | _ ]\ncapacity = 3"]
    B -->|receive| C(Consumer)

    style B fill:#f0f4ff,stroke:#6366f1
```

**Timeline with capacity 3 (fast producer, slow consumer):**

```
t=0   Producer sends 1 --> buffer [1|_|_]
t=0   Producer sends 2 --> buffer [1|2|_]
t=0   Producer sends 3 --> buffer [1|2|3]
t=0   Producer tries to send 4 --> BLOCKED (buffer full)
t=1   Consumer reads 1  --> buffer [2|3|_]
t=1   Producer sends 4  --> buffer [2|3|4]  (unblocked)
```

---

## Creating a buffered channel

```go
ch := make(chan int, 3)   // capacity = 3
cap(ch)                   // 3
len(ch)                   // current number of items in the buffer (0 to 3)
```

---

## What happens when you close a buffered channel

Closing does NOT discard buffered items. Receivers drain the remaining values first:

```go
ch := make(chan int, 3)
ch <- 10
ch <- 20
close(ch)

fmt.Println(<-ch)         // 10   (buffered value)
fmt.Println(<-ch)         // 20   (buffered value)
fmt.Println(<-ch)         // 0    (zero value, channel is closed and empty)

v, ok := <-ch
// v = 0, ok = false when closed and empty
```

---

## Channel behavior table

| State  | Close  | Send                   | Receive                                        |
|--------|--------|------------------------|------------------------------------------------|
| Open   | ok     | blocks if full         | blocks if empty                                |
| Nil    | panic  | blocks forever         | blocks forever                                 |
| Closed | panic  | panic                  | returns buffered values, then zero + `false`   |

---

## When to use

- When the producer is bursty but the consumer is slower.
- To reduce goroutine blocking and improve throughput.
- As a **semaphore** to limit concurrency: `make(chan struct{}, N)`.
- For work queues: pre-load jobs so workers always have something to do.

---

## Choosing the capacity

| Too small | Too large |
|-----------|-----------|
| Producer blocks often. Little benefit over unbuffered. | Hides backpressure. High memory use. Delays error detection. |

Rule of thumb: set capacity to cover one burst from the producer. Then tune with benchmarks.

---

## What to avoid

Do **not** use buffering to fix a deadlock. A deadlock means there is a design problem. Increasing the buffer only delays it.

---

## How to run

```bash
go run ./foundations/channels/buffered/
```
