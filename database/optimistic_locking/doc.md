# Optimistic Locking

## What is it?

Optimistic locking prevents **lost updates** in concurrent systems without holding row-level database locks. Each row carries a `version` integer. When a writer updates a row, it checks that the version still matches what it read. If another writer already incremented the version, the update affects 0 rows -- a conflict -- and the caller retries with a fresh read.

Optimistic because it assumes conflicts are rare and checks only at write time, rather than holding a lock for the duration of the read-modify-write cycle.

---

## How it works

```mermaid
sequenceDiagram
    participant W1 as Writer 1
    participant W2 as Writer 2
    participant DB as Database

    W1->>DB: SELECT balance, version FROM accounts WHERE id='ACC-1'
    W2->>DB: SELECT balance, version FROM accounts WHERE id='ACC-1'
    DB-->>W1: balance=1000, version=3
    DB-->>W2: balance=1000, version=3

    W1->>W1: balance += 500 --> 1500
    W2->>W2: balance += 200 --> 1200

    W1->>DB: UPDATE accounts SET balance=1500, version=4 WHERE id='ACC-1' AND version=3
    DB-->>W1: 1 row affected -- commit

    W2->>DB: UPDATE accounts SET balance=1200, version=4 WHERE id='ACC-1' AND version=3
    DB-->>W2: 0 rows affected -- conflict (version is now 4, not 3)

    W2->>DB: SELECT balance, version FROM accounts WHERE id='ACC-1'
    DB-->>W2: balance=1500, version=4
    W2->>W2: balance += 200 --> 1700
    W2->>DB: UPDATE accounts SET balance=1700, version=5 WHERE id='ACC-1' AND version=4
    DB-->>W2: 1 row affected -- commit
```

---

## Code shape

```go
// The version column lives on the row; it is incremented by the database on every write.
type Account struct {
    ID      string
    Balance int64
    Version int
}

// Get reads the row AND its current version.
func (s *Store) Get(ctx context.Context, id string) (Account, error) { ... }

// Update succeeds only when the version matches.
// In SQL: UPDATE accounts SET balance=?, version=version+1
//         WHERE id=? AND version=?
// If 0 rows affected --> ErrConflict.
func (s *Store) Update(ctx context.Context, a Account) error {
    result, err := s.db.ExecContext(ctx,
        `UPDATE accounts SET balance=?, version=version+1 WHERE id=? AND version=?`,
        a.Balance, a.ID, a.Version)
    if err != nil {
        return err
    }
    n, _ := result.RowsAffected()
    if n == 0 {
        return ErrConflict
    }
    return nil
}

// Caller retries on ErrConflict with a fresh read.
func Deposit(ctx context.Context, store *Store, id string, amount int64) error {
    for range 10 {
        a, err := store.Get(ctx, id)
        if err != nil { return err }
        a.Balance += amount
        if err := store.Update(ctx, a); err == nil { return nil }
        if !errors.Is(err, ErrConflict)              { return err }
        // re-read on next iteration
    }
    return errors.New("too many conflicts")
}
```

---

## When to use

- **Low contention, rare conflicts.** Optimistic locking shines when multiple writers touching the same row at the same time is uncommon. High-contention rows (global counters, hot leaderboards) will retry constantly.
- **Short read-modify-write cycles.** The window between read and write should be small. Never hold the read result across a network call or user interaction before writing.
- **Non-idempotent operations that must not be duplicated.** A deposit or inventory decrement must apply exactly once; retrying a conflicted version means retrying with a fresh read, not re-applying the same delta.
- **When pessimistic locking is too expensive.** `SELECT ... FOR UPDATE` holds a row lock for the duration of the transaction; under moderate load this causes lock queuing. Optimistic locking removes server-side locking entirely.

---

## What to avoid

- **High-contention rows.** If many writers race on the same row (e.g., a shared counter incremented per request), conflicts become the common case and retry loops waste CPU. Use a dedicated counter table or an atomic increment (`UPDATE ... SET count = count + 1`) instead.
- **Non-retriable operations inside the retry loop.** The loop body must be safe to run multiple times. External API calls or emails sent inside the retry block will fire once per retry attempt.
- **Unbounded retry loops.** Always cap retries and return an error. An infinite loop under sustained contention will starve other goroutines.
- **Forgetting to increment the version column in the UPDATE.** The version must be managed by the same statement that changes the data, never as a separate update. If using an ORM, verify it emits the `version = version + 1` clause.

---

## Optimistic vs pessimistic locking

| | Optimistic | Pessimistic |
|--|--|--|
| **Lock held?** | No | Yes (`SELECT FOR UPDATE`) |
| **Conflict detection** | At write time (0 rows affected) | At read time (blocks concurrent readers) |
| **Throughput under low contention** | High | Lower (lock overhead) |
| **Throughput under high contention** | Lower (retries) | Higher (writers queue, no wasted retries) |
| **Risk** | Lost update if version not checked | Deadlock if locks acquired in wrong order |

---

## How to run

```bash
# General example (concurrent bank deposits with retry)
go run ./database/optimistic_locking/

# Real-world example (warehouse inventory reservation)
go run ./database/optimistic_locking/inventory_update/
```
