# Cache with Automatic Cleanup

## What is it?

A cache that assigns a **time-to-live (TTL) to each entry and runs a background goroutine to delete expired entries on a configurable interval**. Without the cleanup goroutine, expired entries would accumulate in memory until they were accessed and evicted lazily. The periodic sweep keeps memory bounded even for keys that are written but never read again.

---

## How it works

```mermaid
flowchart TD
    Set[Set key + TTL] --> Cache[(map\nkey -> Item)]
    Get[Get key] --> Check{item.Expired?}
    Check -->|no| Return[return value]
    Check -->|yes| Miss[return not found]
    Ticker[cleanup ticker\nevery interval] -->|sweep| Scan[scan all entries]
    Scan --> Delete[delete expired\nfrom map]
    Delete --> Cache
```

**Two eviction paths:**

| Path | When | Trade-off |
|------|------|-----------|
| Lazy (in Get) | On access | No background work; stale entries linger if never read |
| Active (cleanup goroutine) | On interval | Bounded memory; small CPU cost per sweep |

Both are implemented here: Get checks expiry inline, and the goroutine sweeps periodically.

---

## Code shape

```go
type Item struct {
    Value      string
    Expiration int64 // Unix nanoseconds
}

func (item Item) Expired() bool {
    return time.Now().UnixNano() > item.Expiration
}

// Get returns a value only when present and not expired.
func (c *AutoCleanupCache) Get(key string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    item, found := c.data[key]
    if !found || item.Expired() {
        return "", false
    }
    return item.Value, true
}

// startCleanup runs in a goroutine, sweeping expired entries on each tick.
func (c *AutoCleanupCache) startCleanup(interval time.Duration) {
    ticker := time.NewTicker(interval)
    for {
        select {
        case <-ticker.C:
            c.deleteExpired()
        case <-c.stop:
            ticker.Stop()
            return
        }
    }
}
```

---

## When to use

- Session tokens, auth cookies, or API rate-limit counters that must expire.
- DNS or computed results that are valid for a fixed duration.
- Any cache where unbounded memory growth would be a problem.

---

## What to avoid

- **Too short a cleanup interval.** Sweeping the entire map every millisecond wastes CPU. Set the interval to roughly 10-50% of the TTL.
- **Forgetting to call Stop().** The cleanup goroutine holds a reference to the cache; if the cache is abandoned without stopping the goroutine, both leak.
- **Not checking expiry inside Get.** An entry can expire between sweeps. If Get does not check expiry, it may return a stale value until the next sweep runs.
- **Using a single global TTL when entries need different lifetimes.** Extend the struct to store a per-entry TTL rather than the cache-level default.

---

## How to run

```bash
# General example (TTL of 1s, cleanup every 500ms, entries expire and are swept)
go run ./stability/caching/automatic_cleanup/

# Real-world example (session token store with TTL-based expiry)
go run ./stability/caching/automatic_cleanup/session_store/
```
