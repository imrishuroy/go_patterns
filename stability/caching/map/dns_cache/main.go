// Real-world example: a DNS resolver cache backed by a map and sync.RWMutex.
//
// DNS lookups are expensive (network round-trip, recursive resolution). Caching
// the results avoids repeated calls for the same hostname. Reads dominate strongly
// (every request hits the cache; a cache miss happens only once per unique host),
// so an RWMutex is the right fit: concurrent readers never block each other.
//
// This example deliberately omits TTL-based expiry to keep the focus on the
// RWMutex pattern. See stability/caching/automatic_cleanup for TTL caching.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// DNSCache maps hostnames to their resolved IP addresses.
type DNSCache struct {
	mu     sync.RWMutex
	data   map[string]string
	hits   atomic.Int64
	misses atomic.Int64
}

func NewDNSCache() *DNSCache {
	return &DNSCache{data: make(map[string]string)}
}

// Lookup returns the cached IP for host, resolving it on a cache miss.
// The write lock is taken only on a miss, so concurrent lookups for already-cached
// hosts proceed in parallel without blocking each other.
func (c *DNSCache) Lookup(host string) string {
	// Fast path: shared read lock allows concurrent readers.
	c.mu.RLock()
	ip, ok := c.data[host]
	c.mu.RUnlock()

	if ok {
		c.hits.Add(1)
		return ip
	}

	// Slow path: every goroutine that reaches here pays the resolution cost,
	// so count the miss before resolving, not after the write lock is taken.
	// Under high concurrency multiple goroutines may resolve the same host in
	// parallel; only the first writer wins the lock and stores the result.
	c.misses.Add(1)
	resolvedIP := resolve(host)
	c.mu.Lock()
	// Second check under the write lock: another goroutine may have stored the
	// result while we were resolving.
	if existing, ok := c.data[host]; ok {
		c.mu.Unlock()
		return existing
	}
	c.data[host] = resolvedIP
	c.mu.Unlock()
	return resolvedIP
}

func (c *DNSCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// resolve simulates a network DNS lookup with realistic latency.
var dnsTable = map[string]string{
	"api.example.com":     "203.0.113.10",
	"cdn.example.com":     "203.0.113.20",
	"auth.example.com":    "203.0.113.30",
	"metrics.example.com": "203.0.113.40",
}

func resolve(host string) string {
	time.Sleep(50 * time.Millisecond) // simulate DNS round-trip
	if ip, ok := dnsTable[host]; ok {
		return ip
	}
	return "0.0.0.0"
}

func main() {
	cache := NewDNSCache()

	// Phase 1: warm the cache sequentially so duplicates get hits.
	fmt.Println("--- Phase 1: initial lookups (all cache misses, populate cache) ---")
	uniqueHosts := []string{"api.example.com", "cdn.example.com", "auth.example.com", "metrics.example.com"}
	for _, host := range uniqueHosts {
		ip := cache.Lookup(host)
		fmt.Printf("  %s -> %s\n", host, ip)
	}

	// Phase 2: concurrent lookups for previously resolved hosts.
	// All goroutines take the read lock simultaneously and return immediately from cache.
	fmt.Println("\n--- Phase 2: concurrent lookups (all cache hits, no blocking) ---")
	requests := []string{
		"api.example.com", "cdn.example.com", "auth.example.com",
		"api.example.com", "cdn.example.com", "api.example.com",
		"metrics.example.com", "auth.example.com", "cdn.example.com",
	}

	var wg sync.WaitGroup
	for i, host := range requests {
		wg.Add(1)
		go func(goroutine int, h string) {
			defer wg.Done()
			ip := cache.Lookup(h)
			fmt.Printf("  goroutine %d: %s -> %s\n", goroutine, h, ip)
		}(i, host)
	}
	wg.Wait()

	fmt.Printf("\ncache stats: hits=%d  misses=%d  entries=%d\n",
		cache.hits.Load(), cache.misses.Load(), cache.Size())
}
