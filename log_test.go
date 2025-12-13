package log

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stanza-go/config"
	stanzaconst "github.com/stanza-go/const"
)

func TestFromContext_FullPayload(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.WithValue(context.Background(), stanzaconst.CorrelationIdContextKey, "req-abc-123")

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))
	logger = logger.With(String(CorrelationIDLogKey, "req-abc-123"))
	logger = logger.With(String("agency_id", "agency-001"), String("user_id", "user-xyz"))

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 123000000, time.UTC)
	logger.now = func() time.Time { return fixedTime }

	logger.Info("User found successfully")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if logEntry[LevelLogKey] != "INFO" {
		t.Errorf("Expected level INFO, got %v", logEntry[LevelLogKey])
	}
	if logEntry[MessageLogKey] != "User found successfully" {
		t.Errorf("Expected message 'User found successfully', got %v", logEntry[MessageLogKey])
	}
	if logEntry[CorrelationIDLogKey] != "req-abc-123" {
		t.Errorf("Expected cxid 'req-abc-123', got %v", logEntry[CorrelationIDLogKey])
	}
	if logEntry["agency_id"] != "agency-001" {
		t.Errorf("Expected agency_id 'agency-001', got %v", logEntry["agency_id"])
	}
	if logEntry["user_id"] != "user-xyz" {
		t.Errorf("Expected user_id 'user-xyz', got %v", logEntry["user_id"])
	}

	caller, ok := logEntry[CallerLogKey].(string)
	if !ok || !strings.Contains(caller, "log_test.go:") {
		t.Errorf("Expected caller to contain file:line, got %v", caller)
	}

	funcName, ok := logEntry[FunctionNameLogKey].(string)
	if !ok || !strings.Contains(funcName, "TestFromContext_FullPayload") {
		t.Errorf("Expected func to contain function name, got %v", funcName)
	}

	if _, ok := logEntry[TimestampLogKey]; !ok {
		t.Error("Expected timestamp field to be present")
	}
}

func TestFromContext_WithoutCorrelationID(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	logger.Info("No correlation ID")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if _, ok := logEntry[CorrelationIDLogKey]; ok {
		t.Error("Expected no correlation ID in output")
	}
}

func TestFromContext_EmptyCorrelationID(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.WithValue(context.Background(), stanzaconst.CorrelationIdContextKey, "")

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	logger.Info("Empty correlation ID")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if _, ok := logEntry[CorrelationIDLogKey]; ok {
		t.Error("Expected no correlation ID for empty string")
	}
}

func TestError_WithError(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.WithValue(context.Background(), stanzaconst.CorrelationIdContextKey, "req-error-456")

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))
	logger = logger.With(String(CorrelationIDLogKey, "req-error-456"))
	logger = logger.With(String("operation", "save_user"))

	fixedTime := time.Date(2024, 12, 10, 15, 30, 0, 123000000, time.UTC)
	logger.now = func() time.Time { return fixedTime }

	testErr := errors.New("database connection refused")
	logger.Error("Failed to save user", Err(testErr))

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if logEntry[LevelLogKey] != "ERROR" {
		t.Errorf("Expected level ERROR, got %v", logEntry[LevelLogKey])
	}
	if logEntry[MessageLogKey] != "Failed to save user" {
		t.Errorf("Expected message 'Failed to save user', got %v", logEntry[MessageLogKey])
	}
	if logEntry[ErrorLogKey] != "database connection refused" {
		t.Errorf("Expected error message, got %v", logEntry[ErrorLogKey])
	}
	if _, ok := logEntry[StacktraceLogKey]; !ok {
		t.Error("Expected stacktrace field")
	}
	if logEntry["operation"] != "save_user" {
		t.Errorf("Expected operation 'save_user', got %v", logEntry["operation"])
	}
}

func TestError_WithNilError(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	logger.Error("Error with nil", Err(nil))

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if _, ok := logEntry[ErrorLogKey]; ok {
		t.Error("Expected no error field for nil error")
	}
	if _, ok := logEntry[StacktraceLogKey]; ok {
		t.Error("Expected no stacktrace for nil error")
	}
}

func TestLogger_With_Chainable(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	logger = logger.With(
		String("field1", "value1"),
		Int("field2", 42),
		Bool("field3", true),
	)

	logger.Info("Chained fields test")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if logEntry["field1"] != "value1" {
		t.Errorf("Expected field1 'value1', got %v", logEntry["field1"])
	}
	if logEntry["field2"] != float64(42) {
		t.Errorf("Expected field2 42, got %v", logEntry["field2"])
	}
	if logEntry["field3"] != true {
		t.Errorf("Expected field3 true, got %v", logEntry["field3"])
	}
}

func TestLogger_With_EmptyFields(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	ctx := context.Background()
	logger := FromContext(ctx)

	logger2 := logger.With()

	if logger2 != logger {
		t.Error("Expected With() with no fields to return same logger")
	}
}

