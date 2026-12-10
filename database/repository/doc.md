# Repository

## What is it?

The repository pattern wraps all data access for a domain entity behind an **interface**. Business logic depends only on that interface; it has no knowledge of SQL, ORMs, or connection details. Swapping the backing store (SQL to NoSQL, production to test double) requires no change to service code.

---

## How it works

```mermaid
flowchart LR
    Service["CatalogService\n(business logic)"] -->|"FindByID, Save, Delete"| Repo["ProductRepository\n(interface)"]

    Repo --> MemImpl["memProductRepository\n(in-memory, tests)"]
    Repo --> SQLImpl["sqlProductRepository\n(Postgres / MySQL)"]
    Repo --> CacheImpl["cachedProductRepository\n(Redis + SQL)"]

    style Repo fill:#fef3c7,stroke:#d97706
    style Service fill:#f0f4ff,stroke:#6366f1
```

The service is wired to a concrete repository at startup (via constructor injection), not at the call site. This keeps the dependency inverted: the service defines what it needs; infrastructure provides it.

```mermaid
sequenceDiagram
    participant Handler as HTTP Handler
    participant Service as CatalogService
    participant Repo as ProductRepository (interface)
    participant DB as SQL Database

    Handler->>Service: Restock("P001", 25)
    Service->>Repo: FindByID(ctx, "P001")
    Repo->>DB: SELECT * FROM products WHERE id = 'P001'
    DB-->>Repo: row
    Repo-->>Service: *Product{Stock: 50}
    Service->>Service: p.Stock += 25
    Service->>Repo: Save(ctx, p)
    Repo->>DB: UPDATE products SET stock = 75 WHERE id = 'P001'
    DB-->>Repo: ok
    Repo-->>Handler: nil
```

---

## Code shape

```go
// Define the contract.
type ProductRepository interface {
    FindByID(ctx context.Context, id string) (*Product, error)
    Save(ctx context.Context, p *Product) error
    Delete(ctx context.Context, id string) error
    ListAll(ctx context.Context) ([]*Product, error)
}

// Service depends on the interface, not the implementation.
type CatalogService struct {
    repo ProductRepository
}

func NewCatalogService(repo ProductRepository) *CatalogService {
    return &CatalogService{repo: repo}
}

// SQL implementation (production).
type sqlProductRepository struct {
    db *sql.DB
}

func (r *sqlProductRepository) FindByID(ctx context.Context, id string) (*Product, error) {
    var p Product
    row := r.db.QueryRowContext(ctx, `SELECT id, name, price, stock FROM products WHERE id = $1`, id)
    if err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, fmt.Errorf("product %q: %w", id, ErrNotFound)
        }
        return nil, err
    }
    return &p, nil
}
```

---

## When to use

- Business logic must be testable without a real database (unit tests use the in-memory repository).
- The same service must work with different storage backends (Postgres in prod, SQLite in CI, Redis cache in front).
- You want a stable layer boundary: HTTP handlers call services; services call repositories; repositories talk to the DB.
- Multiple aggregates need to participate in the same transaction (pass `*sql.Tx` via context or accept it in a `WithTx(tx) ProductRepository` constructor).

---

## What to avoid

- Do not expose ORM-specific types (e.g., `*gorm.DB`, `*ent.Client`) through the interface. The interface should use domain types only.
- Do not add query-builder methods to the interface (e.g., `FindWhere(filters map[string]any)`). Define explicit, named methods for each meaningful query so each has a testable contract.
- Do not let the repository contain business logic. It should only translate between domain types and storage. Validation, computation, and rules belong in the service.
- Do not create one repository per table. Create one per **aggregate root** (the entity that owns its related data). An order repository can write line items; there is no separate line-item repository.

---

## Comparison with related patterns

| | Repository | Active Record | DAO |
|--|--|--|--|
| **Who holds persistence?** | Separate repository object | The domain object itself | Separate data-access object |
| **Testability** | High (swap implementations) | Low (object is tightly coupled to DB) | Medium |
| **Complexity** | Medium (interface + impl) | Low | Low |
| **Used in Go** | Very common | Rare | Common in ORM-heavy codebases |

---

## How to run

```bash
# General example (in-memory product catalog with CRUD operations)
go run ./database/repository/

# Real-world example (e-commerce order management with SQL-shaped repository)
go run ./database/repository/order_store/
```
