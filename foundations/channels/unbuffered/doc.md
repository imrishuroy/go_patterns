# Unbuffered Channel

## What is it?

An unbuffered channel has **zero capacity**. It cannot hold any value on its own.

A send blocks until a receiver is ready. A receive blocks until a sender sends. Both goroutines must arrive at the channel at the same time, like a handshake. This creates a guaranteed synchronization point between two goroutines.

---

## How it works

```mermaid
sequenceDiagram
    participant A as Goroutine A (sender)
    participant Ch as Channel
    participant B as Goroutine B (receiver)

    A->>Ch: ch <- value (BLOCKS here)
    Note over A,Ch: A is waiting. No one is receiving yet.
    B->>Ch: v := <-ch (arrives)
    Note over Ch: Value is transferred instantly
    Ch-->>B: value delivered to B
    Note over A: A unblocks and continues
```

Both goroutines meet at the channel. Neither can proceed without the other.

---

## Creating an unbuffered channel

```go
ch := make(chan int)   // no second argument = unbuffered
cap(ch)               // 0
len(ch)               // always 0, nothing can be stored
```

---

## Channel behavior table

| State  | Close  | Send              | Receive                        |
|--------|--------|-------------------|--------------------------------|
| Open   | ok     | blocks until receiver is ready | blocks until sender sends |
| Nil    | panic  | blocks forever    | blocks forever                 |
| Closed | panic  | panic             | returns zero value + `false`   |

---

## When to use

- Synchronizing two goroutines at a specific point.
- Guaranteed delivery: the sender knows the value was received before it moves on.
- Simple signaling: "I am done", "you may start".
- When you want producer and consumer to pace each other (natural backpressure).

---

## What to avoid

Sending on an unbuffered channel with no concurrent receiver causes a **deadlock**:

```go
ch := make(chan int)
ch <- 1    // deadlock: no goroutine is ready to receive
```

Only the goroutine that creates a channel should close it. Closing from a receiver or from multiple places causes a panic.

---

## How to run

```bash
go run ./foundations/channels/unbuffered/
```
