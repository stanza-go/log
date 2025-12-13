# log

A strongly opinionated, high-performance structured logging package for Go services.

## Philosophy

When starting a new HTTP/gRPC service, I prefer to spend zero time thinking about logging — which library to use, how to
format logs, or how to include request context. I just want it done, the same way, every time.

This package trades flexibility for simplicity: **fewer choices, more focus on business logic**.

Core principles:

- **Convention over configuration** — sensible defaults, minimal setup
- **Context-aware** — correlation IDs flow automatically from request context
- **Environment-aware** — pretty output for local, compact JSON for production
- **Structured logging** — typed fields, no string interpolation
- **Automatic metadata** — caller location and function name on every log
- **High performance** — Zap-level efficiency with buffer pooling and zero-allocation encoding

## Installation

```bash
go get github.com/stanza-go/log
```

## Prerequisites

This package depends on [`stanza-go/config`](https://github.com/stanza-go/config) for configuration management. Ensure the config package is initialized before using `log.FromContext()`.

## Quick Start

```go
package main

import (
    "context"

    "github.com/stanza-go/log"
)

func main() {
    ctx := context.Background()
    logger := log.FromContext(ctx)

    logger.Info("Server started", log.Int("port", 8080))
}
```

**Output (production):**

```json
{"level":"INFO","ts":"2024-12-10T15:30:00.123456Z","msg":"Server started","caller":"cmd/main.go:14","func":"main.main","port":8080}
```

**Output (local development):**

```json
{
  "level": "INFO",
  "ts": "2024-12-10T15:30:00.123456Z",
  "msg": "Server started",
  "caller": "cmd/main.go:14",
  "func": "main.main",
  "port": 8080
}
```

## Opinions

| Opinion                                         | Reasoning                                             |
|-------------------------------------------------|-------------------------------------------------------|
| Always output JSON                              | Machine-readable, works with log aggregators          |
| Pretty JSON for `local` env, compact for others | Readable locally, efficient in production             |
| Correlation ID extracted from context           | Distributed tracing without manual plumbing           |
| Automatic caller and function name              | Debug faster without adding boilerplate               |
| Stacktrace captured on `Err()` field            | Know exactly where errors originate                   |
| Immutable loggers                               | Safe to pass around, no shared state bugs             |
| Four log levels only                            | DEBUG, INFO, WARN, ERROR — no TRACE, FATAL, or PANIC  |

## Configuration

The logger is configured via two config keys:

| Config Key    | Valid Values                     | Description                         |
|---------------|----------------------------------|-------------------------------------|
| `log.encoder` | `json`, `pretty_json`            | Output format (compact vs indented) |
| `log.level`   | `debug`, `info`, `warn`, `error` | Minimum level (logs at this level and above are output) |

**Level hierarchy** (lowest to highest): `debug` < `info` < `warn` < `error`

Example: `log.level: info` outputs `info`, `warn`, `error` (filters out `debug`)

### Environment-Based Defaults

When config values are not explicitly set (or invalid), defaults are based on `app.env`:

| Environment | Default Encoder | Default Level |
|-------------|-----------------|---------------|
| `local`     | `pretty_json`   | `debug`       |
| Others      | `json`          | `info`        |

**Priority**: Explicit config value > Environment-based default

### Configuration via YAML

```yaml
# config.yaml
log:
  encoder: json        # Force compact JSON even in local env
  level: debug         # Force debug level even in production
```

### Configuration via Environment Variables

```bash
LOG_ENCODER=pretty_json go run main.go  # Force pretty JSON in any env
LOG_LEVEL=warn go run main.go           # Only warn and error logs
```

## API Reference

### Creating a Logger

```go
logger := log.FromContext(ctx)
```

If the context contains a correlation ID, it is automatically included in all log entries.

### Logging Methods

```go
logger.Debug("message", fields...)
logger.Info("message", fields...)
logger.Warn("message", fields...)
logger.Error("message", fields...)
```

### Adding Persistent Fields

```go
requestLogger := logger.With(
    log.String("request_id", reqID),
    log.String("user_id", userID),
)
```

`With()` returns a new logger; the original is unchanged (immutable).

### Field Constructors

| Function                  | Type            | Example                             |
|---------------------------|-----------------|-------------------------------------|
| `String(key, value)`      | `string`        | `log.String("user_id", "abc123")`   |
| `Int(key, value)`         | `int`           | `log.Int("count", 42)`              |
| `Int64(key, value)`       | `int64`         | `log.Int64("bytes", 1024)`          |
| `Uint64(key, value)`      | `uint64`        | `log.Uint64("id", 999)`             |
| `Float64(key, value)`     | `float64`       | `log.Float64("rate", 3.14)`         |
| `Bool(key, value)`        | `bool`          | `log.Bool("active", true)`          |
| `Time(key, value)`        | `time.Time`     | `log.Time("created_at", t)`         |
| `Duration(key, value)`    | `time.Duration` | `log.Duration("latency", d)`        |
| `Any(key, value)`         | `any`           | `log.Any("data", myStruct)`         |
| `Err(err)`                | `error`         | `log.Err(err)` — includes stacktrace |

### Error Logging with Stacktrace

When you use `Err()`, a stacktrace is automatically captured:

```go
if err := db.Save(user); err != nil {
    logger.Error("Failed to save user", log.Err(err))
}
```

Output includes `error` and `stacktrace` fields:

```json
{"level":"ERROR","msg":"Failed to save user","error":"connection refused","stacktrace":"main.saveUser\n\t/app/main.go:42\n..."}
```

Nil errors are safe — `log.Err(nil)` produces no output.

## Log Entry Fields

Every log entry automatically includes:

| Field   | Key           | Description                              |
|---------|---------------|------------------------------------------|
| Level   | `level`       | DEBUG, INFO, WARN, or ERROR              |
| Time    | `ts`          | UTC timestamp in ISO 8601 with µs        |
| Message | `msg`         | The log message                          |
| Caller  | `caller`      | Source file and line number              |
| Func    | `func`        | Function name (shortened)                |
| CxID    | `cxid`        | Correlation ID (if present in context)   |
| Error   | `error`       | Error message (when using `Err()`)       |
| Stack   | `stacktrace`  | Stack trace (when using `Err()`)         |

## Performance

This package uses Zap-style optimizations for high performance:

- **Buffer pooling** — Reuses buffers via `sync.Pool`
- **Manual JSON encoding** — No reflection, direct buffer writes
- **Zero-allocation fields** — Field constructors don't allocate
- **Proper string escaping** — Handles all UTF-8 edge cases

Benchmark results (Apple M4 Pro):

| Operation | Allocations | Time |
|-----------|-------------|------|
| Info log | 4 allocs | ~862ns |
| Info with fields | 4 allocs | ~941ns |
| Error with stacktrace | 11 allocs | ~2.1µs |
| Disabled level | 0 allocs | ~1.7ns |
| Field constructors | 0 allocs | <1ns |

## String Escaping

The encoder properly handles all edge cases:

- Quotes: `"` → `\"`
- Backslashes: `\` → `\\`
- Newlines/tabs: `\n`, `\t`
- Control characters: `\u0000`
- Unicode: Japanese, Chinese, Arabic, emoji — all preserved
- Invalid UTF-8: Replaced with `\ufffd`

## When NOT to Use This Package

This package is designed for HTTP/gRPC services with standard logging needs. It's not suitable for:

- ❌ Applications requiring custom log formats (text, logfmt)
- ❌ Applications requiring custom handlers (file, network, etc.)
- ❌ Applications needing TRACE, FATAL, or PANIC levels

For those use cases, [slog](https://pkg.go.dev/log/slog), [zap](https://github.com/uber-go/zap),
or [zerolog](https://github.com/rs/zerolog) are excellent alternatives.

## License

MIT License

## Issues

Issues and feedback are welcome.
