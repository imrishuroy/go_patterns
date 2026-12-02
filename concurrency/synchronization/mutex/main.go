package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	safeCounter()
	rateLimiting()
}

// safeCounter shows the most common mutex use case: safely incrementing
// a shared counter from many goroutines simultaneously.
// Without the mutex, goroutines would read and write counter at the same time,
// producing a final value less than 1000. Try running with: go run -race .
func safeCounter() {
	fmt.Println("=== Safe Counter ===")

	var c Counter
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Increment()
		}()
	}

	wg.Wait()
	fmt.Printf("final count: %d  (expected: 1000)\n", c.Value())
}

// Counter is a goroutine-safe integer counter.
// The mutex (mu) protects the value field from concurrent access.
// All public methods lock before reading or writing value.
type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock() // unlock runs even if this function panics
	c.value++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// rateLimiting shows a token bucket rate limiter backed by a mutex.
// The bucket holds up to maxTokens tokens and refills at refillRate per second.
// Each request consumes one token. If the bucket is empty, the request is denied.
func rateLimiting() {
	fmt.Println("\n=== Token Bucket Rate Limiter (3 req/s, burst=3) ===")

	limiter := NewRateLimiter(3, 3)
	var wg sync.WaitGroup

	// 10 requests arrive one every 80ms. The initial burst of 3 tokens
	// is consumed quickly. After that, tokens refill at ~1 every 333ms,
	// so only some later requests are allowed.
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if limiter.Allow() {
				fmt.Printf("  request %2d: ALLOWED\n", id)
			} else {
				fmt.Printf("  request %2d: DENIED  (rate limit exceeded)\n", id)
			}
		}(i)
		time.Sleep(80 * time.Millisecond)
	}

	wg.Wait()
}

// RateLimiter is a token bucket rate limiter. Safe for concurrent use.
type RateLimiter struct {
	mu         sync.Mutex
	tokens     int
	maxTokens  int
	refillRate int // tokens added per second
	lastRefill time.Time
}

func NewRateLimiter(maxTokens, refillRate int) *RateLimiter {
	return &RateLimiter{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow returns true if a token is available. It first refills the bucket
// based on elapsed time, then checks for an available token.
// The entire check-and-decrement is inside one lock to prevent two goroutines
// from both seeing tokens=1 and both getting allowed.
func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.refill()

	if r.tokens <= 0 {
		return false
	}
	r.tokens--
	return true
}

// refill adds tokens based on elapsed time since the last refill.
// Must be called with r.mu held to avoid a data race on r.tokens.
func (r *RateLimiter) refill() {
	now := time.Now()
	elapsed := now.Sub(r.lastRefill).Seconds()
	newTokens := int(elapsed * float64(r.refillRate))
	if newTokens > 0 {
		r.tokens = min(r.maxTokens, r.tokens+newTokens)
		r.lastRefill = now
	}
}
