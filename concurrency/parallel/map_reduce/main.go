package main

import (
	"fmt"
	"runtime"
	"sync"
)

// mapPhase spawns one goroutine per chunk.
// Each goroutine computes the sum of its chunk and sends it to out.
// The channel is closed after all goroutines finish.
func mapPhase(data []int) <-chan int {
	numWorkers := runtime.NumCPU()
	chunkSize := (len(data) + numWorkers - 1) / numWorkers // ceiling division

	out := make(chan int, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < len(data); i += chunkSize {
		end := min(i+chunkSize, len(data))
		chunk := data[i:end] // each goroutine gets its own slice window

		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sum := 0
			for _, v := range chunk {
				sum += v
			}
			fmt.Printf("  [map] chunk %v -> partial sum %d\n", chunk, sum)
			out <- sum
		}(chunk)
	}

	// Close the channel once all workers have sent their partial result.
	// The reduce phase ranges over out and exits when it is closed.
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// reducePhase aggregates all partial sums from the map phase.
func reducePhase(partials <-chan int) int {
	total := 0
	for partial := range partials {
		total += partial
	}
	return total
}

func main() {
	// Build input: [1, 2, 3, ..., 20]
	data := make([]int, 20)
	for i := range data {
		data[i] = i + 1
	}

	// Expected total: 1+2+...+20 = 210
	expected := len(data) * (len(data) + 1) / 2
	fmt.Printf("input: %v\n", data)
	fmt.Printf("expected sum: %d\n\n", expected)

	fmt.Printf("--- map phase (%d workers) ---\n", runtime.NumCPU())
	partials := mapPhase(data)

	// reducePhase ranges until the channel is closed. The channel closes only
	// after all map goroutines finish (via wg.Wait in mapPhase). So by the time
	// reducePhase returns, all [map] lines above will have already been printed.
	total := reducePhase(partials)

	fmt.Printf("\n--- reduce phase ---\n")
	fmt.Printf("combined %d partial sums -> final sum: %d (expected: %d)\n", runtime.NumCPU(), total, expected)
}
