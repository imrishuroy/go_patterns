# Cache with Map and sync.RWMutex

## What is it?

A cache built from a plain Go `map` guarded by a `sync.RWMutex`. **Multiple goroutines can read simultaneously** (shared read lock), but writes take an exclusive lock that blocks all readers until the write completes.

This is the go-to cache when you control the value type, writes are infrequent, and you want type safety without interface casting.

---

## How it works

```mermaid
flowchart LR
    R1[Reader 1] -->|RLock| M[map data]
    R2[Reader 2] -->|RLock| M
    R3[Reader 3] -->|RLock| M
    W[Writer] -->|"Lock (exclusive)"| M

    style M fill:#dbeafe,stroke:#2563eb
    style W fill:#fef3c7,stroke:#d97706
```

`RLock` and `RUnlock` allow any number of concurrent readers. `Lock` and `Unlock` are exclusive: the writer waits until all current readers have released, then blocks new readers until it finishes.

---

## Code shape

```go
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    v, ok := c.data[key]
    return v, ok
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}
```

---

## When to use

- Read-heavy workloads with occasional writes (config values, feature flags, computed results).
- When you need a specific value type (`map[string]MyStruct`) and want compile-time safety.
- When you need fine-grained operations like `Delete`, batch updates, or iteration.

---

## What to avoid

- **Using a plain `Mutex` instead of `RWMutex`.** A plain mutex serializes all readers even when no write is in progress. For a read-heavy cache, this causes unnecessary contention.
- **Holding the lock during expensive work.** Only lock around the map access. If computing the value to store is slow, compute it first, then lock and store.
- **Copying the mutex.** A `sync.RWMutex` must not be copied after first use. Always store the cache on a pointer receiver or pass it by pointer.

---

## Comparison: map+RWMutex vs sync.Map

| | map + RWMutex | sync.Map |
|-|-------------|----------|
| Type safety | yes (generics possible) | no (requires casting) |
| Write-heavy workloads | better | worse |
| Read-heavy (many goroutines) | good | better |
| Fine-grained ops (Delete, range) | easy | available but verbose |

---

## How to run

```bash
# General example (concurrent readers and writer)
go run ./stability/caching/map/

# Real-world example (DNS resolver cache)
go run ./stability/caching/map/dns_cache/
```
