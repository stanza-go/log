package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	stanzaconst "github.com/stanza-go/const"
)

// Logger is a structured logger that outputs JSON logs with automatic metadata.
// It is immutable; methods like With return a new Logger instance.
type Logger struct {
	handler slog.Handler
	attrs   []slog.Attr
	now     func() time.Time
}

// FromContext creates a new Logger from the given context.
// If the context contains a correlation ID, it is automatically included in all log entries.
//
// The logger is configured via two config keys:
//   - log.encoder: Output format ("json" for compact, "pretty_json" for indented)
//   - log.level: Minimum level to output ("debug" < "info" < "warn" < "error")
//     Example: "info" outputs info, warn, error (filters out debug)
//
// If not explicitly set, defaults are based on app.env:
//   - local: pretty_json encoder, debug level
//   - others: json encoder, info level
func FromContext(ctx context.Context) *Logger {
	handler := getHandler()

	var attrs []slog.Attr

	if correlationID, ok := ctx.Value(stanzaconst.CorrelationIdContextKey).(string); ok && correlationID != "" {
		attrs = append(attrs, slog.String(CorrelationIDLogKey, correlationID))
	}

	return &Logger{
		handler: handler,
		attrs:   attrs,
		now:     time.Now,
	}
}

// With returns a new Logger with the given fields added to all subsequent log entries.
// The original Logger is unchanged (immutable). If no fields are provided, the same Logger is returned.
func (l *Logger) With(fields ...Field) *Logger {
	if len(fields) == 0 {
		return l
	}

	newAttrs := make([]slog.Attr, len(l.attrs), len(l.attrs)+len(fields))
	copy(newAttrs, l.attrs)
	for _, f := range fields {
		if f.attr.Key != "" {
			newAttrs = append(newAttrs, f.attr)
		}
	}

	return &Logger{
		handler: l.handler,
		attrs:   newAttrs,
		now:     l.now,
	}
}

// Debug logs a message at DEBUG level with optional structured fields.
func (l *Logger) Debug(msg string, fields ...Field) {
	l.log(slog.LevelDebug, msg, fields)
}

// Info logs a message at INFO level with optional structured fields.
func (l *Logger) Info(msg string, fields ...Field) {
	l.log(slog.LevelInfo, msg, fields)
}

// Warn logs a message at WARN level with optional structured fields.
func (l *Logger) Warn(msg string, fields ...Field) {
	l.log(slog.LevelWarn, msg, fields)
}

// Error logs a message at ERROR level with optional structured fields.
// When using Err(error) as a field, a stacktrace is automatically captured.
func (l *Logger) Error(msg string, fields ...Field) {
	l.log(slog.LevelError, msg, fields)
}

// SlogHandler returns the underlying slog.Handler with any persistent attributes applied.
// This enables integration with libraries that accept slog.Handler directly.
func (l *Logger) SlogHandler() slog.Handler {
	if len(l.attrs) > 0 {
		return l.handler.WithAttrs(l.attrs)
	}
	return l.handler
}

// SlogLogger returns a *slog.Logger backed by this logger's handler.
// This enables integration with libraries like Uber fx, Gin, and gRPC
// that accept *slog.Logger.
func (l *Logger) SlogLogger() *slog.Logger {
	return slog.New(l.SlogHandler())
}

// emptyCtx is a package-level context to avoid allocation on each log call.
var emptyCtx = context.Background()

func (l *Logger) log(level slog.Level, msg string, fields []Field) {
	if !l.handler.Enabled(emptyCtx, level) {
		return
	}

	caller, funcName := getCallerInfo(3)

	attrs := make([]slog.Attr, 0, len(l.attrs)+len(fields)+4)
	attrs = append(attrs, slog.String(CallerLogKey, caller))
	attrs = append(attrs, slog.String(FunctionNameLogKey, funcName))
	attrs = append(attrs, l.attrs...)

	var stacktrace string
	for _, f := range fields {
		if f.attr.Key != "" {
			attrs = append(attrs, f.attr)
		}
		if f.stacktrace != "" {
			stacktrace = f.stacktrace
		}
	}

	if stacktrace != "" {
		attrs = append(attrs, slog.String(StacktraceLogKey, stacktrace))
	}

	record := slog.NewRecord(l.now(), level, msg, 0)
	record.AddAttrs(attrs...)

	if err := l.handler.Handle(emptyCtx, record); err != nil {
		// Fallback to stderr on write failure (similar to zerolog's behavior)
		fmt.Fprintf(os.Stderr, "log: write failed: %v, level=%s msg=%s\n", err, level.String(), msg)
	}
}
