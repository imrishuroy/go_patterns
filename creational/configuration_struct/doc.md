# Configuration Struct and Factory

## What is it?

The Configuration Struct and Factory pattern groups all settings into a plain struct (Config), then passes that struct to a factory function that **validates the input, applies defaults, and returns a ready-to-use object**.

The caller sets only the fields they care about. The factory is the single place where validation and defaults live.

---

## How it works

```mermaid
flowchart LR
    Caller -->|"Config{Host: redis\nPort: 6379}"| Factory["NewCacheClient(cfg Config)"]
    Factory -->|validate required fields| V{Valid?}
    V -->|No| Err[return nil, error]
    V -->|Yes| Defaults["fill zero fields\nwith defaults"]
    Defaults --> Build["build CacheClient"]
    Build --> Return[return client, nil]

    style Return fill:#f0f4ff,stroke:#6366f1
    style Err fill:#fff0f0,stroke:#ef4444
```

---

## Code shape

```go
type Config struct {
    Host        string
    Port        int
    MaxIdle     int           // optional: defaults to 5 if zero
    DialTimeout time.Duration // optional: defaults to 3s if zero
}

func NewCacheClient(cfg Config) (*CacheClient, error) {
    if cfg.Host == "" {
        return nil, errors.New("cache: host is required")
    }
    if cfg.MaxIdle <= 0 {
        cfg.MaxIdle = 5    // default applied inside factory
    }
    return &CacheClient{...}, nil
}

// Usage
client, err := NewCacheClient(Config{
    Host: "redis.internal",
    Port: 6379,
})
```

---

## When to use

- Configuration values are naturally grouped and passed together.
- Object creation requires validation or processing before the object is usable.
- Configuration needs to be passed across package boundaries or stored and reused.
- Simple, readable object creation is more important than a stable signature.

---

## What to avoid

- Do not use this pattern for objects with many optional parameters. As Config grows, callers must remember which fields are required and which default. Functional Options handle that more cleanly.
- Do not silently ignore invalid values in the factory. Return an error or panic so callers find bugs immediately.
- Avoid embedding a Config struct inside the object itself if callers might mutate it after construction.

---

## Comparison with related patterns

| | Config Struct | Functional Options | Configuration Object |
|--|--|--|--|
| **Signature stability** | Changes when Config grows | Stable | Stable |
| **Validation** | Centralized in factory | Distributed across options | Distributed across setters |
| **Defaults** | Applied in factory | Encoded per option | Applied in constructor body |
| **Best for** | Grouped settings, cross-package config | Many optional params, library APIs | Step-by-step or conditional setup |

---

## How to run

```bash
# General example (cache client created from a config struct)
go run ./creational/configuration_struct/

# Real-world example (Kafka consumer group configured from a config struct)
go run ./creational/configuration_struct/kafka_consumer/
```
