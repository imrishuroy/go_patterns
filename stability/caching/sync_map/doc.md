# Cache with sync.Map

## What is it?

`sync.Map` is a **concurrent map built into the standard library**, optimized for two specific access patterns:

1. Each key is written once and read many times (append-only or mostly-static data).
2. Many goroutines read disjoint sets of keys (each key is owned by one goroutine).

Outside these patterns, a plain `map` guarded by `sync.RWMutex` will typically perform better.

---

## How it works

```mermaid
flowchart TD
    Load[Load key] --> ReadMap{read map\ncopy}
    ReadMap -->|hit, no lock| Return[return value]
    ReadMap -->|miss| DirtyMap[dirty map\nunder mutex]
    DirtyMap -->|found| Return
    DirtyMap -->|enough misses| Promote[promote dirty -> read]

    Store[Store key] --> DirtyMap
```

`sync.Map` maintains two internal maps: a lock-free "read" map for the common case, and a mutex-guarded "dirty" map for new writes. After enough cache misses, the dirty map is promoted to the read map atomically.

---

## Code shape

```go
var m sync.Map

// Store
m.Store("key", "value")

// Load
if v, ok := m.Load("key"); ok {
    s := v.(string) // type assertion required; sync.Map stores any
}

// Store only if absent (safe under concurrency)
actual, loaded := m.LoadOrStore("key", "default")

// Iterate all entries
m.Range(func(k, v any) bool {
    fmt.Println(k, v)
    return true // return false to stop
})
```

---

## When to use

- Application config loaded at startup and read by every request handler.
- Route tables, feature-flag maps, or service registries that are written rarely and read on every hot path.
- When the key space is large and goroutines tend to access different keys.

---

## What to avoid

- **Write-heavy workloads.** Each write triggers dirty-map promotion overhead. Use `map + sync.RWMutex` when writes are frequent.
- **Forgetting the type assertion.** `sync.Map` stores `any`. Asserting the wrong type panics at runtime. Consider a typed wrapper (shown in the code) to centralize assertions.
- **Using it everywhere "just in case".** The standard library docs explicitly say to prefer a plain map with a mutex unless one of the two specific patterns applies.

---

## Comparison with map + RWMutex

| | sync.Map | map + RWMutex |
|-|----------|--------------|
| Type safety | no (interface{}) | yes |
| Write-heavy | worse | better |
| Read-heavy (many goroutines) | better | good |
| LoadOrStore, Range | built-in | manual |

---

## How to run

```bash
# General example (concurrent readers with GetOrSet default)
go run ./stability/caching/sync_map/

# Real-world example (feature flags store with high read concurrency)
go run ./stability/caching/sync_map/feature_flags/
```