func TestLogger_With_SkipsEmptyKey(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	// Nil error creates field with empty key
	logger = logger.With(Err(nil), String("valid", "value"))
	logger.Info("Test")

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if logEntry["valid"] != "value" {
		t.Errorf("Expected valid field, got %v", logEntry["valid"])
	}
	if _, ok := logEntry[""]; ok {
		t.Error("Expected no empty key field")
	}
}

func TestLogger_LevelFiltering(t *testing.T) {
	tests := []struct {
		name          string
		handlerLevel  string
		logLevel      string
		logMethod     func(*Logger, string, ...Field)
		expectOutput  bool
	}{
		{"debug_at_debug", "debug", "debug", (*Logger).Debug, true},
		{"info_at_debug", "debug", "info", (*Logger).Info, true},
		{"warn_at_debug", "debug", "warn", (*Logger).Warn, true},
		{"error_at_debug", "debug", "error", (*Logger).Error, true},
		{"debug_at_info", "info", "debug", (*Logger).Debug, false},
		{"info_at_info", "info", "info", (*Logger).Info, true},
		{"warn_at_info", "info", "warn", (*Logger).Warn, true},
		{"debug_at_warn", "warn", "debug", (*Logger).Debug, false},
		{"info_at_warn", "warn", "info", (*Logger).Info, false},
		{"warn_at_warn", "warn", "warn", (*Logger).Warn, true},
		{"debug_at_error", "error", "debug", (*Logger).Debug, false},
		{"info_at_error", "error", "info", (*Logger).Info, false},
		{"warn_at_error", "error", "warn", (*Logger).Warn, false},
		{"error_at_error", "error", "error", (*Logger).Error, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
			config.Set(LogLevelConfigKey, tt.handlerLevel)

			var buf bytes.Buffer
			ctx := context.Background()

			logger := FromContext(ctx)
			logger.handler = newJSONHandler(&buf, parseLevel(tt.handlerLevel))

			tt.logMethod(logger, "test message")

			hasOutput := buf.Len() > 0
			if hasOutput != tt.expectOutput {
				t.Errorf("expected output=%v, got output=%v", tt.expectOutput, hasOutput)
			}
		})
	}
}

func TestLogger_AllLevels(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	logger.Debug("debug msg")
	logger.Info("info msg")
	logger.Warn("warn msg")
	logger.Error("error msg")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("Expected 4 log lines, got %d", len(lines))
	}

	expectedLevels := []string{"DEBUG", "INFO", "WARN", "ERROR"}
	for i, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("Failed to parse line %d: %v", i, err)
		}
		if entry[LevelLogKey] != expectedLevels[i] {
			t.Errorf("Line %d: expected level %s, got %v", i, expectedLevels[i], entry[LevelLogKey])
		}
	}
}

func TestLogger_WithFields_AtLogTime(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	logger.Info("With fields",
		String("str", "hello"),
		Int("num", 123),
		Bool("flag", true),
		Float64("rate", 3.14),
	)

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(buf.String())), &logEntry); err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if logEntry["str"] != "hello" {
		t.Errorf("Expected str='hello', got %v", logEntry["str"])
	}
	if logEntry["num"] != float64(123) {
		t.Errorf("Expected num=123, got %v", logEntry["num"])
	}
	if logEntry["flag"] != true {
		t.Errorf("Expected flag=true, got %v", logEntry["flag"])
	}
	if logEntry["rate"] != 3.14 {
		t.Errorf("Expected rate=3.14, got %v", logEntry["rate"])
	}
}

func TestLogger_ImmutableWith(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf1, buf2 bytes.Buffer
	ctx := context.Background()

	logger1 := FromContext(ctx)
	logger1.handler = newJSONHandler(&buf1, parseLevel("debug"))

	logger2 := logger1.With(String("extra", "field"))
	logger2.handler = newJSONHandler(&buf2, parseLevel("debug"))

	logger1.Info("Logger 1")
	logger2.Info("Logger 2")

	var entry1, entry2 map[string]any
	json.Unmarshal([]byte(strings.TrimSpace(buf1.String())), &entry1)
	json.Unmarshal([]byte(strings.TrimSpace(buf2.String())), &entry2)

	if _, ok := entry1["extra"]; ok {
		t.Error("Logger1 should not have 'extra' field")
	}

	if entry2["extra"] != "field" {
		t.Errorf("Logger2 should have extra='field', got %v", entry2["extra"])
	}
}

func TestPrettyHandler_LocalEnv(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.LocalEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.WithValue(context.Background(), stanzaconst.CorrelationIdContextKey, "req-pretty-789")

	logger := FromContext(ctx)
	logger.handler = newPrettyHandler(&buf, parseLevel("debug"))
	logger = logger.With(String(CorrelationIDLogKey, "req-pretty-789"))

	logger.Info("Pretty format test")

	output := buf.String()

	if !strings.Contains(output, "{\n") {
		t.Error("Expected indented JSON in pretty output")
	}
	if !strings.Contains(output, "Pretty format test") {
		t.Error("Expected message in pretty output")
	}
	if !strings.Contains(output, "INFO") {
		t.Error("Expected INFO level in pretty output")
	}
	if !strings.Contains(output, "TestPrettyHandler_LocalEnv") {
		t.Error("Expected function name in pretty output")
	}
	if !strings.Contains(output, "log_test.go:") {
		t.Error("Expected caller file:line in pretty output")
	}

	var logEntry map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &logEntry); err != nil {
		t.Fatalf("Expected valid JSON, got error: %v", err)
	}
}

