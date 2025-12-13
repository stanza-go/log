package log

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// prettyTestStringer implements fmt.Stringer for testing prettyToString
type prettyTestStringer struct{ value string }

func (t prettyTestStringer) String() string { return t.value }

func TestPrettyHandler_Enabled(t *testing.T) {
	tests := []struct {
		name          string
		handlerLevel  slog.Level
		recordLevel   slog.Level
		expectEnabled bool
	}{
		{"debug_handler_debug_record", slog.LevelDebug, slog.LevelDebug, true},
		{"debug_handler_info_record", slog.LevelDebug, slog.LevelInfo, true},
		{"info_handler_debug_record", slog.LevelInfo, slog.LevelDebug, false},
		{"info_handler_info_record", slog.LevelInfo, slog.LevelInfo, true},
		{"warn_handler_info_record", slog.LevelWarn, slog.LevelInfo, false},
		{"error_handler_warn_record", slog.LevelError, slog.LevelWarn, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			h := newPrettyHandler(&buf, tt.handlerLevel)
			result := h.Enabled(context.Background(), tt.recordLevel)
			if result != tt.expectEnabled {
				t.Errorf("Enabled() = %v, expected %v", result, tt.expectEnabled)
			}
		})
	}
}

func TestPrettyHandler_Handle(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 123000000, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test message", 0)

	err := h.Handle(context.Background(), record)
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}

	output := buf.String()

	if !strings.Contains(output, "{\n") {
		t.Error("expected indented JSON output")
	}
	if !strings.Contains(output, "  ") {
		t.Error("expected indentation with spaces")
	}

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &entry); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if entry[LevelLogKey] != "INFO" {
		t.Errorf("expected level INFO, got %v", entry[LevelLogKey])
	}
	if entry[MessageLogKey] != "test message" {
		t.Errorf("expected message 'test message', got %v", entry[MessageLogKey])
	}
	if entry[TimestampLogKey] != "2024-12-10T15:30:00.123000Z" {
		t.Errorf("expected timestamp '2024-12-10T15:30:00.123000Z', got %v", entry[TimestampLogKey])
	}
}

func TestPrettyHandler_Handle_WithCorrelationID(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)
	// Correlation ID is now passed via WithAttrs (handled by FromContext in normal usage)
	h = h.WithAttrs([]slog.Attr{slog.String(CorrelationIDLogKey, "pretty-cxid-456")}).(*prettyHandler)

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)

	err := h.Handle(context.Background(), record)
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if entry[CorrelationIDLogKey] != "pretty-cxid-456" {
		t.Errorf("expected cxid 'pretty-cxid-456', got %v", entry[CorrelationIDLogKey])
	}
}

func TestPrettyHandler_Handle_MultiLine(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)

	_ = h.Handle(context.Background(), record)

	output := buf.String()

	lines := strings.Split(output, "\n")
	if len(lines) < 3 {
		t.Errorf("expected multiple lines for pretty output, got %d", len(lines))
	}

	if !strings.HasSuffix(output, "\n\n") {
		t.Error("expected output to end with blank line")
	}
}

func TestPrettyHandler_WithAttrs(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	attrs := []slog.Attr{
		slog.String("env", "development"),
		slog.Bool("debug", true),
	}
	h2 := h.WithAttrs(attrs).(*prettyHandler)

	if len(h2.attrs) != 2 {
		t.Errorf("expected 2 attrs, got %d", len(h2.attrs))
	}

	if len(h.attrs) != 0 {
		t.Errorf("original handler should have 0 attrs, got %d", len(h.attrs))
	}

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)
	_ = h2.Handle(context.Background(), record)

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if entry["env"] != "development" {
		t.Errorf("expected env='development', got %v", entry["env"])
	}
	if entry["debug"] != true {
		t.Errorf("expected debug=true, got %v", entry["debug"])
	}
}

func TestPrettyHandler_WithAttrs_Chained(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	h2 := h.WithAttrs([]slog.Attr{slog.String("x", "1")}).(*prettyHandler)
	h3 := h2.WithAttrs([]slog.Attr{slog.String("y", "2")}).(*prettyHandler)

	if len(h3.attrs) != 2 {
		t.Errorf("expected 2 attrs after chaining, got %d", len(h3.attrs))
	}
}

func TestPrettyHandler_WithGroup(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	// Create handler with group
	gh := h.WithGroup("request")

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)
	record.AddAttrs(slog.String("method", "GET"), slog.Int("status", 200))

	err := gh.Handle(context.Background(), record)
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"request.method": "GET"`) {
		t.Errorf("expected grouped field 'request.method', got: %s", output)
	}
	if !strings.Contains(output, `"request.status": 200`) {
		t.Errorf("expected grouped field 'request.status', got: %s", output)
	}
}

func TestPrettyHandler_WithGroup_Nested(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	// Create handler with nested groups
	gh := h.WithGroup("a").WithGroup("b")

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)
	record.AddAttrs(slog.String("field", "value"))

	err := gh.Handle(context.Background(), record)
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"a.b.field": "value"`) {
		t.Errorf("expected nested grouped field 'a.b.field', got: %s", output)
	}
}

func TestPrettyHandler_WithGroup_Empty(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	// Empty group name should return same handler
	gh := h.WithGroup("")
	if gh != h {
		t.Error("WithGroup(\"\") should return same handler")
	}
}

