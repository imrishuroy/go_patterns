// Real-world example: e-commerce order management using the repository pattern.
//
// OrderRepository abstracts all order persistence. The OrderService applies
// business rules (status transitions, credit checks) without knowing whether
// the backing store is Postgres, MongoDB, or an in-memory map for tests.
package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")

type OrderStatus string

const (
	StatusPending    OrderStatus = "pending"
	StatusConfirmed  OrderStatus = "confirmed"
	StatusShipped    OrderStatus = "shipped"
	StatusDelivered  OrderStatus = "delivered"
	StatusCancelled  OrderStatus = "cancelled"
)

type Order struct {
	ID         string
	CustomerID string
	Items      []OrderItem
	Total      float64
	Status     OrderStatus
	CreatedAt  time.Time
}

type OrderItem struct {
	SKU      string
	Name     string
	Quantity int
	Price    float64
}

// OrderRepository defines the persistence contract for orders.
type OrderRepository interface {
	FindByID(ctx context.Context, id string) (*Order, error)
	FindByCustomerID(ctx context.Context, customerID string) ([]*Order, error)
	Save(ctx context.Context, o *Order) error
	// UpdateStatus advances the order status atomically.
	// It verifies that the current stored status equals expected before writing.
	// In SQL this maps to: UPDATE orders SET status=? WHERE id=? AND status=?
	// returning ErrConflict when 0 rows are affected.
	UpdateStatus(ctx context.Context, id string, expected, next OrderStatus) error
}

// memOrderRepository is the in-memory implementation used in this demo and in unit tests.
type memOrderRepository struct {
	mu     sync.RWMutex
	orders map[string]*Order
}

func newMemOrderRepository() *memOrderRepository {
	return &memOrderRepository{orders: make(map[string]*Order)}
}

func (r *memOrderRepository) FindByID(_ context.Context, id string) (*Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return nil, fmt.Errorf("order %q: %w", id, ErrNotFound)
	}
	clone := *o
	return &clone, nil
}

func (r *memOrderRepository) FindByCustomerID(_ context.Context, customerID string) ([]*Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*Order
	for _, o := range r.orders {
		if o.CustomerID == customerID {
			clone := *o
			result = append(result, &clone)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})
	return result, nil
}

func (r *memOrderRepository) Save(_ context.Context, o *Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	clone := *o
	r.orders[o.ID] = &clone
	return nil
}

func (r *memOrderRepository) UpdateStatus(_ context.Context, id string, expected, next OrderStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.orders[id]
	if !ok {
		return fmt.Errorf("order %q: %w", id, ErrNotFound)
	}
	// Reject the write if the status changed between the caller's read and now.
	// This is the in-memory equivalent of WHERE status = expected in SQL.
	if o.Status != expected {
		return fmt.Errorf("status conflict: expected %s, found %s", expected, o.Status)
	}
	o.Status = next
	return nil
}

// OrderService applies business rules; it has no knowledge of the backing store.
type OrderService struct {
	orders OrderRepository
}

func NewOrderService(repo OrderRepository) *OrderService {
	return &OrderService{orders: repo}
}

var validTransitions = map[OrderStatus][]OrderStatus{
	StatusPending:   {StatusConfirmed, StatusCancelled},
	StatusConfirmed: {StatusShipped, StatusCancelled},
	StatusShipped:   {StatusDelivered},
}

// Advance moves an order to the next status, enforcing the state machine.
func (s *OrderService) Advance(ctx context.Context, orderID string, next OrderStatus) error {
	o, err := s.orders.FindByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("advance: %w", err)
	}
	for _, allowed := range validTransitions[o.Status] {
		if allowed == next {
			// Pass o.Status as expected so UpdateStatus rejects the write if
			// another goroutine already changed the status under the write lock.
			return s.orders.UpdateStatus(ctx, orderID, o.Status, next)
		}
	}
	return fmt.Errorf("advance: cannot transition %s -> %s", o.Status, next)
}

// CustomerHistory returns all orders for a customer in chronological order.
func (s *OrderService) CustomerHistory(ctx context.Context, customerID string) ([]*Order, error) {
	return s.orders.FindByCustomerID(ctx, customerID)
}

func main() {
	ctx := context.Background()
	repo := newMemOrderRepository()
	svc := NewOrderService(repo)

	// Place two orders for the same customer.
	for _, o := range []*Order{
		{
			ID:         "ORD-1001",
			CustomerID: "CUST-42",
			Items:      []OrderItem{{SKU: "SKU-9", Name: "Running Shoes", Quantity: 1, Price: 120.00}},
			Total:      120.00,
			Status:     StatusPending,
			CreatedAt:  time.Now().Add(-48 * time.Hour),
		},
		{
			ID:         "ORD-1002",
			CustomerID: "CUST-42",
			Items:      []OrderItem{{SKU: "SKU-3", Name: "Sports Socks", Quantity: 3, Price: 8.00}},
			Total:      24.00,
			Status:     StatusPending,
			CreatedAt:  time.Now().Add(-24 * time.Hour),
		},
	} {
		_ = repo.Save(ctx, o)
	}

	// Advance ORD-1001 through the fulfilment pipeline.
	steps := []OrderStatus{StatusConfirmed, StatusShipped, StatusDelivered}
	for _, next := range steps {
		if err := svc.Advance(ctx, "ORD-1001", next); err != nil {
			fmt.Println("advance error:", err)
			return
		}
		fmt.Printf("ORD-1001 -> %s\n", next)
	}

	// Attempt an invalid transition.
	err := svc.Advance(ctx, "ORD-1001", StatusCancelled)
	fmt.Println("invalid transition:", err)

	// Cancel ORD-1002.
	_ = svc.Advance(ctx, "ORD-1002", StatusCancelled)
	fmt.Printf("ORD-1002 -> %s\n", StatusCancelled)

	// Print customer history.
	history, _ := svc.CustomerHistory(ctx, "CUST-42")
	fmt.Printf("\norder history for CUST-42 (%d orders):\n", len(history))
	for _, o := range history {
		fmt.Printf("  [%s] total=$%.2f  status=%-10s  items=%d\n",
			o.ID, o.Total, o.Status, len(o.Items))
	}

	// Not found.
	_, err = repo.FindByID(ctx, "ORD-9999")
	fmt.Println("\nmissing order:", errors.Is(err, ErrNotFound))
}
