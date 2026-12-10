package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("not found")

// Product is a catalog item in a retail system.
type Product struct {
	ID    string
	Name  string
	Price float64
	Stock int
}

// ProductRepository is the data access contract for products.
// Business logic depends only on this interface, never on a specific driver or ORM.
// Swapping implementations (SQL, NoSQL, in-memory, test double) requires no change to service code.
type ProductRepository interface {
	FindByID(ctx context.Context, id string) (*Product, error)
	Save(ctx context.Context, p *Product) error
	Delete(ctx context.Context, id string) error
	ListAll(ctx context.Context) ([]*Product, error)
}

// memProductRepository is an in-memory ProductRepository backed by a map.
// Use this in unit tests or demos; replace with a SQL implementation in production.
type memProductRepository struct {
	mu       sync.RWMutex
	products map[string]*Product
}

func newMemProductRepository() *memProductRepository {
	return &memProductRepository{products: make(map[string]*Product)}
}

func (r *memProductRepository) FindByID(_ context.Context, id string) (*Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.products[id]
	if !ok {
		return nil, fmt.Errorf("product %q: %w", id, ErrNotFound)
	}
	clone := *p
	return &clone, nil
}

func (r *memProductRepository) Save(_ context.Context, p *Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	clone := *p
	r.products[p.ID] = &clone
	return nil
}

func (r *memProductRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.products[id]; !ok {
		return fmt.Errorf("product %q: %w", id, ErrNotFound)
	}
	delete(r.products, id)
	return nil
}

func (r *memProductRepository) ListAll(_ context.Context) ([]*Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := make([]*Product, 0, len(r.products))
	for _, p := range r.products {
		clone := *p
		list = append(list, &clone)
	}
	return list, nil
}

// CatalogService applies business rules on top of the repository.
// It has no knowledge of how or where products are stored.
type CatalogService struct {
	repo ProductRepository
}

func NewCatalogService(repo ProductRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

// Restock adds units to an existing product.
func (s *CatalogService) Restock(ctx context.Context, id string, units int) error {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("restock: %w", err)
	}
	p.Stock += units
	return s.repo.Save(ctx, p)
}

// Discontinue removes a product from the catalog.
func (s *CatalogService) Discontinue(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func main() {
	ctx := context.Background()

	// Wire the service to the in-memory repository.
	// In production, pass a sqlProductRepository instead -- no service code changes.
	repo := newMemProductRepository()
	svc := NewCatalogService(repo)

	// Seed initial catalog.
	items := []*Product{
		{ID: "P001", Name: "Wireless Headphones", Price: 89.99, Stock: 50},
		{ID: "P002", Name: "USB-C Hub", Price: 34.99, Stock: 120},
		{ID: "P003", Name: "Mechanical Keyboard", Price: 149.00, Stock: 30},
	}
	for _, p := range items {
		_ = repo.Save(ctx, p)
	}

	// Business logic through the service layer.
	if err := svc.Restock(ctx, "P001", 25); err != nil {
		fmt.Println("restock error:", err)
		return
	}
	fmt.Println("restocked P001 by 25 units")

	// Read through the repository to verify.
	p, _ := repo.FindByID(ctx, "P001")
	fmt.Printf("P001 stock after restock: %d\n", p.Stock)

	// Discontinue a product.
	_ = svc.Discontinue(ctx, "P003")
	fmt.Println("discontinued P003")

	// List remaining catalog.
	all, _ := repo.ListAll(ctx)
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	fmt.Printf("\ncatalog (%d products):\n", len(all))
	for _, prod := range all {
		fmt.Printf("  [%s] %-25s $%6.2f   stock: %d\n",
			prod.ID, prod.Name, prod.Price, prod.Stock)
	}

	// Not-found error surfaces cleanly.
	_, err := repo.FindByID(ctx, "P999")
	fmt.Println("\nmissing product:", err)
}
