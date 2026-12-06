# Queuing

## What is it?

Queuing limits how many goroutines run concurrently by using a **buffered channel as a semaphore**. Each goroutine acquires a slot before starting work and releases it when done. If all slots are taken, the caller blocks until one is free.

This separates the submission of work from its execution and prevents resource exhaustion under high load.

---

## How it works

```mermaid
flowchart TD
    A[Generate Tasks] --> B["Acquire Semaphore Slot\nqueue <- struct{}{}"]
    B --> C

    subgraph Goroutine
        C[Start Goroutine] --> D[Process Task]
        D --> E["Release Semaphore Slot\n<-queue"]
    end

    E --> F["Wait for All Tasks\nwg.Wait"]
    F --> G[Processing Complete]

    style Goroutine fill:#fefce8,stroke:#ca8a04
```

The buffered channel has capacity N (the concurrency limit). Sending to it acquires a slot; receiving from it releases one. When the channel is full, the sender blocks until a slot opens up.

```
Slots available (N=3):  [_][_][_]
Task 1 arrives:         [X][_][_]   -- goroutine 1 starts
Task 2 arrives:         [X][X][_]   -- goroutine 2 starts
Task 3 arrives:         [X][X][X]   -- goroutine 3 starts
Task 4 arrives:         BLOCKS      -- waits until a slot frees
Task 1 finishes:        [X][X][_]   -- task 4 unblocks, starts
```

---

## When to use

- **Throttling concurrency.** When you need to limit the number of concurrent goroutines to avoid overwhelming resources.
- **Rate limiting I/O.** For controlling concurrent API calls, database queries, or file reads.
- **Preventing resource exhaustion.** Ensures the system does not spawn too many goroutines and exhaust memory or CPU.
- **Decoupling producers and consumers.** The main loop submits work at its own pace while the semaphore enforces a throughput ceiling.
- **Lightweight alternative to a worker pool.** When you do not need persistent goroutines -- each task spins up its own goroutine, bounded by the semaphore.

---

## Queuing vs Worker Pool

| | Queuing (semaphore) | Worker Pool |
|--|--|--|
| **Goroutines** | Created per task, bounded by semaphore | Fixed set, reused |
| **Setup** | Minimal -- one buffered channel | More -- jobs + results channels, WaitGroup |
| **Best for** | Sporadic tasks, variable durations | High-throughput batch jobs |
| **Overhead** | Small goroutine creation cost per task | Goroutines always alive, waiting |

---

## What to avoid

- **Forgetting to release the slot.** Always release (`<-queue`) in a `defer` or at the end of the goroutine. A leaked slot permanently shrinks the available concurrency.
- **Acquiring inside the goroutine.** If you send to the semaphore channel inside `go func()`, you have already spawned the goroutine -- the limit is not enforced. Acquire BEFORE launching.
- **Closing the semaphore channel.** The channel is not a signal; it is a resource pool. Close it only after all goroutines finish.

---

## How to run

```bash
go run ./concurrency/parallel/queuing/
```
