# Generator Pattern

## What is it?

A generator is a function that starts a goroutine to produce values and returns a **receive-only channel** to the caller. The caller reads values from the channel on demand.

Values are produced **lazily**: only when the caller is ready to consume the next one. The generator never loads everything into memory at once.

---

## How it works

```mermaid
flowchart LR
    Caller -->|calls generator| G["generator()"]
    G -->|starts goroutine| Goroutine
    G -->|returns channel| Ch["<-chan T"]
    Goroutine -->|ch <- value| Ch
    Ch -->|v := <-ch| Caller

    style Ch fill:#f0f4ff,stroke:#6366f1
```

**Step by step:**

1. `generator()` creates a channel and starts a goroutine.
2. The goroutine produces values and sends them into the channel.
3. `generator()` returns the channel immediately.
4. The caller reads values one at a time, at its own pace.
5. When done, the goroutine closes the channel (signals "no more values").

---

## Code shape

Every generator follows the same structure:

```go
func generate(params ...any) <-chan T {
    ch := make(chan T)
    go func() {
        defer close(ch)   // always close when production ends
        for ... {
            ch <- value   // produce one value at a time
        }
    }()
    return ch             // caller reads from this
}
```

---

## Stopping an infinite generator

If a generator runs forever (Fibonacci, event stream), you must give it a stop signal or the goroutine will **leak** (block forever trying to send with no reader).

The idiomatic Go approach is `context.Context`:

```mermaid
sequenceDiagram
    participant Caller
    participant Gen as generator goroutine
    participant Ch as channel

    Caller->>Gen: ctx, cancel := context.WithCancel(...)
    Caller->>Gen: ch := generate(ctx)
    Gen-->>Ch: ch <- value (loop)
    Ch-->>Caller: v := <-ch (read some values)
    Caller->>Gen: cancel()
    Note over Gen: ctx.Done() fires
    Gen->>Ch: close(ch)
    Note over Caller: range ch ends cleanly
```

---

## Lazy vs eager comparison

| Eager (slice) | Lazy (generator) |
|---------------|-----------------|
| Computes all values upfront | Computes one value at a time |
| All values in memory at once | Only one value in the channel |
| Must finish before caller starts | Caller starts immediately |
| Bad for large or infinite sequences | Handles infinite sequences fine |

---

## When to use

- Generating a sequence lazily: Fibonacci, prime numbers, file lines.
- Infinite or very large sequences where you only need N values.
- Adapting a poll-based source (DB cursor, queue) into a channel stream.
- Separating data production logic from data processing logic.

---

## What to avoid

**Do not use `time.After()` inside a generator loop.** It creates a new timer and channel on every call. The old timer is not garbage-collected until it fires, so you leak memory.

```go
// WRONG
for {
    time.After(1 * time.Second)   // timer leaks!
    ch <- value
}

// CORRECT
t := time.NewTicker(1 * time.Second)
defer t.Stop()
for {
    <-t.C
    ch <- value
}
```

Do not forget to `close(ch)` when done. Without it, any `range` on the channel hangs forever.

---

## How to run

```bash
# General example (Fibonacci, countdown, context cancel)
go run ./concurrency/generative/generator/

# Real-world example (message queue simulation)
go run ./concurrency/generative/generator/message_queue/
```
