package main

import (
	"fmt"
	"sync"
)

// Cache wraps a map with an RWMutex.
// RWMutex is chosen over a plain Mutex because cache reads far outnumber writes.
// Multiple goroutines can hold the read lock simultaneously, so concurrent Gets
// do not block each other. Only Set and Delete take the exclusive write lock.
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCache() *Cache {
	return &Cache{data: make(map[string]string)}
}

// Get reads from the cache under a shared read lock.
// Multiple goroutines can call Get concurrently without blocking one another.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

// Set takes the exclusive write lock, blocking all readers until the write completes.
func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

// Delete removes a key under the exclusive write lock.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func main() {
	cache := NewCache()

	cache.Set("api_base_url", "https://api.example.com")
	cache.Set("feature_dark_mode", "enabled")
	cache.Set("rate_limit", "1000")

	// Simulate concurrent readers racing with a writer.
	// RWMutex allows all readers to proceed in parallel while the writer waits,
	// and allows the writer to proceed once all readers have released their locks.
	var wg sync.WaitGroup
	keys := []string{"api_base_url", "feature_dark_mode", "rate_limit", "missing_key"}

	for i, key := range keys {
		wg.Add(1)
		go func(goroutine int, k string) {
			defer wg.Done()
			if val, ok := cache.Get(k); ok {
				fmt.Printf("  reader %d: %q = %q\n", goroutine, k, val)
			} else {
				fmt.Printf("  reader %d: %q not found\n", goroutine, k)
			}
		}(i, key)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		cache.Set("rate_limit", "2000")
		fmt.Println("  writer: updated rate_limit -> 2000")
	}()

	wg.Wait()

	if v, ok := cache.Get("rate_limit"); ok {
		fmt.Printf("\nfinal rate_limit: %s\n", v)
	}

	cache.Delete("feature_dark_mode")
	if _, ok := cache.Get("feature_dark_mode"); !ok {
		fmt.Println("feature_dark_mode deleted")
	}
}
