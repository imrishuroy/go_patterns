# Connection Pool

## What is it?

A connection pool maintains a **bounded set of reusable database connections**. Opening a TCP connection and completing a TLS handshake with the database can cost 10-100 ms. A pool amortises that cost by keeping connections alive between queries and lending them to callers instead of opening new ones.

Go's `database/sql.DB` is a built-in connection pool. The defaults are almost never right for production: `MaxOpenConns` defaults to 0 (unlimited), `MaxIdleConns` defaults to 2, and `ConnMaxLifetime` defaults to forever.

---

## How it works

```mermaid
flowchart LR
    Caller -->|Acquire| Pool

    Pool -->|idle conn available| Reuse["Return idle conn\n(cheap)"]
    Pool -->|no idle, open < maxOpen| New["Open new conn\n(TCP + TLS handshake)"]
    Pool -->|open >= maxOpen| Wait["Block until\nconn released"]

    Reuse --> Work["Execute query"]
    New   --> Work
    Wait  --> Work

    Work -->|Release| Pool2["Return to pool"]
    Pool2 -->|idle queue not full| Idle["idle queue"]
    Pool2 -->|idle queue full OR conn expired| Close["Close connection"]

    style Reuse fill:#d1fae5,stroke:#059669
    style Wait fill:#fef3c7,stroke:#d97706
    style Close fill:#fee2e2,stroke:#dc2626
```

```mermaid
sequenceDiagram
    participant G1 as Goroutine 1
    participant G2 as Goroutine 2
    participant Pool

    G1->>Pool: Acquire
    Pool-->>G1: conn-1 (new)
    G2->>Pool: Acquire
    Pool-->>G2: conn-2 (new)
    G1->>Pool: Release(conn-1)
    Note over Pool: conn-1 enters idle queue
    G2->>Pool: Release(conn-2)
    Note over Pool: conn-2 enters idle queue
    G1->>Pool: Acquire
    Pool-->>G1: conn-1 (reused from idle)
    G2->>Pool: Acquire
    Pool-->>G2: conn-2 (reused from idle)
```

---

## Code shape (sql.DB)

```go
func openDB(dsn string) (*sql.DB, error) {
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }
    // Hard cap: requests block when all connections are in use.
    // Without this, a traffic spike opens thousands of connections and crashes the DB.
    db.SetMaxOpenConns(25)

    // Warm connections held after a burst dies down.
    // Set to 1/4 to 1/2 of MaxOpenConns.
    db.SetMaxIdleConns(10)

    // Rotate connections periodically to survive DB restarts and failovers.
    // 5 minutes is a common default.
    db.SetConnMaxLifetime(5 * time.Minute)

    // Release connections idle longer than this.
    // Prevents stale TCP connections silently broken by firewalls.
    db.SetConnMaxIdleTime(2 * time.Minute)

    // Confirm the pool works at startup; fail fast rather than at first query.
    if err := db.PingContext(context.Background()); err != nil {
        return nil, fmt.Errorf("db ping: %w", err)
    }
    return db, nil
}
```

---

## Choosing pool sizes

```mermaid
flowchart LR
    Q{Workload type?}
    Q -->|Short queries\nHTTP handlers| Short["MaxOpenConns: 20-50\nMaxIdleConns: 10-20\nMaxLife: 5m"]
    Q -->|Long transactions\nbatch jobs| Long["MaxOpenConns: 5-15\nMaxIdleConns: 2-5\nMaxLife: 15m"]
    Q -->|Read replicas\nhigh-read service| ReadReplica["MaxOpenConns: 50-100\nMaxIdleConns: 25-50\nMaxLife: 5m"]
```

Rule of thumb: `MaxOpenConns` should be less than the database's `max_connections` divided by the number of application instances. If Postgres allows 200 connections and you run 4 app instances, `MaxOpenConns` should not exceed 50 per instance.

---

## sql.DB default traps

| Setting | Default | Production problem |
|---------|---------|-------------------|
| `MaxOpenConns` | 0 (unlimited) | A traffic spike opens thousands of connections, exhausting the database |
| `MaxIdleConns` | 2 | After a burst, 2 idle conns are kept; subsequent requests pay connection overhead |
| `ConnMaxLifetime` | 0 (forever) | After a DB failover or restart, old connections silently fail on first use |
| `ConnMaxIdleTime` | 0 (forever) | Firewalls silently close idle TCP connections; app gets broken pipe on the next use |

---

## Monitoring pool health

```go
// db.Stats() returns a snapshot; scrape it into a metrics system.
stats := db.Stats()
fmt.Printf(
    "open=%d idle=%d in-use=%d wait-count=%d wait-dur=%s\n",
    stats.OpenConnections,
    stats.Idle,
    stats.InUse,
    stats.WaitCount,
    stats.WaitDuration,
)
```

Alert on:
- `WaitCount` growing: pool is undersized for load.
- `MaxIdleClosed` growing: idle connections are expiring; consider increasing `MaxIdleConns` or `ConnMaxIdleTime`.
- `MaxLifetimeClosed` growing: normal rotation; expect this to be non-zero.

---

## When to use

- Every service that talks to a relational database needs a pool. The question is not whether to pool but how to configure it.
- Tune `MaxOpenConns` down (not to 0) for every production deployment.
- Set `ConnMaxLifetime` and `ConnMaxIdleTime` to protect against stale TCP connections after DB restarts or firewall drops.

---

## What to avoid

- **Do not call `sql.Open` per request.** `sql.Open` returns a pool, not a single connection. It is designed to be created once at startup and reused for the life of the process.
- **Do not set `MaxIdleConns` to 0.** It disables connection reuse entirely; every query pays the full TCP + TLS handshake cost.
- **Do not set `MaxOpenConns` above the database's `max_connections`.** The DB will reject connections with "too many clients" errors.
- **Do not forget to call `db.PingContext` at startup.** The pool opens connections lazily; a misconfigured DSN will not error until the first real query, which may be deep in a request path.

---

## How to run

```bash
# General example (pool mechanics with burst + sequential queries)
go run ./database/connection_pool/

# Real-world example (API service with per-environment pool tuning)
go run ./database/connection_pool/api_service/
```
