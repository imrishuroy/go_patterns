package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// --- Minimal DB/Tx simulation (swap for *sql.DB and *sql.Tx in production) ---

// DB holds named tables, each a string key -> any value store.
type DB struct {
	mu     sync.Mutex
	tables map[string]map[string]any
}

func newDB() *DB {
	return &DB{tables: make(map[string]map[string]any)}
}

func (db *DB) Count(table string) int {
	db.mu.Lock()
	defer db.mu.Unlock()
	return len(db.tables[table])
}

// Tx accumulates writes and applies them atomically on Commit.
// Rollback discards all staged writes; it is safe to call after Commit.
type Tx struct {
	db     *DB
	staged []func(*DB)
	done   bool
}

func (db *DB) begin() *Tx { return &Tx{db: db} }

func (tx *Tx) Insert(table, key string, value any) error {
	if tx.done {
		return errors.New("transaction already finished")
	}
	tx.staged = append(tx.staged, func(db *DB) {
		if db.tables[table] == nil {
			db.tables[table] = make(map[string]any)
		}
		db.tables[table][key] = value
	})
	return nil
}

func (tx *Tx) Commit() error {
	if tx.done {
		return errors.New("transaction already finished")
	}
	tx.done = true
	tx.db.mu.Lock()
	defer tx.db.mu.Unlock()
	for _, fn := range tx.staged {
		fn(tx.db)
	}
	return nil
}

// Rollback is a no-op after a successful Commit, so it is safe to defer unconditionally.
func (tx *Tx) Rollback() error {
	tx.done = true
	return nil
}

// --- Pattern implementation ---

// RunInTx executes fn inside a single transaction.
// If fn returns an error the transaction is rolled back; otherwise it is committed.
// Deferred Rollback after a successful Commit is intentionally a no-op.
func RunInTx(ctx context.Context, db *DB, fn func(*Tx) error) error {
	tx := db.begin()
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// PlaceOrder writes an order and its first item atomically.
// If either insert fails, neither row is persisted.
func PlaceOrder(ctx context.Context, db *DB, orderID, itemID string) error {
	return RunInTx(ctx, db, func(tx *Tx) error {
		if err := tx.Insert("orders", orderID, orderID); err != nil {
			return err
		}
		return tx.Insert("order_items", itemID, orderID)
	})
}

func main() {
	ctx := context.Background()
	db := newDB()

	// Happy path: both rows land atomically.
	fmt.Println("placing order ORD-001...")
	if err := PlaceOrder(ctx, db, "ORD-001", "ITEM-A"); err != nil {
		fmt.Println("  error:", err)
	} else {
		fmt.Printf("  committed: orders=%d  order_items=%d\n",
			db.Count("orders"), db.Count("order_items"))
	}

	// Error path: fn returns an error so nothing is written.
	fmt.Println("placing order ORD-002 (will fail mid-transaction)...")
	err := RunInTx(ctx, db, func(tx *Tx) error {
		_ = tx.Insert("orders", "ORD-002", "ORD-002")
		// Simulate a constraint violation after the first insert.
		return errors.New("inventory: item ITEM-B is out of stock")
	})
	fmt.Printf("  error: %v\n", err)
	fmt.Printf("  rolled back: orders=%d (ORD-002 not persisted)\n", db.Count("orders"))
}
