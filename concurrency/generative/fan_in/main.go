package main

import (
	"fmt"
	"sync"
	"time"
)

type result struct {
	source string
	value  int
}

// fanIn merges all source channels into a single output channel.
// It starts one forwarder goroutine per source. Each forwarder reads
// from its source and forwards values to merged.
// The merged channel closes after every forwarder goroutine has exited.
func fanIn(sources ...<-chan result) <-chan result {
	merged := make(chan result)
	var wg sync.WaitGroup
	wg.Add(len(sources))

	for _, src := range sources {
		// Pass src as an argument to avoid the loop variable capture problem.
		// Without this, all goroutines would share the same src variable.
		go func(c <-chan result) {
			defer wg.Done()
			for v := range c { // read until c is closed by its producer
				merged <- v
			}
		}(src)
	}

	// A separate goroutine waits for all forwarders to finish, then closes merged.
	// This cannot be in the loop above because we need to wait for ALL of them.
	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

// simulateWork produces one result after a delay, simulating a network call
// or DB query. The result channel is buffered (size 1) so the goroutine
// does not block after it sends, even if the caller is not ready yet.
func simulateWork(name string, delay time.Duration, value int) <-chan result {
	ch := make(chan result, 1)
	go func() {
		defer close(ch)
		time.Sleep(delay)
		ch <- result{source: name, value: value}
	}()
	return ch
}

func main() {
	start := time.Now()

	// Three services run concurrently, each taking a different amount of time.
	// Without fan-in, we would wait sequentially: 300 + 100 + 200 = 600ms.
	// With fan-in, total time is roughly max(300, 100, 200) = ~300ms.
	chA := simulateWork("service-A", 300*time.Millisecond, 10)
	chB := simulateWork("service-B", 100*time.Millisecond, 20)
	chC := simulateWork("service-C", 200*time.Millisecond, 30)

	// fanIn returns immediately with a merged channel.
	// The range loop below is what blocks until all three sources are exhausted.
	merged := fanIn(chA, chB, chC)

	// Results arrive in completion order (B first, then C, then A).
	for r := range merged {
		fmt.Printf("  got result from %-12s value=%d  (at +%dms)\n",
			r.source, r.value, time.Since(start).Milliseconds())
	}

	fmt.Printf("total time: ~%dms  (sequential would be ~600ms)\n",
		time.Since(start).Milliseconds())
}
