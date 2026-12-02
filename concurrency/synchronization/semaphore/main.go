package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	limitConcurrency()
	withContextCancellation()
}

// limitConcurrency shows 10 goroutines where only 3 can run at a time.
// Without the semaphore, all 10 would start simultaneously and all finish
// in ~200ms. With semaphore(3), they run in batches: ceil(10/3) * 200ms = ~800ms.
// The tradeoff is deliberate: we limit concurrency to protect a shared resource.
func limitConcurrency() {
	fmt.Println("=== Semaphore: 10 goroutines, max 3 concurrent ===")

	const numGoroutines = 10
	const maxConcurrent = 3

	sem := NewSemaphore(maxConcurrent)
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Acquire blocks if 3 goroutines are already running.
			// This is the "wait in line" step.
			sem.Acquire()
			defer sem.Release() // always release, even if the work panics

			fmt.Printf("  [+%3dms] goroutine %2d: start\n",
				time.Since(start).Milliseconds(), id)

			time.Sleep(200 * time.Millisecond) // simulate DB query or HTTP call

			fmt.Printf("  [+%3dms] goroutine %2d: done\n",
				time.Since(start).Milliseconds(), id)
		}(i)
	}

	wg.Wait()
	fmt.Printf("total time: %dms\n\n", time.Since(start).Milliseconds())
}

// withContextCancellation shows how to avoid a goroutine blocking forever
// when it cannot acquire a slot. If the context expires or is cancelled,
// AcquireCtx returns an error instead of waiting indefinitely.
func withContextCancellation() {
	fmt.Println("=== Semaphore with Context Cancellation ===")

	sem := NewSemaphore(2)

	// Manually fill both slots to simulate a fully loaded system.
	sem.Acquire()
	sem.Acquire()
	fmt.Println("semaphore full (2/2 slots taken)")

	// Give the waiting goroutine only 100ms to acquire a slot.
	// After 100ms, AcquireCtx returns context.DeadlineExceeded.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("goroutine: waiting for a slot...")
		if err := sem.AcquireCtx(ctx); err != nil {
			// The goroutine gives up instead of blocking forever.
			fmt.Println("goroutine: gave up waiting:", err)
			return
		}
		defer sem.Release()
		fmt.Println("goroutine: acquired slot, doing work")
	}()

	// Release slots after the goroutine's deadline has already passed.
	time.Sleep(200 * time.Millisecond)
	sem.Release()
	sem.Release()

	wg.Wait()
}

// Semaphore limits concurrent goroutine access using a buffered channel.
// A send acquires a slot. A receive releases it.
type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(n int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, n)}
}

// Acquire blocks until a slot is available.
func (s *Semaphore) Acquire() {
	s.ch <- struct{}{}
}

// AcquireCtx blocks until a slot is available or ctx is cancelled.
// Returns ctx.Err() if the context expires before a slot opens up.
func (s *Semaphore) AcquireCtx(ctx context.Context) error {
	select {
	case s.ch <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Release frees a slot, allowing one blocked Acquire call to proceed.
func (s *Semaphore) Release() {
	<-s.ch
}
