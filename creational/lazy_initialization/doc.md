# Lazy Initialization

## What is it?

Lazy Initialization defers the creation of an expensive object **until the first time it is needed**, rather than at program startup. In Go, `sync.Once` is the standard mechanism: it guarantees that an initialization function runs exactly once, even if many goroutines call it simultaneously.

---

## How it works

```mermaid
flowchart TD
    Call["GetDB() called"] --> Check{"once.Do\nalready run?"}
    Check -->|No, first call| Init["run init:\nopen connection pool\nstore in package var"]
    Check -->|Yes, subsequent call| Return["return existing instance"]
    Init --> Return

    style Init fill:#fef3c7,stroke:#d97706
    style Return fill:#f0f4ff,stroke:#6366f1
```

**Concurrent safety:**

```mermaid
sequenceDiagram
    participant G1 as Goroutine 1
    participant G2 as Goroutine 2
    participant G3 as Goroutine 3
    participant Once as sync.Once
    participant DB as DB pool

    G1->>Once: Do(init)
    Note over Once: init not yet run, start it
    G2->>Once: Do(init)
    Note over Once: init is running, wait
    G3->>Once: Do(init)
    Note over Once: init is running, wait
    Once->>DB: open connection pool
    DB-->>Once: done
    Once-->>G1: return db
    Once-->>G2: same db
    Once-->>G3: same db
```

---

## Code shape

```go
var (
    instance *DB
    once     sync.Once
)

func GetDB(cfg Config) *DB {
    once.Do(func() {
        // This block runs exactly once across all goroutines.
        instance = &DB{dsn: cfg.DSN}
    })
    return instance
}
```

---

## When to use

- Creating expensive resources only when actually needed: database pools, gRPC connections, loaded ML models.
- Singleton patterns where the object must exist at most once per process.
- Deferring startup work that may not be needed in every execution path (a CLI tool that connects to the DB only for certain subcommands).
- Avoiding the "init order" problem: the object is created only after the config it depends on is ready.

---

## What to avoid

- **Do not store configuration inside the package-level var if it may change.** The first caller wins; subsequent callers with different config are silently ignored.
- **Do not use sync.Once if the init function can legitimately fail and you need to retry.** Once the function runs, it is never called again, even on error. For retriable init, use a mutex and an error flag instead.
- **Do not call GetDB before config is loaded.** If the first call happens before the config is fully populated, the instance will be misconfigured for the lifetime of the process.

---

## sync.Once vs alternatives

| | sync.Once | init() function | Global var |
|--|--|--|--|
| **When runs** | First call to Do() | Program startup | Program startup |
| **Can use runtime values** | Yes | No | No |
| **Thread safe** | Yes | Yes | Only for reads |
| **Retriable on error** | No | No | No |
| **Best for** | Lazy singletons, deferred init | Package-level constants | Simple pre-computed values |

---

## How to run

```bash
# General example (lazy DB pool, sequential and concurrent access)
go run ./creational/lazy_initialization/

# Real-world example (feature flag config loaded once from environment)
go run ./creational/lazy_initialization/feature_flags/
```
