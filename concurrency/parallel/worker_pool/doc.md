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

- Processing a large batch of jobs (images, files, DB records).
- Limiting concurrent outbound requests (HTTP calls, emails).
- Any producer/consumer pattern where unbounded goroutines are unsafe.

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
