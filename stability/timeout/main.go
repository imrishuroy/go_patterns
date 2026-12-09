package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// withContextTimeout demonstrates context.WithTimeout cancelling a slow operation.
// context.WithTimeout is the idiomatic Go approach: the context propagates through
// the call stack and can cancel nested HTTP requests, DB queries, and RPC calls
// without each layer needing to implement its own timer.
func withContextTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel() // always cancel to release the timer goroutine even if we return early

	result, err := slowOperation(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("withContextTimeout: timed out after 200ms")
		return
	}
	fmt.Printf("withContextTimeout: result=%q\n", result)
}

// withSelectTimer demonstrates select + time.After enforcing a deadline.
// Unlike context.WithTimeout, this does not propagate cancellation into the
// work function. Use it only for goroutines you launch yourself that do not
// accept a context parameter.
func withSelectTimer() {
	done := make(chan string, 1) // buffered so the goroutine can send even if we timed out

	go func() {
		time.Sleep(500 * time.Millisecond) // simulate slow work
		done <- "result"
	}()

	select {
	case result := <-done:
		fmt.Printf("withSelectTimer: result=%q\n", result)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("withSelectTimer: timed out after 200ms")
		// Note: the goroutine above is still running. If the channel were unbuffered,
		// it would leak because there is no receiver. The buffered channel avoids that.
	}
}

// slowOperation simulates work that takes 500ms but respects context cancellation.
func slowOperation(ctx context.Context) (string, error) {
	select {
	case <-time.After(500 * time.Millisecond):
		return "result", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	fmt.Println("--- Example 1: context.WithTimeout (operation exceeds deadline) ---")
	withContextTimeout()

	fmt.Println("\n--- Example 2: select with time.After (operation exceeds deadline) ---")
	withSelectTimer()

	fmt.Println("\n--- Example 3: operation completes before deadline ---")
	// slowOperation takes 500ms; with a 1s deadline it completes successfully.
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	result, err := slowOperation(ctx)
	if err != nil {
		fmt.Printf("unexpected error: %v\n", err)
	} else {
		fmt.Printf("completed before deadline: result=%q\n", result)
	}
}
