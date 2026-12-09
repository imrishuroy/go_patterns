package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
)

// Effector is any function that performs a side-effectful operation and returns a result.
// Using a named function type makes the Retry signature self-documenting.
type Effector func(ctx context.Context) (string, error)

// Retry wraps an Effector to re-invoke it up to `retries` times on failure.
// A delay between attempts gives the downstream service time to recover.
// Without the delay, rapid retries can amplify load on an already struggling service.
func Retry(effector Effector, retries int, delay time.Duration) Effector {
	return func(ctx context.Context) (string, error) {
		for r := 0; ; r++ {
			response, err := effector(ctx)
			if err == nil || r >= retries {
				return response, err
			}

			log.Printf("attempt %d/%d failed: %v; retrying in %v", r+1, retries, err, delay)

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				// Respect context cancellation so the retry loop does not outlive the caller.
				return "", ctx.Err()
			}
		}
	}
}

var attemptCount int

// simulateTransientFailure models a service that is temporarily unavailable.
// It fails on the first two calls and succeeds on the third.
func simulateTransientFailure(ctx context.Context) (string, error) {
	attemptCount++
	if attemptCount <= 2 {
		return "", fmt.Errorf("service unavailable (attempt %d)", attemptCount)
	}
	return fmt.Sprintf("success on attempt %d", attemptCount), nil
}

func main() {
	r := Retry(simulateTransientFailure, 5, 150*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := r(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("timed out waiting for service to recover")
		return
	}
	if err != nil {
		fmt.Printf("all retries exhausted: %v\n", err)
		return
	}
	fmt.Printf("result: %s\n", result)
}
