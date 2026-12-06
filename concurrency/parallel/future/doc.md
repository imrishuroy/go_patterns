# Future (Promise)

## What is it?

A Future starts a computation in a **background goroutine** and immediately returns a handle to the eventual result. The caller can continue doing other work and retrieve the result later -- blocking only at the moment it is actually needed.

In Go, a Future is naturally expressed as a **channel with a buffer of 1**. The goroutine writes its result into the channel when it finishes. The caller reads from the channel when it needs the value.

---

## How it works

```mermaid
flowchart LR
    A[Start Task] --> B["Initiate Future\ngo func() { ch <- result }"]
    B --> C["Do Task\n(in goroutine)"]
    B --> D["Continue other work\n(in caller)"]
    C --> E["Future holds result\n(buffered channel)"]
    D --> F["Get Result\n<-future (blocks if not ready)"]
    E --> F
    F --> G[Done]

    style E fill:#fef9c3,stroke:#ca8a04
    style B fill:#f0f4ff,stroke:#6366f1
```

The goroutine writes to a buffered channel of size 1. This means the goroutine never blocks even if the caller has not read the result yet. The caller blocks only at `<-future` -- and only if the result is not ready yet.

```
Time:        0ms          100ms        200ms
Caller:      launch A --> other work --> <-futureA (ready instantly)
                      --> launch B              --> <-futureB (ready)
Goroutine A: -----[compute]-------> write result
Goroutine B:         -----[compute]------> write result
```

---

## When to use

- **Deferred computation.** You know you will need a result later but do not want to block now. Start it early and read it when needed.
- **Concurrent I/O.** Fire off multiple network requests, file reads, or DB queries in parallel and collect results when all are done.
- **Parallel independent tasks.** Two or more tasks have no dependency on each other; run them side-by-side.
- **Avoiding sequential waits.** Without futures, `a := fetch(); b := fetch()` runs sequentially. With futures, both fetches start immediately.

---

## What to avoid

- **Unbuffered channels as futures.** If the goroutine writes to an unbuffered channel and the caller is not ready to read, the goroutine blocks forever -- defeating the purpose. Always use a buffer of 1.
- **Reading the future more than once.** A channel with buffer 1 delivers the value only once.
- **Ignoring errors.** The future should carry both a value and an error. Use a struct or two channels.

---

## How to run

```bash
go run ./concurrency/parallel/future/
```
