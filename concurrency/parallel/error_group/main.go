package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

// --- Part 1: without context ---
// All goroutines run to completion. The first non-nil error is returned by Wait().

func withoutContext() {
	fmt.Println("=== errgroup without context ===")
	fmt.Println("All goroutines run to completion even if one fails.")
	fmt.Println()

	var g errgroup.Group

	for i := 1; i <= 4; i++ {
		id := i
		g.Go(func() error {
			time.Sleep(time.Duration(id*50) * time.Millisecond)

			if id == 2 {
				fmt.Printf("  goroutine %d: failed\n", id)
				return fmt.Errorf("goroutine %d: simulated error", id)
			}

			fmt.Printf("  goroutine %d: done\n", id)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		fmt.Printf("\nresult: first error = %v\n", err)
	} else {
		fmt.Println("\nresult: all goroutines succeeded")
	}
}

// --- Part 2: with context ---
// The first failure cancels the shared context. Other goroutines should
// check ctx.Done() and stop early.

func withContext() {
	fmt.Println("\n=== errgroup with context ===")
	fmt.Println("First failure cancels the context; others stop early.")
	fmt.Println()

	g, ctx := errgroup.WithContext(context.Background())

	for i := 1; i <= 4; i++ {
		id := i
		g.Go(func() error {
			// Use NewTimer so the timer is stopped if we exit via ctx.Done().
			// time.After would leave a timer goroutine alive until it fires.
			t := time.NewTimer(time.Duration(id*80) * time.Millisecond)
			defer t.Stop()

			select {
			case <-ctx.Done():
				// Another goroutine already failed; stop early.
				fmt.Printf("  goroutine %d: cancelled\n", id)
				return ctx.Err()
			case <-t.C:
			}

			if id == 1 {
				fmt.Printf("  goroutine %d: failed\n", id)
				return fmt.Errorf("goroutine %d: simulated error", id)
			}

			fmt.Printf("  goroutine %d: done\n", id)
			return nil
		})
	}

	err := g.Wait()
	if errors.Is(err, context.Canceled) || err != nil {
		fmt.Printf("\nresult: %v\n", err)
	}
}

// --- Part 3: SetLimit ---
// Cap concurrent goroutines to avoid overwhelming downstream services.

func withLimit() {
	fmt.Println("\n=== errgroup with SetLimit(2) ===")
	fmt.Println("At most 2 goroutines run at a time; others wait for a slot.")
	fmt.Println()

	var g errgroup.Group
	g.SetLimit(2) // at most 2 goroutines run simultaneously

	for i := 1; i <= 6; i++ {
		id := i
		g.Go(func() error {
			fmt.Printf("  goroutine %d: start\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("  goroutine %d: done\n", id)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		fmt.Printf("error: %v\n", err)
	} else {
		fmt.Println("\nall done")
	}
}

func main() {
	withoutContext()
	withContext()
	withLimit()
}
