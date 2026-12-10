package main

import (
	"fmt"
	"sync"
	"time"
)

// Item holds a cached value and its expiration as a Unix nanosecond timestamp.
// Storing nanoseconds as int64 avoids allocating a time.Time per entry.
type Item struct {
	Value      string
	Expiration int64
}

func (item Item) Expired() bool {
	return time.Now().UnixNano() >= item.Expiration
}

// AutoCleanupCache stores values with per-entry TTLs and runs a background
// goroutine to delete expired entries on a configurable interval.
// Without the cleanup goroutine, expired entries would stay in memory until
// they happened to be accessed (lazy eviction). The periodic sweep keeps memory
// bounded even for keys that are written but never read again.
type AutoCleanupCache struct {
	mu       sync.RWMutex
	data     map[string]Item
	ttl      time.Duration
	stop     chan struct{}
	stopOnce sync.Once
}

func NewAutoCleanupCache(ttl, cleanupInterval time.Duration) *AutoCleanupCache {
	c := &AutoCleanupCache{
		data: make(map[string]Item),
		ttl:  ttl,
		stop: make(chan struct{}),
	}
	go c.startCleanup(cleanupInterval)
	return c
}

func (c *AutoCleanupCache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = Item{
		Value:      value,
		Expiration: time.Now().Add(c.ttl).UnixNano(),
	}
}

// Get returns a value only when the key exists and has not expired.
// The expiry check inside the read lock prevents returning stale values
// when the cleanup goroutine has not yet swept the entry.
func (c *AutoCleanupCache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	item, found := c.data[key]
	if !found || item.Expired() {
		return "", false
	}
	return item.Value, true
}

func (c *AutoCleanupCache) startCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for {
		select {
		case <-ticker.C:
			c.deleteExpired()
		case <-c.stop:
			ticker.Stop()
			return
		}
	}
}

func (c *AutoCleanupCache) deleteExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now().UnixNano()
	for key, item := range c.data {
		if item.Expiration <= now {
			delete(c.data, key)
			fmt.Printf("  [cleanup] evicted %q\n", key)
		}
	}
}

// Stop shuts down the background cleanup goroutine.
// Call this when the cache is no longer needed to avoid goroutine leaks.
// Safe to call more than once; subsequent calls are no-ops.
func (c *AutoCleanupCache) Stop() {
	c.stopOnce.Do(func() { close(c.stop) })
}

func main() {
	// TTL of 1 second; cleanup runs every 500ms.
	cache := NewAutoCleanupCache(1*time.Second, 500*time.Millisecond)
	defer cache.Stop()

	cache.Set("session:abc123", "user:alice")
	cache.Set("session:def456", "user:bob")
	cache.Set("token:xyz789", "scope:read")

	fmt.Println("--- Immediately after set ---")
	for _, key := range []string{"session:abc123", "session:def456", "token:xyz789"} {
		if val, ok := cache.Get(key); ok {
			fmt.Printf("  %s -> %s\n", key, val)
		} else {
			fmt.Printf("  %s -> (not found)\n", key)
		}
	}

	// Wait for TTL to expire and the cleanup goroutine to sweep.
	fmt.Println("\n--- After 1.5s (TTL expired, cleanup ran) ---")
	time.Sleep(1500 * time.Millisecond)

	for _, key := range []string{"session:abc123", "session:def456", "token:xyz789"} {
		if val, ok := cache.Get(key); ok {
			fmt.Printf("  %s -> %s\n", key, val)
		} else {
			fmt.Printf("  %s -> (expired)\n", key)
		}
	}

	// A new entry set after the sweep has a fresh TTL.
	cache.Set("session:ghi012", "user:carol")
	if val, ok := cache.Get("session:ghi012"); ok {
		fmt.Printf("\nfresh entry: session:ghi012 -> %s\n", val)
	}
}
