# Functional Options

## What is it?

Functional Options is a pattern where **functions are used to configure a struct**. Each option function accepts a pointer to the struct and sets one field. The constructor accepts a variadic slice of option functions and applies them in order.

Adding a new option never changes the constructor signature, so existing callers continue to compile without modification.

---

## How it works

```mermaid
flowchart LR
    Caller -->|"NewServer(\n  WithPort(443),\n  WithTimeout(2s)\n)"| New["NewServer(opts ...Option)"]
    New -->|"apply defaults"| S["Server{defaults}"]
    New -->|"for each opt: opt(&s)"| S2["Server{configured}"]
    S --> S2
    S2 --> Return[return &s]

    style S2 fill:#f0f4ff,stroke:#6366f1
```

**Option application order:**

```mermaid
sequenceDiagram
    participant Caller
    participant NewServer
    participant Server

    Caller->>NewServer: NewServer(WithPort(443), WithTimeout(2s))
    NewServer->>Server: s = defaultServer()
    NewServer->>Server: WithPort(443)(&s), sets s.port = 443
    NewServer->>Server: WithTimeout(2s)(&s), sets s.readTimeout = 2s
    NewServer-->>Caller: return &s
```

---

## Code shape

```go
type Option func(*Server)

func NewServer(opts ...Option) *Server {
    s := &Server{             // safe defaults
        port:         8080,
        readTimeout:  5 * time.Second,
        maxConns:     100,
    }
    for _, opt := range opts {
        opt(s)                // each option modifies exactly what it owns
    }
    return s
}

func WithPort(port int) Option {
    return func(s *Server) {
        s.port = port
    }
}

// Usage
srv := NewServer(
    WithPort(443),
    WithReadTimeout(2 * time.Second),
)
```

---

## When to use

- Many optional parameters, most of which the caller does not need to set.
- Adding new options must not break existing callers (backward compatibility matters).
- Each option may need to encapsulate validation or derived values.
- Immutability after construction is desirable: no setters are exposed after NewXxx returns.
- Library APIs where the caller controls only some settings.

---

## What to avoid

- Do not use this pattern when all parameters are required. A plain constructor with explicit arguments is clearer.
- Avoid option functions that set more than one logically unrelated field. Split them into separate options.
- Do not silently ignore invalid values inside an option. Return an error or panic early so callers find bugs immediately.

---

## Comparison with related patterns

| | Functional Options | Configuration Struct | Configuration Object |
|--|--|--|--|
| **Constructor signature** | Stable as options grow | Changes when Config grows | Fixed (no args) |
| **Mutability after creation** | Immutable | Immutable | Mutable via setters |
| **Defaults** | Easy to encode per option | Caller must set all fields | Set in constructor body |
| **Validation** | Inside each option function | Inside factory function | Inside each setter |
| **Best for** | Library APIs, many optional params | Internal config, grouped settings | Step-by-step or conditional setup |

---

## How to run

```bash
# General example (server with default and custom options)
go run ./creational/functional_options/

# Real-world example (push notification client with retry and auth options)
go run ./creational/functional_options/notification_client/
```
