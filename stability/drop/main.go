package main

import (
	"fmt"
	"sync"
	"time"
)

// bufferSize controls how much burst traffic the consumer can absorb before drops occur.
// Increasing it reduces drops under load but increases memory usage and can mask
// a consumer that is permanently too slow.
const bufferSize = 5

func main() {
	ch := make(chan int, bufferSize)

	// Consumer processes one item every 50ms.
	// It runs in a separate goroutine to simulate a slow downstream.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for item := range ch {
			fmt.Printf("  consumer: processed %d\n", item)
			time.Sleep(50 * time.Millisecond)
		}
		fmt.Println("  consumer: done")
	}()

	// Producer sends 20 items as fast as possible (burst mode).
	// The consumer can only keep up if the buffer absorbs the difference;
	// once the buffer is full, the select default branch discards the item
	// rather than blocking the producer goroutine.
	sent, dropped := 0, 0
	for i := 1; i <= 20; i++ {
		select {
		case ch <- i:
			fmt.Printf("  producer: queued  %2d\n", i)
			sent++
		default:
			// Drop rather than block: blocking here would stall the producer,
			// which may be a hot path that cannot afford to wait.
			fmt.Printf("  producer: dropped %2d (buffer full)\n", i)
			dropped++
		}
	}
	close(ch)

	fmt.Printf("\n  queued: %d  dropped: %d  buffer capacity: %d\n", sent, dropped, bufferSize)

	// Wait for the consumer to finish draining the buffer before exiting.
	wg.Wait()
}
