package log

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestString(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"simple", "user", "john"},
		{"empty_value", "empty", ""},
		{"unicode", "greeting", "こんにちは"},
		{"special_chars", "path", "/usr/bin/go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := String(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.String() != tt.value {
				t.Errorf("expected value %q, got %q", tt.value, f.attr.Value.String())
			}
			if f.stacktrace != "" {
				t.Error("expected no stacktrace for String field")
			}
		})
	}
}

func TestInt(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value int
	}{
		{"positive", "count", 42},
		{"zero", "zero", 0},
		{"negative", "temp", -10},
		{"large", "big", 999999999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Int(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.Int64() != int64(tt.value) {
				t.Errorf("expected value %d, got %d", tt.value, f.attr.Value.Int64())
			}
		})
	}
}

func TestInt64(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value int64
	}{
		{"positive", "id", int64(9223372036854775807)},
		{"zero", "zero", 0},
		{"negative", "offset", int64(-9223372036854775808)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Int64(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.Int64() != tt.value {
				t.Errorf("expected value %d, got %d", tt.value, f.attr.Value.Int64())
			}
		})
	}
}

func TestUint64(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value uint64
	}{
		{"positive", "bytes", uint64(18446744073709551615)},
		{"zero", "zero", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Uint64(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.Uint64() != tt.value {
				t.Errorf("expected value %d, got %d", tt.value, f.attr.Value.Uint64())
			}
		})
	}
}

func TestFloat64(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value float64
	}{
		{"positive", "rate", 3.14159},
		{"zero", "zero", 0.0},
		{"negative", "temp", -273.15},
		{"small", "epsilon", 0.0000001},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Float64(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.Float64() != tt.value {
				t.Errorf("expected value %f, got %f", tt.value, f.attr.Value.Float64())
			}
		})
	}
}

func TestBool(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value bool
	}{
		{"true", "enabled", true},
		{"false", "disabled", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Bool(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.Bool() != tt.value {
				t.Errorf("expected value %v, got %v", tt.value, f.attr.Value.Bool())
			}
		})
	}
}

func TestTime(t *testing.T) {
	now := time.Now()
	epoch := time.Unix(0, 0)
	future := time.Date(2099, 12, 31, 23, 59, 59, 0, time.UTC)

	tests := []struct {
		name  string
		key   string
		value time.Time
	}{
		{"now", "created_at", now},
		{"epoch", "epoch", epoch},
		{"future", "expires_at", future},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Time(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if !f.attr.Value.Time().Equal(tt.value) {
				t.Errorf("expected value %v, got %v", tt.value, f.attr.Value.Time())
			}
		})
	}
}

func TestDuration(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value time.Duration
	}{
		{"milliseconds", "latency", 150 * time.Millisecond},
		{"seconds", "timeout", 30 * time.Second},
		{"zero", "instant", 0},
		{"negative", "drift", -5 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Duration(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
			if f.attr.Value.Duration() != tt.value {
				t.Errorf("expected value %v, got %v", tt.value, f.attr.Value.Duration())
			}
		})
	}
}

func TestAny(t *testing.T) {
	type customStruct struct {
		Name string
		Age  int
	}

	tests := []struct {
		name  string
		key   string
		value any
	}{
		{"slice", "items", []string{"a", "b", "c"}},
		{"map", "meta", map[string]int{"x": 1}},
		{"struct", "user", customStruct{Name: "John", Age: 30}},
		{"nil", "empty", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Any(tt.key, tt.value)
			if f.attr.Key != tt.key {
				t.Errorf("expected key %q, got %q", tt.key, f.attr.Key)
			}
		})
	}

	// Test that Any with simple types still works (slog infers the Kind)
	t.Run("string_inferred", func(t *testing.T) {
		f := Any("str", "hello")
		if f.attr.Key != "str" {
			t.Errorf("expected key 'str', got %q", f.attr.Key)
		}
		if f.attr.Value.String() != "hello" {
			t.Errorf("expected value 'hello', got %q", f.attr.Value.String())
		}
	})

	t.Run("int_inferred", func(t *testing.T) {
		f := Any("num", 42)
		if f.attr.Key != "num" {
			t.Errorf("expected key 'num', got %q", f.attr.Key)
		}
		if f.attr.Value.Int64() != 42 {
			t.Errorf("expected value 42, got %d", f.attr.Value.Int64())
		}
	})
}

func TestErr(t *testing.T) {
	t.Run("with_error", func(t *testing.T) {
		err := errors.New("connection refused")
		f := Err(err)

		if f.attr.Key != ErrorLogKey {
			t.Errorf("expected key %q, got %q", ErrorLogKey, f.attr.Key)
		}
		if f.attr.Value.String() != "connection refused" {
			t.Errorf("expected error message, got %q", f.attr.Value.String())
		}
		if f.stacktrace == "" {
			t.Error("expected stacktrace to be captured")
		}
		if !strings.Contains(f.stacktrace, "TestErr") {
			t.Errorf("expected stacktrace to contain test function, got %q", f.stacktrace)
		}
	})

	t.Run("nil_error", func(t *testing.T) {
		f := Err(nil)

		if f.attr.Key != "" {
			t.Errorf("expected empty key for nil error, got %q", f.attr.Key)
		}
		if f.stacktrace != "" {
			t.Errorf("expected no stacktrace for nil error, got %q", f.stacktrace)
		}
	})

	t.Run("wrapped_error", func(t *testing.T) {
		inner := errors.New("inner error")
		wrapped := errors.New("outer: " + inner.Error())
		f := Err(wrapped)

		if !strings.Contains(f.attr.Value.String(), "inner error") {
			t.Errorf("expected wrapped error message, got %q", f.attr.Value.String())
		}
	})
}

