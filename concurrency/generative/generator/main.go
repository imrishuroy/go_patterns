package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	fibs()
	countdown()
	withCancellation()
}

// fibs reads the first 10 Fibonacci numbers from an infinite generator.
// The generator goroutine is stopped via context cancellation -- no goroutine leak.
func fibs() {
	fmt.Println("=== Fibonacci Generator ===")

	// WithCancel gives us a cancel function. When we call cancel(), the
	// ctx.Done() channel closes, which the goroutine inside fibonacci() uses
	// as its stop signal.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // stops the goroutine when fibs() returns

	ch := fibonacci(ctx)
	for i := 0; i < 10; i++ {
		fmt.Printf("  fib(%d) = %d\n", i, <-ch)
	}
	// defer cancel() fires here -> goroutine exits -> ch is closed
}

// fibonacci produces Fibonacci numbers indefinitely until ctx is cancelled.
// It uses a select so the goroutine can respond to cancellation even when
// the caller is not reading (which would otherwise block the send forever).
func fibonacci(ctx context.Context) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		a, b := 0, 1
		for {
			select {
			case <-ctx.Done():
				return // stop signal received
			case ch <- a: // send the next Fibonacci number
				a, b = b, a+b
			}
		}
	}()
	return ch
}

// countdown generates a finite decreasing sequence.
// The goroutine exits naturally when the loop ends, so no cancel is needed.
func countdown() {
	fmt.Println("\n=== Countdown Generator ===")

	// range on a channel reads until the channel is closed.
	// countFrom closes ch when the loop finishes, so range exits cleanly.
	for v := range countFrom(5, 1) {
		fmt.Printf("  %d\n", v)
	}
	fmt.Println("  done")
}

// countFrom emits integers from start down to end (inclusive), then closes.
func countFrom(start, end int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch) // close signals the caller's range loop to stop
		for i := start; i >= end; i-- {
			ch <- i
		}
	}()
	return ch
}

// withCancellation shows a time-based generator that stops automatically
// when a context deadline expires. This is the production pattern for
// generators driven by an external event source (queues, streams, tickers).
func withCancellation() {
	fmt.Println("\n=== Generator with Context Timeout ===")

	// The generator will stop after 350ms regardless of anything else.
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	ch := ticker(ctx, 100*time.Millisecond)

	// range exits when ctx expires and the goroutine closes ch.
	for v := range ch {
		fmt.Printf("  tick: %d\n", v)
	}
	fmt.Println("  generator stopped (context expired)")
}

// ticker emits an incrementing counter at a fixed interval.
// It uses time.NewTicker (not time.After) to avoid per-call timer allocations.
func ticker(ctx context.Context, interval time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		t := time.NewTicker(interval)
		defer t.Stop() // always stop the ticker to free its resources
		i := 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C: // fires every interval
				ch <- i
				i++
			}
		}
	}()
	return ch
}
