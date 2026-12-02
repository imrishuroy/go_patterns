package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	basicBuffer()
	drainAfterClose()
	burstyProducer()
	semaphorePattern()
}

// basicBuffer shows that sends do not block until the buffer is full.
// All three sends complete immediately because the buffer has space for them.
func basicBuffer() {
	fmt.Println("=== Basic Buffer (capacity 3) ===")

	// make(chan T, N) creates a buffered channel with capacity N.
	ch := make(chan int, 3)

	ch <- 1
	ch <- 2
	ch <- 3
	// At this point the buffer is full: len=3, cap=3.
	// The next send (ch <- 4) would block until someone reads.
	fmt.Printf("sent 3 items without blocking  len=%d  cap=%d\n", len(ch), cap(ch))

	fmt.Println("received:", <-ch) // 1
	fmt.Println("received:", <-ch) // 2
	fmt.Println("received:", <-ch) // 3
}

// drainAfterClose shows that buffered values are still readable after close.
// Closing does NOT discard the buffer. range drains all buffered values
// and then stops once the channel is both closed and empty.
func drainAfterClose() {
	fmt.Println("\n=== Drain After Close ===")

	ch := make(chan int, 3)
	ch <- 10
	ch <- 20
	ch <- 30
	close(ch) // safe to close: the channel is not nil, and not already closed

	// range reads 10, 20, 30, then stops (channel is closed and empty).
	for v := range ch {
		fmt.Println("  drained:", v)
	}
	fmt.Println("  channel closed and empty")
}

// burstyProducer shows decoupling: the producer can run ahead of the consumer
// by up to the buffer size without blocking on every send.
func burstyProducer() {
	fmt.Println("\n=== Bursty Producer (buffer 5) ===")

	ch := make(chan int, 5)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		defer close(ch)
		for i := 1; i <= 10; i++ {
			ch <- i
			// len(ch) may be lower than expected if the consumer reads
			// between this send and the len call. That is fine: it just means
			// the consumer is keeping up. The count is approximate, not exact.
			fmt.Printf("  produced %2d  (buffer: %d/%d)\n", i, len(ch), cap(ch))
		}
	}()

	go func() {
		defer wg.Done()
		for v := range ch {
			time.Sleep(80 * time.Millisecond) // slower consumer
			fmt.Printf("           consumed %d\n", v)
		}
	}()

	wg.Wait()
}

// semaphorePattern shows a buffered channel used as a semaphore.
// A semaphore of size N means at most N goroutines run a section concurrently.
// Sending acquires a slot. Receiving releases it.
// See concurrency/synchronization/semaphore for a full explanation.
func semaphorePattern() {
	fmt.Println("\n=== Semaphore Pattern (max 2 concurrent) ===")

	// Capacity 2 means at most 2 goroutines can be in the critical section.
	sem := make(chan struct{}, 2)
	var wg sync.WaitGroup

	for i := 1; i <= 6; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			sem <- struct{}{}        // acquire: blocks if 2 goroutines are already running
			defer func() { <-sem }() // release: runs when this goroutine exits

			fmt.Printf("  goroutine %d: running\n", id)
			time.Sleep(150 * time.Millisecond)
			fmt.Printf("  goroutine %d: done\n", id)
		}(i)
	}

	wg.Wait()
}
