// Real-world example: an ETL (Extract, Transform, Load) pipeline.
//
// Stage 1 (Extract): reads raw CSV-like records from a data source.
// Stage 2 (Parse):   converts raw strings into structured Order values.
//                    Invalid records are logged and skipped.
// Stage 3 (Enrich):  adds computed fields (tax, total) based on region.
// Stage 4 (Load):    writes enriched orders to the destination.
//
// In production, replace the in-memory slices with real I/O:
// extract from a file/DB/API, load to a DB/data warehouse/file.
package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// --- Data types ---

type RawRecord struct{ line string }

type Order struct {
	ID       int
	Customer string
	Amount   float64
	Region   string
}

type EnrichedOrder struct {
	Order
	Tax   float64
	Total float64
}

// --- Stage 1: Extract ---

// extract reads raw records from a slice and emits them one by one.
// In production: open a file or DB cursor here.
func extract(rows []string) <-chan RawRecord {
	out := make(chan RawRecord)
	go func() {
		defer close(out)
		for _, row := range rows {
			time.Sleep(5 * time.Millisecond) // simulate I/O latency
			out <- RawRecord{line: row}
		}
	}()
	return out
}

// --- Stage 2: Parse ---

// parse converts RawRecords into Orders.
// Records that fail validation are logged and skipped (not forwarded).
func parse(in <-chan RawRecord) <-chan Order {
	out := make(chan Order)
	go func() {
		defer close(out)
		for r := range in {
			o, err := parseRecord(r)
			if err != nil {
				fmt.Printf("  [parse] skip %q: %v\n", r.line, err)
				continue
			}
			out <- o
		}
	}()
	return out
}

func parseRecord(r RawRecord) (Order, error) {
	// Expected format: "id, customer, amount, region"
	parts := strings.Split(r.line, ",")
	if len(parts) != 4 {
		return Order{}, fmt.Errorf("expected 4 fields, got %d", len(parts))
	}
	id, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return Order{}, fmt.Errorf("invalid id: %w", err)
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
	if err != nil {
		return Order{}, fmt.Errorf("invalid amount: %w", err)
	}
	return Order{
		ID:       id,
		Customer: strings.TrimSpace(parts[1]),
		Amount:   amount,
		Region:   strings.TrimSpace(parts[3]),
	}, nil
}

// --- Stage 3: Enrich ---

var taxRates = map[string]float64{
	"us-east": 0.08,
	"us-west": 0.09,
	"eu":      0.20,
}

// enrich adds tax and total fields based on the order's region.
func enrich(in <-chan Order) <-chan EnrichedOrder {
	out := make(chan EnrichedOrder)
	go func() {
		defer close(out)
		for o := range in {
			rate := taxRates[o.Region] // unknown region defaults to 0% tax
			tax := o.Amount * rate
			out <- EnrichedOrder{
				Order: o,
				Tax:   tax,
				Total: o.Amount + tax,
			}
		}
	}()
	return out
}

// --- Stage 4: Load ---

// load writes enriched orders to the destination and returns the total
// count via a channel (so main can wait for completion without a WaitGroup).
// In production: insert into DB, write to S3, publish to a queue, etc.
func load(in <-chan EnrichedOrder) <-chan int {
	countCh := make(chan int, 1)
	go func() {
		defer close(countCh)
		n := 0
		for o := range in {
			fmt.Printf("  [load] order %d  customer=%-10s  amount=%6.2f  tax=%5.2f  total=%6.2f  region=%s\n",
				o.ID, o.Customer, o.Amount, o.Tax, o.Total, o.Region)
			n++
		}
		countCh <- n
	}()
	return countCh
}

// --- Main ---

func main() {
	rawData := []string{
		"1, Alice,   100.00, us-east",
		"2, Bob,     250.50, eu",
		"3, Charlie, 75.00,  us-west",
		"BAD RECORD",              // skipped by parse
		"4, Dana,    500.00, eu",
		"5, Eve,     notanum, us-east", // skipped: invalid amount
		"6, Frank,   200.00, us-east",
	}

	fmt.Println("ETL pipeline starting...")
	fmt.Println()

	// Chain the four stages.
	records := extract(rawData)
	orders := parse(records)
	enriched := enrich(orders)
	countCh := load(enriched)

	// Wait for the load stage to finish and report the count.
	n := <-countCh
	fmt.Printf("\nETL complete: loaded %d orders (skipped %d invalid records)\n",
		n, len(rawData)-n)
}
