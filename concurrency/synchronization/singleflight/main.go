package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	deduplicateConcurrentCalls()
	sequentialCallsAreNotDeduped()
}

// deduplicateConcurrentCalls shows 10 goroutines all requesting the same user
// at the same time. Without singleflight, there would be 10 DB calls.
// With singleflight, only 1 call executes. The other 9 wait and get the same result.
func deduplicateConcurrentCalls() {
	fmt.Println("=== Singleflight: 10 concurrent calls, same key ===")

	var g Group
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// All goroutines use the same key "user:42".
			// Only the first caller executes the function.
			// The rest wait and receive the same result.
			val, err := g.Do("user:42", func() (any, error) {
				return simulateDBFetch("user:42")
			})
			if err != nil {
				fmt.Printf("  goroutine %2d: error: %v\n", id, err)
				return
			}
			fmt.Printf("  goroutine %2d: got %q\n", id, val)
		}(i)
	}

	wg.Wait()

	fmt.Printf("\n10 goroutines, %d DB call(s) made in %dms\n",
		dbCallCount.Load(), time.Since(start).Milliseconds())
	fmt.Println("(without singleflight: 10 DB calls)")
}

// sequentialCallsAreNotDeduped shows that singleflight only de-duplicates
// CONCURRENT calls. After the first call returns, the entry is removed from
// the map and the next call runs the function fresh.
// Singleflight is NOT a cache.
func sequentialCallsAreNotDeduped() {
	fmt.Println("\n=== Sequential calls are NOT de-duplicated ===")

	var g Group
	// Use a local counter so this demo is not affected by the previous one.
	var localCount int

	// Three sequential calls: each one starts after the previous one returns.
	// There is no overlap in time, so singleflight has no duplicate to suppress.
	for i := 0; i < 3; i++ {
		val, _ := g.Do("user:7", func() (any, error) {
			localCount++
			fmt.Printf("  [DB] fetch #%d for key=user:7 ...\n", localCount)
			time.Sleep(300 * time.Millisecond)
			return "data-for-user:7", nil
		})
		fmt.Printf("  call %d: got %q\n", i+1, val)
	}

	fmt.Printf("3 sequential calls made %d DB call(s)\n", localCount)
}

// --- Singleflight implementation ---

// call tracks one in-flight function execution and its result.
// Multiple goroutines may hold a pointer to the same call while waiting.
type call struct {
	wg  sync.WaitGroup
	val any
	err error
}

// Group de-duplicates concurrent calls with the same key.
// The zero value is ready to use. Safe for concurrent use.
type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

// Do executes fn if no call for key is currently in flight.
// If a call is already in flight, Do waits for it and returns its result.
// All concurrent callers with the same key receive the same (val, err).
func (g *Group) Do(key string, fn func() (any, error)) (any, error) {
	g.mu.Lock()

	if g.m == nil {
		g.m = make(map[string]*call)
	}

	// If another goroutine is already running fn for this key,
	// wait for it to finish and return its result. No new fn() starts.
	if c, ok := g.m[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}

	// This is the first goroutine to request this key.
	// Register the in-flight call so other goroutines can find and wait for it.
	c := &call{}
	c.wg.Add(1)
	g.m[key] = c
	g.mu.Unlock()

	// Run the function outside the lock so other goroutines are not blocked
	// while this one is doing its work (e.g., a 300ms DB query).
	c.val, c.err = fn()
	c.wg.Done()

	// Remove the entry so the next call (after this one completes) runs fresh.
	g.mu.Lock()
	delete(g.m, key)
	g.mu.Unlock()

	return c.val, c.err
}

// --- Simulated DB (tracks how many times it was called) ---

type atomicInt struct {
	mu sync.Mutex
	n  int
}

func (a *atomicInt) Add(delta int) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.n += delta
	return a.n
}

func (a *atomicInt) Load() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.n
}

var dbCallCount atomicInt

func simulateDBFetch(key string) (any, error) {
	n := dbCallCount.Add(1)
	fmt.Printf("  [DB] fetch #%d for key=%s ...\n", n, key)
	time.Sleep(300 * time.Millisecond) // simulate network latency to the DB
	return fmt.Sprintf("data-for-%s", key), nil
}
