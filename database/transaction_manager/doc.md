# Transaction Manager (Unit of Work)

## What is it?

The transaction manager pattern wraps a group of database writes in a single helper so that callers never scatter `Begin`, `Commit`, or `Rollback` calls across the codebase. Business logic passes a function to `RunInTx`; the wrapper handles the transaction lifecycle atomically.

---

## How it works

```mermaid
flowchart TD
    Caller -->|"RunInTx(ctx, db, fn)"| RTx["RunInTx"]
    RTx -->|"db.BeginTx"| TX["Transaction"]
    RTx -->|"defer Rollback"| TX
    RTx -->|"fn(tx)"| Work["Business Logic\n(INSERT, UPDATE, DELETE)"]
    Work -->|"error"| Rollback["Rollback\n(no partial writes)"]
    Work -->|"nil"| Commit["Commit\n(all writes land atomically)"]

    style TX fill:#fef3c7,stroke:#d97706
    style Commit fill:#d1fae5,stroke:#059669
    style Rollback fill:#fee2e2,stroke:#dc2626
```

```mermaid
sequenceDiagram
    participant Caller
    participant RunInTx
    participant DB

    Caller->>RunInTx: RunInTx(ctx, db, fn)
    RunInTx->>DB: BeginTx
    DB-->>RunInTx: tx
    RunInTx->>RunInTx: defer tx.Rollback()
    RunInTx->>Caller: fn(tx) -- caller does inserts/updates
    alt fn returns nil
        RunInTx->>DB: tx.Commit()
        Note over DB: all writes applied atomically
    else fn returns error
        Note over RunInTx: deferred Rollback fires
        RunInTx->>DB: tx.Rollback()
        Note over DB: no writes applied
    end
```

---

## Code shape

```go
func RunInTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer tx.Rollback() // safe no-op after a successful Commit

    if err := fn(tx); err != nil {
        return err
    }
    return tx.Commit()
}

// Usage: callers pass a closure; transaction details stay out of business code.
err := RunInTx(ctx, db, func(tx *sql.Tx) error {
    if _, err := tx.ExecContext(ctx, insertOrder, orderID); err != nil {
        return err
    }
    _, err := tx.ExecContext(ctx, insertLineItem, orderID, itemID)
    return err
})
```

---

## Why deferred Rollback is always safe

After `Commit` succeeds, the transaction is closed. A subsequent `Rollback` on a closed transaction returns an error that `RunInTx` ignores (via `_ = tx.Rollback()` or just `defer tx.Rollback()`). This is intentional: the deferred call is a safety net for the error path, not a real rollback attempt.

---

## When to use

- Multiple tables must be updated together and partial success is unacceptable (order + inventory + payment).
- Repository methods need to participate in a caller-controlled transaction without knowing about each other.
- Keeping `Begin`/`Commit`/`Rollback` out of business logic to reduce duplication and mistakes.

---

## What to avoid

- Do not call `tx.Commit()` and then let the deferred `tx.Rollback()` also attempt to roll back. The rollback will silently fail (the tx is already closed), which is fine, but log the error if you need to know.
- Do not pass `tx` to goroutines. `*sql.Tx` is not safe for concurrent use.
- Do not begin a transaction and hold it open while making external HTTP calls or doing long work. Long-held transactions block row-level locks and inflate connection pool pressure.
- Do not nest `RunInTx` calls naively. The inner `BeginTx` starts a separate transaction, not a savepoint. Use savepoints or propagate `tx` via context if you need nested transactionality.

---

## How to run

```bash
# General example
go run ./database/transaction_manager/

# Real-world example (food delivery order placement)
go run ./database/transaction_manager/order_placement/
```