func TestPrettyHandler_Handle_WithCallerAttr(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	attrs := []slog.Attr{
		slog.String(CallerLogKey, "pretty/test.go:99"),
	}
	h2 := h.WithAttrs(attrs).(*prettyHandler)

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)
	record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)
	_ = h2.Handle(context.Background(), record)

	var entry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &entry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if entry[CallerLogKey] != "pretty/test.go:99" {
		t.Errorf("expected caller='pretty/test.go:99', got %v", entry[CallerLogKey])
	}
}

func TestPrettyHandler_AppendAttr_AllKinds(t *testing.T) {
	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)

	tests := []struct {
		name     string
		attr     slog.Attr
		contains string
	}{
		{"KindUint64", slog.Uint64("count", 12345), `"count": 12345`},
		{"KindFloat64", slog.Float64("rate", 3.14), `"rate": 3.14`},
		{"KindBool_true", slog.Bool("active", true), `"active": true`},
		{"KindBool_false", slog.Bool("active", false), `"active": false`},
		{"KindTime", slog.Time("created", fixedTime), `"created": "2024-12-10T15:30:00.000000Z"`},
		{"KindDuration", slog.Duration("elapsed", 5*time.Second), `"elapsed": "5s"`},
		{"KindAny_struct", slog.Any("data", struct{ X int }{42}), `"data": "{42}"`},
		{"KindAny_stringer", slog.Any("val", prettyTestStringer{"hello"}), `"val": "hello"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			h := newPrettyHandler(&buf, slog.LevelDebug)

			record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)
			record.AddAttrs(tt.attr)

			err := h.Handle(context.Background(), record)
			if err != nil {
				t.Fatalf("Handle() returned error: %v", err)
			}

			output := buf.String()
			if !strings.Contains(output, tt.contains) {
				t.Errorf("output %q should contain %q", output, tt.contains)
			}
		})
	}
}

func TestPrettyHandler_AppendAny_AllTypes(t *testing.T) {
	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 0, time.UTC)

	tests := []struct {
		name     string
		key      string
		value    any
		contains string
	}{
		{"string", "k", "hello", `"k": "hello"`},
		{"int", "k", 42, `"k": 42`},
		{"int64", "k", int64(9223372036854775807), `"k": 9223372036854775807`},
		{"int32", "k", int32(2147483647), `"k": 2147483647`},
		{"uint", "k", uint(100), `"k": 100`},
		{"uint64", "k", uint64(18446744073709551615), `"k": 18446744073709551615`},
		{"uint32", "k", uint32(4294967295), `"k": 4294967295`},
		{"float64", "k", float64(3.14159), `"k": 3.14159`},
		{"float32", "k", float32(2.5), `"k": 2.5`},
		{"bool_true", "k", true, `"k": true`},
		{"bool_false", "k", false, `"k": false`},
		{"error", "k", errors.New("test error"), `"k": "test error"`},
		{"stringer", "k", prettyTestStringer{"custom"}, `"k": "custom"`},
		{"struct_fallback", "k", struct{ A int }{1}, `"k": "{1}"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			h := newPrettyHandler(&buf, slog.LevelDebug)

			record := slog.NewRecord(fixedTime, slog.LevelInfo, "test", 0)
			record.AddAttrs(slog.Any(tt.key, tt.value))

			err := h.Handle(context.Background(), record)
			if err != nil {
				t.Fatalf("Handle() returned error: %v", err)
			}

			output := buf.String()
			if !strings.Contains(output, tt.contains) {
				t.Errorf("output %q should contain %q", output, tt.contains)
			}
		})
	}
}

func TestPrettyHandler_PrettyToString(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		expected string
	}{
		{"string_passthrough", "hello", "hello"},
		{"stringer_interface", prettyTestStringer{"custom_value"}, "custom_value"},
		{"fallback_struct", struct{ A int }{1}, "{1}"},
		{"fallback_slice", []int{1, 2, 3}, "[1 2 3]"},
		{"fallback_map", map[string]int{"a": 1}, "map[a:1]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := prettyToString(tt.value)
			if result != tt.expected {
				t.Errorf("prettyToString(%v) = %q, expected %q", tt.value, result, tt.expected)
			}
		})
	}
}

// prettyTestError implements error interface for testing appendAny error case
type prettyTestError struct{ msg string }

func (e prettyTestError) Error() string { return e.msg }

func TestPrettyHandler_AppendAny_Direct(t *testing.T) {
	var buf bytes.Buffer
	h := newPrettyHandler(&buf, slog.LevelDebug)

	tests := []struct {
		name     string
		key      string
		value    any
		contains string
	}{
		{"string", "k", "hello", `"k": "hello"`},
		{"int", "k", 42, `"k": 42`},
		{"int64", "k", int64(100), `"k": 100`},
		{"int32", "k", int32(50), `"k": 50`},
		{"uint", "k", uint(200), `"k": 200`},
		{"uint64", "k", uint64(300), `"k": 300`},
		{"uint32", "k", uint32(400), `"k": 400`},
		{"float64", "k", float64(3.14), `"k": 3.14`},
		{"float32", "k", float32(2.5), `"k": 2.5`},
		{"bool_true", "k", true, `"k": true`},
		{"bool_false", "k", false, `"k": false`},
		{"error", "k", prettyTestError{"oops"}, `"k": "oops"`},
		{"stringer", "k", prettyTestStringer{"val"}, `"k": "val"`},
		{"struct", "k", struct{ X int }{1}, `"k": "{1}"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b []byte
			h.appendAny(&b, tt.key, tt.value)
			output := string(b)
			if !strings.Contains(output, tt.contains) {
				t.Errorf("appendAny() output %q should contain %q", output, tt.contains)
			}
		})
	}
}

