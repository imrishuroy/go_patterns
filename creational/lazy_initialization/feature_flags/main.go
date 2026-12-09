// Real-world example: a feature flag config loaded from the environment exactly once.
//
// Feature flag systems (LaunchDarkly, Unleash, Flipt) typically initialize
// a client once and share it across the application. Lazy initialization with
// sync.Once is the idiomatic Go way to do this.
// In production, replace the environment variable lookup with a real SDK init call.
package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// Flags holds the feature flags loaded from the environment.
type Flags struct {
	NewCheckout    bool
	BetaDashboard  bool
	ExperimentalML bool
}

var (
	flags     *Flags
	flagsOnce sync.Once
)

// GetFlags returns a copy of the loaded Flags. It is loaded on the first call.
// Returning a value (not a pointer) prevents callers from mutating the shared instance,
// which would cause a data race when other goroutines read it concurrently.
// In production, this would call a feature flag SDK (LaunchDarkly, Unleash, etc.).
func GetFlags() Flags {
	flagsOnce.Do(func() {
		fmt.Println("  [init] loading feature flags from environment...")
		flags = &Flags{
			NewCheckout:    getEnvBool("FLAG_NEW_CHECKOUT"),
			BetaDashboard:  getEnvBool("FLAG_BETA_DASHBOARD"),
			ExperimentalML: getEnvBool("FLAG_EXPERIMENTAL_ML"),
		}
		fmt.Printf("  [init] flags loaded: %+v\n", *flags)
	})
	return *flags // return a copy so callers cannot mutate the shared instance
}

func getEnvBool(key string) bool {
	val := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return val == "true" || val == "1" || val == "yes"
}

// handleCheckout simulates the checkout request path.
func handleCheckout() {
	f := GetFlags() // safe to call from any goroutine
	if f.NewCheckout {
		fmt.Println("  checkout: using new checkout flow")
	} else {
		fmt.Println("  checkout: using legacy checkout flow")
	}
}

// handleDashboard simulates the dashboard request path.
func handleDashboard() {
	f := GetFlags()
	if f.BetaDashboard {
		fmt.Println("  dashboard: showing beta dashboard")
	} else {
		fmt.Println("  dashboard: showing stable dashboard")
	}
}

func main() {
	fmt.Println("--- first handler call (triggers flag load) ---")
	handleCheckout()

	fmt.Println("\n--- second handler call (flags already loaded) ---")
	handleDashboard()

	fmt.Println("\n--- concurrent access (3 goroutines) ---")
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			f := GetFlags()
			fmt.Printf("  goroutine %d: newCheckout=%v betaDashboard=%v\n",
				id, f.NewCheckout, f.BetaDashboard)
		}(i)
	}
	wg.Wait()

	fmt.Println("\nTip: set FLAG_NEW_CHECKOUT=true and re-run to see the flag take effect")
}
