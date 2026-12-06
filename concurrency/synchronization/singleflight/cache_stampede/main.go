// Real-world example: preventing a cache stampede with singleflight.
//
// A cache stampede (also called "thundering herd") happens when a cache entry
// expires and many concurrent requests all miss the cache at the same moment.
// Without singleflight, every one of them queries the database independently.
// With singleflight, only ONE query runs; the rest wait and share its result.
//
// This example uses golang.org/x/sync/singleflight (the production package)
// and simulates a cache with an in-memory map so it runs without a real Redis.
// In production: replace SimpleCache with a real Redis client.
package main

import (
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// --- Simulated in-memory cache (stands in for Redis) ---

type cacheEntry struct {
	value     string
	expiresAt time.Time
}

// SimpleCache is a goroutine-safe in-memory key/value store with TTL support.
type SimpleCache struct {
	mu    sync.Mutex
	items map[string]cacheEntry
}

func NewSimpleCache() *SimpleCache {
	return &SimpleCache{items: make(map[string]cacheEntry)}
}

func (c *SimpleCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.items[key]
	if !ok || time.Now().After(entry.expiresAt) {
		return "", false // cache miss or expired
	}
	return entry.value, true
}

func (c *SimpleCache) Set(key, value string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheEntry{value: value, expiresAt: time.Now().Add(ttl)}
}

// Expire forcibly removes an entry to simulate TTL expiry.
// Used in the demo to trigger a stampede.
func (c *SimpleCache) Expire(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// --- Simulated database ---

var dbCallCount int
var dbMu sync.Mutex

func queryDB(userID string) (string, error) {
	dbMu.Lock()
	dbCallCount++
	n := dbCallCount
	dbMu.Unlock()

	fmt.Printf("  [DB] query #%d for user:%s\n", n, userID)
	time.Sleep(200 * time.Millisecond) // simulate DB latency
	return fmt.Sprintf("user-data-for-%s", userID), nil
}

// --- Service layer: cache + singleflight ---

type UserService struct {
	cache *SimpleCache
	group singleflight.Group
}

// GetUser returns user data from cache. On a cache miss, it uses singleflight
// to ensure only ONE goroutine queries the database, even if dozens of
// concurrent requests all miss the cache at the same time.
//
// Flow:
//   request --> cache hit? --> return cached value
//                |
//                no (miss or expired)
//                |
//              group.Do("user:id", fn)
//                |
//          first caller: query DB, populate cache, return
//          all other concurrent callers: wait, receive same result
func (s *UserService) GetUser(userID string) (string, error) {
	// Fast path: cache hit.
	if val, ok := s.cache.Get("user:" + userID); ok {
		return val, nil
	}

	// Slow path: cache miss. group.Do ensures only one DB call runs
	// for this key, regardless of how many goroutines reached this point.
	val, err, shared := s.group.Do("user:"+userID, func() (any, error) {
		data, err := queryDB(userID)
		if err != nil {
			return nil, err
		}
		// Populate cache so the next request (after this call completes)
		// hits the fast path.
		s.cache.Set("user:"+userID, data, 5*time.Minute)
		return data, nil
	})
	if err != nil {
		return "", err
	}

	// shared=true means this caller waited for another goroutine's result.
	// shared=false means this caller was the one that executed the function.
	if shared {
		fmt.Printf("  [cache-miss] user:%s -- result was shared (did not hit DB)\n", userID)
	}

	return val.(string), nil
}

// --- Demo ---

func main() {
	withoutSingleflight()
	withSingleflight()
}

// withoutSingleflight shows the stampede: 10 goroutines all miss the cache
// and each independently queries the database (10 DB calls).
func withoutSingleflight() {
	fmt.Println("=== WITHOUT singleflight: cache stampede ===")

	cache := NewSimpleCache()
	dbCallCount = 0

	// Simulate the cache entry having expired.
	// All 10 goroutines will miss and go straight to the DB.
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Each goroutine checks the cache and misses, then queries the DB.
			if val, ok := cache.Get("user:42"); ok {
				fmt.Printf("  goroutine %2d: cache hit: %s\n", id, val)
				return
			}
			// No singleflight: every goroutine runs the DB query independently.
			data, _ := queryDB("42")
			cache.Set("user:42", data, 5*time.Minute)
			fmt.Printf("  goroutine %2d: got %q\n", id, data)
		}(i)
	}

	wg.Wait()
	fmt.Printf("\n10 goroutines triggered %d DB call(s) in %dms\n\n",
		dbCallCount, time.Since(start).Milliseconds())
}

// withSingleflight shows how singleflight collapses the stampede:
// 10 goroutines all miss the cache, but only 1 DB query runs.
func withSingleflight() {
	fmt.Println("=== WITH singleflight: stampede prevented ===")

	svc := &UserService{cache: NewSimpleCache()}
	dbCallCount = 0

	// Simulate cache expiry: the cache starts empty, so all goroutines miss.
	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			val, err := svc.GetUser("42")
			if err != nil {
				fmt.Printf("  goroutine %2d: error: %v\n", id, err)
				return
			}
			fmt.Printf("  goroutine %2d: got %q\n", id, val)
		}(i)
	}

	wg.Wait()
	fmt.Printf("\n10 goroutines triggered %d DB call(s) in %dms\n",
		dbCallCount, time.Since(start).Milliseconds())
	fmt.Println("(without singleflight: 10 DB calls)")
}
