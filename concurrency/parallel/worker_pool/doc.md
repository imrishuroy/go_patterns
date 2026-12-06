# Worker Pool

## What is it?

A worker pool maintains a **fixed number of goroutines** (workers) that process jobs from a shared queue. The number of goroutines stays constant regardless of how many jobs arrive. This bounds resource use while keeping workers busy.

---

## How it works

```mermaid
flowchart LR
    Producer -->|send jobs| Q["Job Queue\n(buffered channel)"]

    Q --> W1[Worker 1]
    Q --> W2[Worker 2]
    Q --> W3[Worker 3]
    Q --> WN[Worker N]

    W1 -->|result| R["Results\n(buffered channel)"]
    W2 -->|result| R
    W3 -->|result| R
    WN -->|result| R

    R --> Consumer

    style Q fill:#fef3c7,stroke:#d97706
    style R fill:#f0f4ff,stroke:#6366f1
```

---

## Setup sequence

```mermaid
sequenceDiagram
    participant Main
    participant Jobs as Jobs Channel
    participant Workers as N Worker Goroutines
    participant Results as Results Channel

    Main->>Workers: start N goroutines (range jobs)
    Main->>Jobs: send all jobs
    Main->>Jobs: close(jobs) -- signals workers: no more jobs
    Workers->>Results: process jobs, send results
    Note over Workers: workers exit range loop when jobs is drained
    Note over Main: range results starts here (blocks waiting for results)
    par goroutine
        Workers->>Workers: wg.Wait() -- all workers done
        Workers->>Results: close(results)
    end
    Note over Main: range results exits when results is closed
```

---

## Choosing the pool size

```mermaid
flowchart LR
    Q{Work type?}
    Q -->|I/O-bound\nHTTP, DB, file| IO["10-50 workers\nWorkers wait on I/O\nMore workers = better throughput"]
    Q -->|CPU-bound\nencryption, hashing| CPU["runtime.NumCPU() workers\nMore workers than cores = overhead\nEach worker should own one core"]
```

---

## Backpressure

If the producer is faster than workers, the jobs channel fills up and the producer blocks automatically. This is natural backpressure with no extra code needed.

```
Producer sends fast:   [job][job][job][job][job] --> BLOCKED (buffer full)
Workers slowly consume:                             [result] [result] ...
Producer unblocks:     [job][job] ...
```

Using a **buffered** jobs channel allows the producer to run ahead by buffer-size jobs without blocking on every send.

---

## Worker pool vs spawning one goroutine per job

| One goroutine per job | Worker pool |
|-----------------------|-------------|
| Goroutines grow without bound | Fixed goroutine count |
| High memory under load | Predictable memory |
| GC pressure from many goroutines | Low GC pressure |
| Simple to write | Slightly more setup |

Under load, spawning one goroutine per job can create thousands of goroutines, leading to high memory and slow GC. A worker pool prevents this.

---

## When to use

- **Rate-limiting goroutines.** When you need to cap the number of concurrently running goroutines to avoid overwhelming memory, CPU, or database connections.
- **Batch processing.** Processing a queue of independent but resource-intensive tasks: image resizing, file parsing, record transforms.
- **Parallel I/O or network calls.** Fetching from multiple URLs, calling external APIs, or reading many files concurrently -- while keeping simultaneous connections bounded.
- **Controlled concurrency in server applications.** Prevents resource exhaustion in high-throughput services by capping the number of tasks handled at once instead of spawning a goroutine per request.
- **CPU-bound or long-running workloads.** Data transformations, encryption, or simulations where you want to keep CPU cores saturated without over-subscribing.
- **Background job queues.** Email sending, message processing, or any queue-drain loop where tasks arrive continuously and you want steady, bounded throughput.

---

## Alternatives

- **Semaphore.** Use a buffered channel as a counting semaphore when you want to limit concurrency without a persistent goroutine pool. Workers are created per-job and block on `sem <- struct{}{}` before doing work. Simpler for cases where jobs arrive rarely or sporadically. See `concurrency/synchronization/semaphore/`.

- **`errgroup` with `SetLimit`.** `golang.org/x/sync/errgroup` supports `g.SetLimit(n)` to cap concurrent goroutines and `g.Go(fn)` to submit work. It automatically propagates the first error and cancels a shared context. Best when you need error handling and cancellation built in and don't need an explicit results channel.

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(10) // at most 10 goroutines running at once
for _, url := range urls {
    url := url
    g.Go(func() error {
        return fetch(ctx, url)
    })
}
if err := g.Wait(); err != nil {
    log.Fatal(err)
}
```

---

## What to avoid

- **Close the jobs channel only after all jobs are sent.** Workers use `range` on jobs; they exit when it closes. If you close early, some jobs are dropped silently.

- **Close the results channel only after all workers finish.** Use a `sync.WaitGroup` and close results in a separate goroutine after `wg.Wait()`.

- **Do not make the jobs channel unbuffered when the producer is bursty.** The producer will block on every job, reducing parallelism.

---

## How to run

```bash
go run ./concurrency/parallel/worker_pool/
```
