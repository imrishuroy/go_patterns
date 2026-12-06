package main

import (
	"fmt"
	"math/rand"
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

// fanOut starts numWorkers goroutines, all reading from the same input channel.
// Because channels in Go are concurrent-safe, only one goroutine receives each value.
// Workers naturally compete, and idle workers pick up work immediately.
func fanOut(input <-chan job, numWorkers int) []<-chan result {
	outputs := make([]<-chan result, numWorkers)
	for i := 0; i < numWorkers; i++ {
		outputs[i] = startWorker(i, input)
	}
	return outputs
}

// startWorker starts one goroutine that reads from input, processes each job,
// and sends the result to its own output channel.
// When input closes and is drained, the goroutine exits and closes its output.
func startWorker(id int, input <-chan job) <-chan result {
	out := make(chan result)
	go func() {
		defer close(out) // signal downstream that this worker is done
		for j := range input {
			// Simulate variable-duration work (I/O, computation, etc.)
			// Workers do not all finish at the same rate, which is realistic.
			time.Sleep(time.Duration(rand.Intn(80)+20) * time.Millisecond)
			out <- result{
				jobID:  j.id,
				input:  j.input,
				output: j.input * j.input,
				worker: id,
			}
		}
	}()
	return out
}

// fanIn merges the per-worker result channels into one stream.
// This is the fan-in half of the fan-out/fan-in pattern.
func fanIn(outputs []<-chan result) <-chan result {
	merged := make(chan result)
	var wg sync.WaitGroup
	wg.Add(len(outputs))

	for _, ch := range outputs {
		go func(c <-chan result) {
			defer wg.Done()
			for r := range c {
				merged <- r
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

func main() {
	const numJobs = 12
	const numWorkers = 3

	// Buffer size equals numJobs so the producer can send all jobs
	// without waiting for workers to consume them one by one.
	// Workers then drain the channel at their own pace.
	input := make(chan job, numJobs)
	for i := 0; i < numJobs; i++ {
		input <- job{id: i, input: i + 1}
	}
	close(input) // closing after all jobs are queued tells workers: no more jobs

	start := time.Now()
	fmt.Printf("fan-out: %d jobs across %d workers\n\n", numJobs, numWorkers)

	outputs := fanOut(input, numWorkers)
	results := fanIn(outputs) // collect all worker results into one channel

	jobsPerWorker := make(map[int]int)
	for r := range results {
		fmt.Printf("  job %2d: input=%-3d  output=%-6d  worker=%d\n",
			r.jobID, r.input, r.output, r.worker)
		jobsPerWorker[r.worker]++
	}

	fmt.Printf("\ncompleted in %dms\n", time.Since(start).Milliseconds())
	// Iterate in order so output is consistent across runs.
	for i := 0; i < numWorkers; i++ {
		fmt.Printf("  worker %d handled %d jobs\n", i, jobsPerWorker[i])
	}
}
