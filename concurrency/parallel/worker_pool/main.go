package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

type job struct {
	id    int
	input int
}

type result struct {
	jobID  int
	input  int
	output int
	worker int
}

func main() {
	const numJobs = 20
	numWorkers := runtime.NumCPU() // good starting point for CPU-bound work

	// Both channels are buffered so that the producer and workers do not
	// have to wait for each other at every step.
	jobs := make(chan job, numJobs)      // producer can queue all jobs upfront
	results := make(chan result, numJobs) // workers can send without waiting for consumer

	fmt.Printf("worker pool: %d workers, %d jobs\n\n", numWorkers, numJobs)

	// Step 1: start workers before sending any jobs.
	// Workers block on "range jobs" until a job arrives.
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			// range exits when jobs is closed AND drained.
			// This is how workers know there is no more work.
			for j := range jobs {
				time.Sleep(time.Duration(rand.Intn(80)+20) * time.Millisecond)
				results <- result{
					jobID:  j.id,
					input:  j.input,
					output: j.input * j.input,
					worker: workerID,
				}
			}
		}(i)
	}

	// Step 2: send all jobs into the buffered channel, then close it.
	// Workers will process the queued jobs and exit when the channel is empty.
	for i := 0; i < numJobs; i++ {
		jobs <- job{id: i, input: i + 1}
	}
	close(jobs) // signal to all workers: no more jobs after the buffer is drained

	// Step 3: close results after all workers finish.
	// This must be in a separate goroutine because the range below
	// needs results to close before it can exit, and wg.Wait() can only
	// complete after workers send all results. Without this goroutine
	// we would have a deadlock.
	go func() {
		wg.Wait()
		close(results)
	}()

	// Step 4: collect all results. range exits when results is closed.
	jobsPerWorker := make(map[int]int)
	for r := range results {
		fmt.Printf("  job %2d: input=%-3d  output=%-6d  worker=%d\n",
			r.jobID, r.input, r.output, r.worker)
		jobsPerWorker[r.worker]++
	}

	fmt.Printf("\njobs per worker:\n")
	for i := 0; i < numWorkers; i++ {
		fmt.Printf("  worker %d: %d jobs\n", i, jobsPerWorker[i])
	}
}
