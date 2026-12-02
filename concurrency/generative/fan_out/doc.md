# Fan-Out Pattern

## What is it?

Fan-Out **distributes work from one input channel across multiple worker goroutines**. Each item of work goes to exactly **one** worker. Workers compete to receive the next available item from the shared channel.

This is different from broadcast (where every consumer gets every message). Here, each job is processed by only one worker.

---

## How it works

```mermaid
flowchart LR
    Input["Input Channel\n[job1][job2][job3][job4][job5]"] --> W1[Worker 1]
    Input --> W2[Worker 2]
    Input --> W3[Worker 3]

    W1 -->|result| Results
    W2 -->|result| Results
    W3 -->|result| Results

    style Input fill:#fef3c7,stroke:#d97706
    style Results fill:#f0f4ff,stroke:#6366f1
```

Workers all read from the **same** input channel. Because Go channels are concurrent-safe, only one goroutine receives each value. Workers naturally compete, and idle workers pick up work immediately.

---

## Job distribution (non-deterministic)

```
Job queue:  [1][2][3][4][5][6][7][8][9][10][11][12]

Worker 1 picks up:  1, 4, 9, 12         (whichever jobs arrive when it is free)
Worker 2 picks up:  2, 5, 7, 10
Worker 3 picks up:  3, 6, 8, 11

Distribution is natural load balancing, NOT round-robin.
Faster workers pick up more jobs automatically.
```

---

## Code shape

```go
func fanOut(input <-chan Job, numWorkers int) []<-chan Result {
    outputs := make([]<-chan Result, numWorkers)
    for i := 0; i < numWorkers; i++ {
        outputs[i] = startWorker(input)   // each reads from same input
    }
    return outputs
}

func startWorker(input <-chan Job) <-chan Result {
    out := make(chan Result)
    go func() {
        defer close(out)
        for job := range input {    // blocks until a job is available
            out <- process(job)
        }
        // goroutine exits when input closes and is drained
    }()
    return out
}
```

---

## Choosing the number of workers

```mermaid
flowchart LR
    Q{Work type?}
    Q -->|I/O-bound\nHTTP, DB, file| IO["Start with 10-50 workers\nWorkers spend most time waiting\nMore workers = better throughput"]
    Q -->|CPU-bound\nencryption, compression| CPU["Start with runtime.NumCPU()\nMore workers than cores = overhead"]
```

---

## Fan-Out + Fan-In together

Fan-Out alone is half the picture. You need Fan-In to collect results:

```mermaid
flowchart LR
    In[Input] -->|fan-out| W1[Worker 1]
    In -->|fan-out| W2[Worker 2]
    In -->|fan-out| W3[Worker 3]
    W1 -->|fan-in| Out[Results]
    W2 -->|fan-in| Out
    W3 -->|fan-in| Out
```

---

## When to use

- Parallelizing I/O-bound tasks: HTTP requests, file reads, DB queries.
- Processing a large queue with multiple workers.
- Web scraping: each worker fetches a different URL.
- Image or video processing across multiple files.
- Batch jobs: transform and save thousands of records in parallel.

---

## What to avoid

- **Close the input channel only after all jobs are sent.** If you close early, some workers exit before receiving all jobs.
- **Fan-Out needs Fan-In** to collect results. Otherwise you need a shared structure with a mutex.
- **Do not spawn one goroutine per job without a bound.** Under load, thousands of goroutines waste memory and slow down the GC. Use a fixed pool instead.

---

## How to run

```bash
# General example (12 jobs across 3 workers)
go run ./concurrency/generative/fan_out/

# Real-world example (parallel web scraping)
go run ./concurrency/generative/fan_out/web_scraper/
```
