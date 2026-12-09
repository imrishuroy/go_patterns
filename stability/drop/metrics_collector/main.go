// Real-world example: an IoT sensor metrics collector that drops readings under load.
//
// Hundreds of temperature sensors send readings in bursts. The aggregator that
// computes per-zone averages is slower than the sensor burst rate (it simulates
// a write to a time-series database). Rather than letting the ingest path block,
// excess readings are dropped immediately when the buffer is full.
//
// In production you would increment a "dropped_readings" counter metric so
// operations teams can tune the buffer size or scale the aggregator.
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

type Reading struct {
	SensorID string
	Zone     string
	Celsius  float64
}

// MetricsCollector receives sensor readings through a bounded buffer.
// Readings that arrive when the buffer is full are discarded immediately
// rather than blocking the caller, keeping ingest latency constant under overload.
type MetricsCollector struct {
	ch      chan Reading
	dropped atomic.Int64
	wg      sync.WaitGroup
}

func NewMetricsCollector(bufferSize int) *MetricsCollector {
	mc := &MetricsCollector{
		ch: make(chan Reading, bufferSize),
	}
	mc.wg.Add(1)
	go mc.aggregate()
	return mc
}

// Record sends a reading to the collector or drops it if the buffer is full.
func (mc *MetricsCollector) Record(r Reading) {
	select {
	case mc.ch <- r:
	default:
		mc.dropped.Add(1)
	}
}

// aggregate reads from the channel and computes per-zone averages.
// range exits cleanly when Stop() closes the channel.
func (mc *MetricsCollector) aggregate() {
	defer mc.wg.Done()
	totals := make(map[string]float64)
	counts := make(map[string]int)

	for r := range mc.ch {
		// Simulate a slow write to a time-series database.
		// Without this delay the aggregator would drain the buffer faster than
		// sensors fill it, and no drops would occur.
		time.Sleep(2 * time.Millisecond)
		totals[r.Zone] += r.Celsius
		counts[r.Zone]++
	}

	fmt.Println("\n  zone averages (processed readings):")
	for zone, total := range totals {
		avg := total / float64(counts[zone])
		fmt.Printf("    %-14s  avg=%.1f C  processed=%d\n", zone, avg, counts[zone])
	}
}

// Stop closes the channel, waits for the aggregator to drain and print, then
// returns the total number of dropped readings.
// Callers must ensure all Record calls have completed before calling Stop.
func (mc *MetricsCollector) Stop() int64 {
	close(mc.ch)
	mc.wg.Wait()
	return mc.dropped.Load()
}

func main() {
	const (
		bufferSize   = 20
		numSensors   = 30
		readingsEach = 10
	)

	collector := NewMetricsCollector(bufferSize)

	zones := []string{"us-east", "us-west", "eu-central", "ap-southeast"}

	fmt.Printf("sending %d readings from %d sensors (buffer: %d)\n",
		numSensors*readingsEach, numSensors, bufferSize)

	// All sensors send bursts concurrently, saturating the collector buffer.
	var wg sync.WaitGroup
	for i := range numSensors {
		wg.Add(1)
		go func(sensorIdx int) {
			defer wg.Done()
			for range readingsEach {
				collector.Record(Reading{
					SensorID: fmt.Sprintf("sensor-%03d", sensorIdx),
					Zone:     zones[sensorIdx%len(zones)],
					Celsius:  18.0 + rand.Float64()*12.0,
				})
				// No sleep: sensors send as fast as possible to trigger drops.
			}
		}(i)
	}

	wg.Wait()

	dropped := collector.Stop()
	total := int64(numSensors * readingsEach)
	fmt.Printf("\n  total: %d  dropped: %d  processed: %d\n",
		total, dropped, total-dropped)
}
