package main

import (
	"fmt"
	"sync"
	"time"
)

const dataSize = 4

func calculate(val int) int {
	time.Sleep(500 * time.Millisecond)
	return val * 2
}

func main() {
	data := make([]int, dataSize)
	for i := range data {
		data[i] = i + 10
	}
	results := make([]int, dataSize)

	fmt.Printf("Before: %v\n", data)
	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(dataSize)

	for i, xi := range data {
		// Pass i and xi as arguments so each goroutine captures its own copy.
		// Without this, all goroutines would share the same loop variables and
		// see the final values of i and xi after the loop ends (pre-Go 1.22).
		go func(i, xi int) {
			defer wg.Done()
			results[i] = calculate(xi) // safe: each goroutine owns a unique index
		}(i, xi)
	}

	wg.Wait()

	fmt.Printf(" After: %v\n", results)
	fmt.Printf(" Elapsed: %s\n", time.Since(start))
}
