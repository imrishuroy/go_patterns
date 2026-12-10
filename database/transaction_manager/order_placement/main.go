// Real-world example: a food delivery platform places an order atomically.
//
// Three tables must all succeed together -- orders, order_items, and payments.
// If the payment record cannot be created (e.g. insufficient funds), neither
// the order nor the line items are written. RunInTx guarantees this.
//
// In production, replace the simulated DB with *sql.DB and *sql.Tx from database/sql.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// --- Minimal DB/Tx simulation ---

type DB struct {
	mu     sync.Mutex
	tables map[string]map[string]any
}

func newDB() *DB { return &DB{tables: make(map[string]map[string]any)} }

func (db *DB) Count(table string) int {
	db.mu.Lock()
	defer db.mu.Unlock()
	return len(db.tables[table])
}

func (db *DB) Keys(table string) []string {
	db.mu.Lock()
	defer db.mu.Unlock()
	keys := make([]string, 0, len(db.tables[table]))
	for k := range db.tables[table] {
		keys = append(keys, k)
	}
	return keys
}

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

func (tx *Tx) Rollback() error { tx.done = true; return nil }

func RunInTx(ctx context.Context, db *DB, fn func(*Tx) error) error {
	tx := db.begin()
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Domain types ---

type LineItem struct {
	ItemID string
	Name   string
	Price  float64
	Qty    int
}

type Order struct {
	ID         string
	CustomerID string
	Items      []LineItem
	Total      float64
}

type Payment struct {
	OrderID string
	Amount  float64
	Method  string
}

// --- Service ---

var ErrPaymentDeclined = errors.New("payment declined")

// placeOrder writes the order, its line items, and the payment record atomically.
func placeOrder(ctx context.Context, db *DB, o Order, p Payment, paymentShouldFail bool) error {
	return RunInTx(ctx, db, func(tx *Tx) error {
		// 1. Insert the parent order row.
		if err := tx.Insert("orders", o.ID, o); err != nil {
			return fmt.Errorf("insert order: %w", err)
		}

		// 2. Insert each line item.
		for _, item := range o.Items {
			key := o.ID + ":" + item.ItemID
			if err := tx.Insert("order_items", key, item); err != nil {
				return fmt.Errorf("insert item %s: %w", item.ItemID, err)
			}
		}

		// 3. Insert the payment record.
		// If this step fails, nothing above is persisted.
		if paymentShouldFail {
			return ErrPaymentDeclined
		}
		return tx.Insert("payments", p.OrderID, p)
	})
}

func main() {
	ctx := context.Background()
	db := newDB()

	sandwich := LineItem{ItemID: "SKU-001", Name: "Chicken Tikka Wrap", Price: 12.50, Qty: 2}
	drink := LineItem{ItemID: "SKU-002", Name: "Mango Lassi", Price: 4.00, Qty: 1}

	// --- Scenario 1: successful order ---
	o1 := Order{
		ID:         "ORD-7841",
		CustomerID: "CUST-99",
		Items:      []LineItem{sandwich, drink},
		Total:      29.00,
	}
	p1 := Payment{OrderID: "ORD-7841", Amount: 29.00, Method: "credit_card"}

	fmt.Println("scenario 1: successful order placement")
	if err := placeOrder(ctx, db, o1, p1, false); err != nil {
		fmt.Println("  error:", err)
	} else {
		fmt.Printf("  committed: orders=%d  order_items=%d  payments=%d\n",
			db.Count("orders"), db.Count("order_items"), db.Count("payments"))
	}

	// --- Scenario 2: payment declined mid-transaction ---
	o2 := Order{
		ID:         "ORD-7842",
		CustomerID: "CUST-100",
		Items:      []LineItem{sandwich},
		Total:      25.00,
	}
	p2 := Payment{OrderID: "ORD-7842", Amount: 25.00, Method: "credit_card"}

	fmt.Println("\nscenario 2: payment declined after items inserted")
	if err := placeOrder(ctx, db, o2, p2, true); err != nil {
		fmt.Printf("  error: %v\n", err)
		fmt.Printf("  rolled back: orders=%d (ORD-7842 not persisted)\n", db.Count("orders"))
	}
}