func TestSlogHandler_WithoutAttrs(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	handler := logger.SlogHandler()
	if handler == nil {
		t.Fatal("Expected non-nil handler")
	}

	// Verify handler is functional by using it with slog.Logger
	slogLogger := slog.New(handler)
	slogLogger.Info("test via slog")

	if buf.Len() == 0 {
		t.Error("Expected handler to produce output")
	}

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("Expected valid JSON output: %v", err)
	}

	if entry[LevelLogKey] != "INFO" {
		t.Errorf("Expected level INFO, got %v", entry[LevelLogKey])
	}
	if entry[MessageLogKey] != "test via slog" {
		t.Errorf("Expected message 'test via slog', got %v", entry[MessageLogKey])
	}
}

func TestSlogHandler_WithAttrs(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))
	logger = logger.With(String("service", "test-service"), String("version", "1.0.0"))

	handler := logger.SlogHandler()
	slogLogger := slog.New(handler)
	slogLogger.Info("test with attrs")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("Expected valid JSON output: %v", err)
	}

	// Attrs from With() should be included via SlogHandler
	if entry["service"] != "test-service" {
		t.Errorf("Expected service='test-service', got %v", entry["service"])
	}
	if entry["version"] != "1.0.0" {
		t.Errorf("Expected version='1.0.0', got %v", entry["version"])
	}
}

func TestSlogLogger(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))
	logger = logger.With(String("request_id", "req-123"))

	slogLogger := logger.SlogLogger()
	if slogLogger == nil {
		t.Fatal("Expected non-nil slog.Logger")
	}

	slogLogger.Info("message via SlogLogger", "extra_key", "extra_value")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("Expected valid JSON output: %v", err)
	}

	if entry[LevelLogKey] != "INFO" {
		t.Errorf("Expected level INFO, got %v", entry[LevelLogKey])
	}
	if entry[MessageLogKey] != "message via SlogLogger" {
		t.Errorf("Expected message 'message via SlogLogger', got %v", entry[MessageLogKey])
	}
	if entry["request_id"] != "req-123" {
		t.Errorf("Expected request_id='req-123', got %v", entry["request_id"])
	}
	if entry["extra_key"] != "extra_value" {
		t.Errorf("Expected extra_key='extra_value', got %v", entry["extra_key"])
	}
}

func TestSlogLogger_AllLevels(t *testing.T) {
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	var buf bytes.Buffer
	ctx := context.Background()

	logger := FromContext(ctx)
	logger.handler = newJSONHandler(&buf, parseLevel("debug"))

	slogLogger := logger.SlogLogger()

	slogLogger.Debug("debug msg")
	slogLogger.Info("info msg")
	slogLogger.Warn("warn msg")
	slogLogger.Error("error msg")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("Expected 4 log lines, got %d", len(lines))
	}

	expectedLevels := []string{"DEBUG", "INFO", "WARN", "ERROR"}
	for i, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("Failed to parse line %d: %v", i, err)
		}
		if entry[LevelLogKey] != expectedLevels[i] {
			t.Errorf("Line %d: expected level %s, got %v", i, expectedLevels[i], entry[LevelLogKey])
		}
	}
}

// failingWriter is an io.Writer that always returns an error.
type failingWriter struct{}

func (f failingWriter) Write(p []byte) (n int, err error) {
	return 0, errors.New("simulated write failure")
}

func TestLogger_StderrFallback_OnWriteError(t *testing.T) {
	// Capture stderr
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	// Create a logger with a failing handler
	handler := newJSONHandler(failingWriter{}, slog.LevelDebug)
	logger := &Logger{
		handler: handler,
		attrs:   nil,
		now:     time.Now,
	}

	// Log a message - this should trigger the stderr fallback
	logger.Info("test message that will fail to write")

	// Restore stderr and read captured output
	w.Close()
	os.Stderr = oldStderr

	var stderrBuf bytes.Buffer
	io.Copy(&stderrBuf, r)

	output := stderrBuf.String()
	if !strings.Contains(output, "log: write failed") {
		t.Errorf("Expected stderr fallback message, got: %q", output)
	}
	if !strings.Contains(output, "simulated write failure") {
		t.Errorf("Expected error message in stderr, got: %q", output)
	}
	if !strings.Contains(output, "level=INFO") {
		t.Errorf("Expected level in stderr, got: %q", output)
	}
	if !strings.Contains(output, "msg=test message that will fail to write") {
		t.Errorf("Expected msg in stderr, got: %q", output)
	}
}
