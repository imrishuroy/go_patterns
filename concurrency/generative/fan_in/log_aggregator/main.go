// Real-world example: aggregating log streams from multiple microservices.
//
// Each service has its own log-producing goroutine. Fan-In merges all streams
// into a single stream that a central log writer reads from.
// In production, replace the simulated emitters with real log tails or
// structured log consumers (Kafka consumer groups, CloudWatch log streams, etc.).
package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// LogEntry is one structured log line from a service.
type LogEntry struct {
	Service string
	Level   string
	Message string
	At      time.Time
}

var levels = []string{"INFO", "WARN", "ERROR"}
var messages = []string{
	"request received",
	"processing complete",
	"timeout exceeded",
	"cache miss",
	"db query slow",
}

// serviceLogger simulates a microservice emitting log entries at a random rate.
// It stops when ctx is cancelled and always closes its channel on exit.
func serviceLogger(ctx context.Context, name string) <-chan LogEntry {
	ch := make(chan LogEntry, 5)
	go func() {
		defer close(ch)
		for {
			delay := time.Duration(rand.Intn(200)+50) * time.Millisecond
			// Use time.NewTimer instead of time.After to avoid a timer leak.
			// time.After creates a timer that cannot be garbage-collected until it fires,
			// even if ctx.Done() fires first.
			t := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-t.C:
			}

			entry := LogEntry{
				Service: name,
				Level:   levels[rand.Intn(len(levels))],
				Message: messages[rand.Intn(len(messages))],
				At:      time.Now(),
			}

			select {
			case ch <- entry:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// aggregateLogs merges log channels from multiple services into one stream.
func aggregateLogs(sources ...<-chan LogEntry) <-chan LogEntry {
	merged := make(chan LogEntry, 20)
	var wg sync.WaitGroup
	wg.Add(len(sources))

	for _, src := range sources {
		go func(c <-chan LogEntry) {
			defer wg.Done()
			for entry := range c {
				merged <- entry
			}
		}(src)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

func printLog(e LogEntry) {
	fmt.Printf("[%s] %-18s %-6s %s\n",
		e.At.Format("15:04:05.000"), e.Service, e.Level, e.Message)
}

func main() {
	services := []string{"api-gateway", "auth-service", "payment-service"}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	// Start one log stream per service.
	sources := make([]<-chan LogEntry, len(services))
	for i, name := range services {
		sources[i] = serviceLogger(ctx, name)
	}

	// Merge all streams into one.
	logs := aggregateLogs(sources...)

	fmt.Printf("aggregating logs from %d services (runs for 1 second)...\n\n", len(services))

	count := 0
	for entry := range logs {
		printLog(entry)
		count++
	}

	fmt.Printf("\naggregated %d log entries total\n", count)
}
