package main

import (
	"fmt"
	"time"
)

// result carries both the value and any error from the async computation.
type result struct {
	value string
	err   error
}

// Future is a receive-only channel that delivers exactly one result.
// Buffered with capacity 1 so the goroutine never blocks after computing.
type Future <-chan result

// fetch simulates an I/O operation (HTTP call, DB query, etc.).
// It returns a Future immediately; the actual work happens in a goroutine.
func fetch(label string, delay time.Duration) Future {
	ch := make(chan result, 1) // buffer=1: goroutine writes and exits, caller reads later

	go func() {
		time.Sleep(delay) // simulate network or disk latency
		ch <- result{value: fmt.Sprintf("response from %s", label)}
	}()

	return ch
}

// Get blocks until the Future is ready and returns the result.
// Call this only when the value is actually needed.
func Get(f Future) (string, error) {
	r := <-f
	return r.value, r.err
}

func main() {
	// --- Example 1: parallel independent fetches ---
	// Sequential would take 200+150+100 = 450ms.
	// Parallel takes max(200, 150, 100) = ~200ms.

	fmt.Println("=== launching 3 concurrent fetches ===")
	start := time.Now()

	// All three start immediately -- none waits for the previous one.
	futureA := fetch("service-A", 200*time.Millisecond)
	futureB := fetch("service-B", 150*time.Millisecond)
	futureC := fetch("service-C", 100*time.Millisecond)

	// Do other work while fetches run in the background.
	fmt.Println("(doing other work while fetches run...)")
	time.Sleep(10 * time.Millisecond)

	// Retrieve each result. If the fetch finished before Get() is called,
	// it returns immediately. Otherwise it waits only for the remaining time.
	a, err := Get(futureA)
	if err != nil {
		fmt.Printf("A: error: %v\n", err)
	} else {
		fmt.Printf("A: %s\n", a)
	}

	b, err := Get(futureB)
	if err != nil {
		fmt.Printf("B: error: %v\n", err)
	} else {
		fmt.Printf("B: %s\n", b)
	}

	c, err := Get(futureC)
	if err != nil {
		fmt.Printf("C: error: %v\n", err)
	} else {
		fmt.Printf("C: %s\n", c)
	}

	fmt.Printf("total time: %dms (sequential would be ~450ms)\n", time.Since(start).Milliseconds())

	// --- Example 2: dependent futures ---
	// When future B depends on the result of future A, resolve A first,
	// then launch B with A's output.

	fmt.Println("\n=== dependent futures ===")
	start = time.Now()

	idFuture := fetch("user-id-service", 80*time.Millisecond)
	userID, err := Get(idFuture) // must resolve before launching the next call
	if err != nil {
		fmt.Printf("user id: error: %v\n", err)
		return
	}

	profileFuture := fetch("profile-service?id="+userID, 60*time.Millisecond)
	profile, err := Get(profileFuture)
	if err != nil {
		fmt.Printf("profile: error: %v\n", err)
		return
	}

	fmt.Printf("user id:  %s\n", userID)
	fmt.Printf("profile:  %s\n", profile)
	fmt.Printf("total time: %dms\n", time.Since(start).Milliseconds())
}
