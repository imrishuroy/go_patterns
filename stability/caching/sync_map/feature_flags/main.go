// Real-world example: a feature-flag store backed by sync.Map.
//
// Feature flags are set once at startup (or updated infrequently by an operator)
// and read on every incoming HTTP request. This is exactly the pattern sync.Map
// is optimized for: a small, mostly-static key set read by many goroutines.
//
// The typed wrapper (FlagStore) centralises all type assertions so callers never
// deal with interface{} directly. This avoids scattered type-assertion panics
// if the value type ever changes.
package main

import (
	"fmt"
	"sync"
)

// FlagStore holds feature flags. Each flag is a named boolean.
// sync.Map is chosen because flags are written rarely (deploys or ops commands)
// but read by every request handler concurrently.
type FlagStore struct {
	m sync.Map
}

func (fs *FlagStore) Enable(flag string) {
	fs.m.Store(flag, true)
}

func (fs *FlagStore) Disable(flag string) {
	fs.m.Store(flag, false)
}

// IsEnabled returns true if the flag exists and is set to true.
// Missing flags default to false (flags are opt-in).
func (fs *FlagStore) IsEnabled(flag string) bool {
	v, ok := fs.m.Load(flag)
	if !ok {
		return false
	}
	return v.(bool)
}

// Snapshot returns all flags and their values at a point in time.
// Used for health-check endpoints and debug dashboards.
func (fs *FlagStore) Snapshot() map[string]bool {
	out := make(map[string]bool)
	fs.m.Range(func(k, v any) bool {
		out[k.(string)] = v.(bool)
		return true
	})
	return out
}

// --- Request handler simulation ---

type Request struct {
	UserID  string
	Path    string
	Feature string
}

// handle simulates one HTTP request checking a feature flag before branching.
func handle(flags *FlagStore, req Request) {
	if flags.IsEnabled(req.Feature) {
		fmt.Printf("  user=%-10s  path=%-20s  flag=%-25s  branch=NEW\n",
			req.UserID, req.Path, req.Feature)
	} else {
		fmt.Printf("  user=%-10s  path=%-20s  flag=%-25s  branch=OLD\n",
			req.UserID, req.Path, req.Feature)
	}
}

func main() {
	flags := &FlagStore{}

	// Flags set at startup (or pushed by a configuration service).
	flags.Enable("new_checkout_flow")
	flags.Enable("turbo_search")
	flags.Disable("experimental_pricing")

	requests := []Request{
		{UserID: "usr-alice", Path: "/checkout", Feature: "new_checkout_flow"},
		{UserID: "usr-bob", Path: "/search", Feature: "turbo_search"},
		{UserID: "usr-carol", Path: "/pricing", Feature: "experimental_pricing"},
		{UserID: "usr-dave", Path: "/checkout", Feature: "new_checkout_flow"},
		{UserID: "usr-eve", Path: "/search", Feature: "unknown_flag"},
	}

	fmt.Println("=== Initial flag state ===")
	for flag, enabled := range flags.Snapshot() {
		fmt.Printf("  %-30s %v\n", flag, enabled)
	}

	fmt.Println("\n=== Handling requests concurrently ===")
	var wg sync.WaitGroup
	for _, req := range requests {
		wg.Add(1)
		go func(r Request) {
			defer wg.Done()
			handle(flags, r)
		}(req)
	}
	wg.Wait()

	// Operator enables a new flag mid-flight (simulates a live flag push).
	fmt.Println("\n=== Operator enables experimental_pricing ===")
	flags.Enable("experimental_pricing")

	for _, req := range requests {
		if req.Feature == "experimental_pricing" {
			handle(flags, req)
		}
	}
}
