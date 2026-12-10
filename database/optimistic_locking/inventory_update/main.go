// Real-world example: warehouse inventory reservation using optimistic locking.
//
// Multiple picking stations attempt to reserve stock for customer orders at the
// same time. Without version-aware writes the last station would silently
// overwrite earlier reservations and the warehouse would oversell.
//
// In production, replace the in-memory store with SQL:
//   UPDATE inventory SET reserved=?, version=version+1 WHERE sku=? AND version=?
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrConflict = errors.New("version conflict: row was modified by a concurrent writer")
var ErrInsufficientStock = errors.New("insufficient stock")

// InventoryItem is a product in the warehouse.
// Version is bumped on every reservation or restock to detect concurrent writes.
type InventoryItem struct {
	SKU      string
	Name     string
	OnHand   int // physical units in the warehouse
	Reserved int // units committed to pending orders
	Version  int
}

// Available returns the units that can still be picked.
func (i InventoryItem) Available() int { return i.OnHand - i.Reserved }

// InventoryStore simulates a database table for warehouse inventory.
type InventoryStore struct {
	mu   sync.Mutex
	rows map[string]InventoryItem
}

func newInventoryStore() *InventoryStore {
	return &InventoryStore{rows: make(map[string]InventoryItem)}
}

func (s *InventoryStore) Insert(_ context.Context, item InventoryItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item.Version = 1
	s.rows[item.SKU] = item
}

// Get returns the current inventory snapshot including its version.
func (s *InventoryStore) Get(_ context.Context, sku string) (InventoryItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.rows[sku]
	if !ok {
		return InventoryItem{}, fmt.Errorf("sku %q not found", sku)
	}
	return item, nil
}

// Update applies item only when the stored version matches item.Version.
func (s *InventoryStore) Update(_ context.Context, item InventoryItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.rows[item.SKU]
	if !ok {
		return fmt.Errorf("sku %q not found", item.SKU)
	}
	if current.Version != item.Version {
		return fmt.Errorf("%w (want v%d, have v%d)", ErrConflict, item.Version, current.Version)
	}
	item.Version++
	s.rows[item.SKU] = item
	return nil
}

// Reserve atomically adds qty to the reserved count for sku.
// It retries on conflict (another station wrote between our read and write)
// and fails immediately if available stock drops below qty.
func Reserve(ctx context.Context, store *InventoryStore, sku string, qty int, station string) error {
	const maxRetries = 10
	for attempt := range maxRetries {
		item, err := store.Get(ctx, sku)
		if err != nil {
			return err
		}
		if item.Available() < qty {
			return fmt.Errorf("%w: %s has %d available, need %d",
				ErrInsufficientStock, sku, item.Available(), qty)
		}
		item.Reserved += qty
		if err := store.Update(ctx, item); err == nil {
			return nil
		} else if !errors.Is(err, ErrConflict) {
			return err
		}
		fmt.Printf("    [%s] conflict on attempt %d reserving %d x %s\n",
			station, attempt+1, qty, sku)
		time.Sleep(time.Millisecond)
	}
	return fmt.Errorf("reserve failed after %d retries", maxRetries)
}

func main() {
	ctx := context.Background()
	store := newInventoryStore()

	// Seed warehouse with two products.
	store.Insert(ctx, InventoryItem{SKU: "WH-SHIRT-L", Name: "Cotton T-Shirt (L)", OnHand: 15, Reserved: 0})
	store.Insert(ctx, InventoryItem{SKU: "WH-SHOES-42", Name: "Running Shoes (EU 42)", OnHand: 6, Reserved: 0})

	fmt.Println("initial inventory:")
	for _, sku := range []string{"WH-SHIRT-L", "WH-SHOES-42"} {
		item, _ := store.Get(ctx, sku)
		fmt.Printf("  %-20s  on_hand=%-3d  reserved=%-3d  available=%d\n",
			item.SKU, item.OnHand, item.Reserved, item.Available())
	}
	fmt.Println()

	// Five picking stations all attempt reservations concurrently on the shirt.
	// Total requested: 2+3+1+2+4 = 12 units; only 15 on hand, all should succeed.
	type pick struct {
		station string
		qty     int
	}
	shirts := []pick{
		{"station-A", 2},
		{"station-B", 3},
		{"station-C", 1},
		{"station-D", 2},
		{"station-E", 4},
	}
	var wg sync.WaitGroup
	for _, p := range shirts {
		wg.Add(1)
		go func(p pick) {
			defer wg.Done()
			err := Reserve(ctx, store, "WH-SHIRT-L", p.qty, p.station)
			if err != nil {
				fmt.Printf("  [%s] FAILED to reserve %d shirts: %v\n", p.station, p.qty, err)
			} else {
				fmt.Printf("  [%s] reserved %d shirts\n", p.station, p.qty)
			}
		}(p)
	}
	wg.Wait()

	// Two stations race to grab 5 shoes each -- only 6 available, so the second must fail.
	shoes := []pick{
		{"station-F", 5},
		{"station-G", 5},
	}
	fmt.Println("\nracing shoe reservations (only 6 available, two stations want 5 each):")
	for _, p := range shoes {
		wg.Add(1)
		go func(p pick) {
			defer wg.Done()
			err := Reserve(ctx, store, "WH-SHOES-42", p.qty, p.station)
			if errors.Is(err, ErrInsufficientStock) {
				fmt.Printf("  [%s] oversell prevented: %v\n", p.station, err)
			} else if err != nil {
				fmt.Printf("  [%s] FAILED: %v\n", p.station, err)
			} else {
				fmt.Printf("  [%s] reserved %d shoes\n", p.station, p.qty)
			}
		}(p)
	}
	wg.Wait()

	fmt.Println("\nfinal inventory:")
	for _, sku := range []string{"WH-SHIRT-L", "WH-SHOES-42"} {
		item, _ := store.Get(ctx, sku)
		fmt.Printf("  %-20s  on_hand=%-3d  reserved=%-3d  available=%d  version=%d\n",
			item.SKU, item.OnHand, item.Reserved, item.Available(), item.Version)
	}
}
