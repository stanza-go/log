package log

import (
	"log/slog"
	"time"
)

// Field represents a structured log field with a key-value pair.
// Use the provided constructor functions (String, Int, Err, etc.) to create fields.
type Field struct {
	attr       slog.Attr
	stacktrace string
}

// String creates a Field with a string value.
func String(key, value string) Field {
	return Field{attr: slog.String(key, value)}
}

// Int creates a Field with an int value.
func Int(key string, value int) Field {
	return Field{attr: slog.Int(key, value)}
}

// Int64 creates a Field with an int64 value.
func Int64(key string, value int64) Field {
	return Field{attr: slog.Int64(key, value)}
}

// Uint64 creates a Field with a uint64 value.
func Uint64(key string, value uint64) Field {
	return Field{attr: slog.Uint64(key, value)}
}

// Float64 creates a Field with a float64 value.
func Float64(key string, value float64) Field {
	return Field{attr: slog.Float64(key, value)}
}

// Bool creates a Field with a bool value.
func Bool(key string, value bool) Field {
	return Field{attr: slog.Bool(key, value)}
}

// Time creates a Field with a time.Time value (formatted as ISO 8601 in output).
func Time(key string, value time.Time) Field {
	return Field{attr: slog.Time(key, value)}
}

// Duration creates a Field with a time.Duration value (formatted as string in output).
func Duration(key string, value time.Duration) Field {
	return Field{attr: slog.Duration(key, value)}
}

// Any creates a Field with an arbitrary value. The value is serialized as JSON.
func Any(key string, value any) Field {
	return Field{attr: slog.Any(key, value)}
}

// Err creates a Field from an error. If the error is non-nil, it automatically
// captures a stacktrace for debugging. If the error is nil, an empty Field is returned.
func Err(err error) Field {
	if err == nil {
		return Field{}
	}
	return Field{
		attr:       slog.String(ErrorLogKey, err.Error()),
		stacktrace: captureStacktrace(3),
	}
}
