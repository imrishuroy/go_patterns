# Fluent Interfaces

## What is it?

A Fluent Interface lets you **chain method calls by returning the receiver from every builder method**. The chain reads like a sentence and makes the construction of complex objects expressive and self-documenting.

A terminal method (Build, Do, Execute) ends the chain and produces the finished object or result.

---

## How it works

```mermaid
flowchart LR
    New["NewQuery()"] --> From["From(orders)"] --> Sel["Select(id, total)"]
    Sel --> Where1["Where(status='pending')"]
    Where1 --> Where2["Where(total > 100)"]
    Where2 --> Order["OrderBy(created_at DESC)"]
    Order --> Lim["Limit(50)"]
    Lim --> Build["Build()"]
    Build --> SQL["SELECT id, total FROM orders\nWHERE status='pending'\nAND total > 100\nORDER BY created_at DESC LIMIT 50"]

    style Build fill:#f0f4ff,stroke:#6366f1
    style SQL fill:#f0fdf4,stroke:#22c55e
```

---

## Code shape

```go
// Builder method: modify state, then return the receiver.
func (q *QueryBuilder) Where(condition string) *QueryBuilder {
    q.conditions = append(q.conditions, condition)
    return q   // returning *QueryBuilder enables chaining
}

// Terminal method: no return of receiver; produces the final result.
// Returns (string, error) so callers can detect missing required steps.
func (q *QueryBuilder) Build() (string, error) {
    if q.table == "" {
        return "", errors.New("query: From() must be called before Build()")
    }
    // assemble and return the final value
}

// Usage
sql, err := NewQuery().
    From("orders").
    Where("status = 'pending'").
    Limit(50).
    Build()
```

---

## When to use

- **Builder patterns.** Constructing complex objects step-by-step where the order of steps is natural to express (SQL queries, HTTP requests, email messages).
- **Configuration APIs.** Setting up objects with many optional parameters when the caller benefits from a readable, ordered sequence of calls.
- **Test DSLs.** Writing expressive test assertions or fixtures that read like specifications.
- **Domain-Specific Languages.** Any API where readability and expressiveness matter more than brevity.

---

## What to avoid

- Do not share a builder between goroutines without synchronization. The receiver is mutable state.
- Do not use fluent interfaces when configuration steps must run conditionally after construction is complete. Use a Configuration Object (setter-based) instead, which allows post-creation modification without rebuilding.
- Avoid chains so long they become hard to read. Break them into named intermediate builders if the chain exceeds about 10 methods.

---

## Comparison with related patterns

| | Fluent Interface | Functional Options | Configuration Object |
|--|--|--|--|
| **Method chaining** | Yes (core feature) | No | No |
| **Mutable after terminal** | No (Build() finishes it) | No | Yes |
| **Order of steps** | Caller controlled | Not ordered | Not ordered |
| **Best for** | Sequential, readable construction | Many optional params | Conditional, staged setup |

---

## How to run

```bash
# General example (SQL query builder)
go run ./creational/fluent_interfaces/

# Real-world example (HTTP request builder with headers and body)
go run ./creational/fluent_interfaces/http_request/
```
