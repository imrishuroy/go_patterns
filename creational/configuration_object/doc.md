# Configuration Object

## What is it?

The Configuration Object pattern creates a struct with **sensible defaults, then exposes setter methods** to modify individual fields. Configuration happens after construction and can be conditional or spread across multiple call sites.

---

## How it works

```mermaid
flowchart LR
    New["NewLogger()"] -->|"returns object\nwith defaults"| L["Logger{name:app\nlevel:INFO\noutput:stdout}"]
    L -->|"SetName(auth)"| L2["Logger{name:auth\nlevel:INFO\noutput:stdout}"]
    L2 -->|"SetLevel(DEBUG)"| L3["Logger{name:auth\nlevel:DEBUG\noutput:stdout}"]
    L3 -->|"SetOutput(&buf)"| L4["Logger{name:auth\nlevel:DEBUG\noutput:buf}"]

    style L4 fill:#f0f4ff,stroke:#6366f1
```

---

## Code shape

```go
type Logger struct {
    name   string
    level  string
    output io.Writer
}

func NewLogger() *Logger {
    return &Logger{           // defaults baked in here
        name:   "app",
        level:  "INFO",
        output: os.Stdout,
    }
}

func (l *Logger) SetName(name string)   { l.name = name }
func (l *Logger) SetLevel(level string) { l.level = level }
func (l *Logger) SetOutput(w io.Writer) { l.output = w }

// Usage
log := NewLogger()
if cfg.Verbose {
    log.SetLevel("DEBUG")  // conditional configuration after creation
}
log.Info("ready")
```

---

## When to use

- Default construction is simple, but configuration is optional or conditional.
- Configuration happens at different points in time (for example, some setters depend on runtime values not known at startup).
- Mutability after creation is acceptable and expected.
- You want to avoid passing many arguments to a constructor.
- The object will be tested with different configurations injected via setters.

---

## What to avoid

- Do not use setters that callers must call in a specific order. If ordering matters, use a builder (fluent interface) or factory function instead.
- Avoid exposing setters after the object is in active use if concurrent access is possible. Either protect them with a mutex or switch to an immutable pattern.
- Do not omit sensible defaults. A caller should be able to call NewXxx() and start using the object immediately.

---

## Comparison with related patterns

| | Configuration Object | Functional Options | Fluent Interface |
|--|--|--|--|
| **Mutable after creation** | Yes | No | No (terminal Build()) |
| **Method chaining** | No | No | Yes |
| **Defaults** | In constructor | In NewXxx body | In constructor |
| **Best for** | Conditional, staged setup | Library APIs, many optional params | Step-by-step, ordered setup |

---

## How to run

```bash
# General example (logger configured with setters)
go run ./creational/configuration_object/

# Real-world example (S3 uploader configured step-by-step)
go run ./creational/configuration_object/s3_uploader/
```
