package main

import (
	"fmt"
	"sync"
)

// ConfigStore uses sync.Map for concurrent config key access.
// sync.Map is chosen here because keys are written once at startup and read by
// many goroutines afterward. Its internal "read map" path avoids locking on the
// common read case, which outperforms a plain map+RWMutex when reads dominate.
//
// If keys were written frequently, a plain map+sync.RWMutex would perform better:
// sync.Map's dirty-to-read promotion adds overhead on write-heavy workloads.
type ConfigStore struct {
	m sync.Map
}

func (s *ConfigStore) Set(key, value string) {
	s.m.Store(key, value)
}

func (s *ConfigStore) Get(key string) (string, bool) {
	v, ok := s.m.Load(key)
	if !ok {
		return "", false
	}
	return v.(string), true
}

// GetOrSet returns the stored value for key if present; otherwise it stores
// defaultVal and returns it. The operation is atomic, so two goroutines racing
// to set the same missing key will both see the same winner value.
func (s *ConfigStore) GetOrSet(key, defaultVal string) string {
	actual, _ := s.m.LoadOrStore(key, defaultVal)
	return actual.(string)
}

// Range iterates all entries. The callback's bool return controls continuation;
// returning false stops the iteration early.
func (s *ConfigStore) Range(fn func(key, value string) bool) {
	s.m.Range(func(k, v any) bool {
		return fn(k.(string), v.(string))
	})
}

func main() {
	store := &ConfigStore{}

	store.Set("log_level", "info")
	store.Set("max_connections", "100")
	store.Set("region", "us-east-1")

	// Many goroutines read concurrently without blocking each other.
	var wg sync.WaitGroup
	queries := []string{"log_level", "max_connections", "region", "timeout_ms"}

	for i, key := range queries {
		wg.Add(1)
		go func(id int, k string) {
			defer wg.Done()
			if val, ok := store.Get(k); ok {
				fmt.Printf("  goroutine %d: %q = %q\n", id, k, val)
			} else {
				// GetOrSet ensures all goroutines that race on the same missing key
				// see the same default, rather than each writing their own value.
				val = store.GetOrSet(k, "5000")
				fmt.Printf("  goroutine %d: %q missing, defaulted to %q\n", id, k, val)
			}
		}(i, key)
	}

	wg.Wait()

	fmt.Println("\nfull config store:")
	store.Range(func(k, v string) bool {
		fmt.Printf("  %s = %s\n", k, v)
		return true
	})
}
