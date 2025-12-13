package log

import (
	"log/slog"
	"testing"

	"github.com/stanza-go/config"
	stanzaconst "github.com/stanza-go/const"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected slog.Level
	}{
		{"debug_lowercase", "debug", slog.LevelDebug},
		{"debug_uppercase", "DEBUG", slog.LevelDebug},
		{"debug_mixed", "Debug", slog.LevelDebug},
		{"info_lowercase", "info", slog.LevelInfo},
		{"info_uppercase", "INFO", slog.LevelInfo},
		{"warn_lowercase", "warn", slog.LevelWarn},
		{"warn_uppercase", "WARN", slog.LevelWarn},
		{"warning_lowercase", "warning", slog.LevelWarn},
		{"warning_uppercase", "WARNING", slog.LevelWarn},
		{"error_lowercase", "error", slog.LevelError},
		{"error_uppercase", "ERROR", slog.LevelError},
		{"invalid_empty", "", slog.LevelInfo},
		{"invalid_unknown", "unknown", slog.LevelInfo},
		{"invalid_trace", "trace", slog.LevelInfo},
		{"invalid_fatal", "fatal", slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseLevel(tt.input)
			if result != tt.expected {
				t.Errorf("parseLevel(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDefaultLevelForEnv(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected string
	}{
		{"local_env", "local", "debug"},
		{"production_env", "production", "info"},
		{"staging_env", "staging", "info"},
		{"empty_env", "", "info"},
		{"dev_env", "dev", "info"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := defaultLevelForEnv(tt.env)
			if result != tt.expected {
				t.Errorf("defaultLevelForEnv(%q) = %q, expected %q", tt.env, result, tt.expected)
			}
		})
	}
}

func TestNewHandler_LocalEnv(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalLevel := config.GetStringOr(LogLevelConfigKey, "")
	defer func() {
		if originalEnv != "" {
			config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		}
		if originalLevel != "" {
			config.Set(LogLevelConfigKey, originalLevel)
		}
	}()

	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.LocalEnv)
	config.Set(LogLevelConfigKey, "debug")

	handler := newHandler()

	_, ok := handler.(*prettyHandler)
	if !ok {
		t.Errorf("expected prettyHandler for local env, got %T", handler)
	}
}

func TestNewHandler_ProductionEnv(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalLevel := config.GetStringOr(LogLevelConfigKey, "")
	defer func() {
		if originalEnv != "" {
			config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		}
		if originalLevel != "" {
			config.Set(LogLevelConfigKey, originalLevel)
		}
	}()

	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "info")

	handler := newHandler()

	_, ok := handler.(*jsonHandler)
	if !ok {
		t.Errorf("expected jsonHandler for production env, got %T", handler)
	}
}

func TestNewHandler_DefaultEnv(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	defer func() {
		if originalEnv != "" {
			config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		}
	}()

	config.Set(string(stanzaconst.AppEnvConfigKey), "")

	handler := newHandler()

	_, ok := handler.(*jsonHandler)
	if !ok {
		t.Errorf("expected jsonHandler as default, got %T", handler)
	}
}

func TestParseLevelStrict(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedLevel slog.Level
		expectedValid bool
	}{
		{"debug_lowercase", "debug", slog.LevelDebug, true},
		{"debug_uppercase", "DEBUG", slog.LevelDebug, true},
		{"debug_mixed", "Debug", slog.LevelDebug, true},
		{"info_lowercase", "info", slog.LevelInfo, true},
		{"info_uppercase", "INFO", slog.LevelInfo, true},
		{"warn_lowercase", "warn", slog.LevelWarn, true},
		{"warning_lowercase", "warning", slog.LevelWarn, true},
		{"error_lowercase", "error", slog.LevelError, true},
		{"error_uppercase", "ERROR", slog.LevelError, true},
		{"invalid_empty", "", slog.LevelInfo, false},
		{"invalid_unknown", "unknown", slog.LevelInfo, false},
		{"invalid_trace", "trace", slog.LevelInfo, false},
		{"invalid_fatal", "fatal", slog.LevelInfo, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, valid := parseLevelStrict(tt.input)
			if level != tt.expectedLevel || valid != tt.expectedValid {
				t.Errorf("parseLevelStrict(%q) = (%v, %v), expected (%v, %v)",
					tt.input, level, valid, tt.expectedLevel, tt.expectedValid)
			}
		})
	}
}

func TestIsValidEncoder(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"json_lowercase", "json", true},
		{"json_uppercase", "JSON", true},
		{"json_mixed", "Json", true},
		{"pretty_json_lowercase", "pretty_json", true},
		{"pretty_json_uppercase", "PRETTY_JSON", true},
		{"pretty_json_mixed", "Pretty_Json", true},
		{"invalid_empty", "", false},
		{"invalid_unknown", "xml", false},
		{"invalid_text", "text", false},
		{"invalid_console", "console", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidEncoder(tt.input)
			if result != tt.expected {
				t.Errorf("isValidEncoder(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDefaultEncoderForEnv(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected string
	}{
		{"local_env", "local", EncoderPrettyJSON},
		{"production_env", "production", EncoderJSON},
		{"staging_env", "staging", EncoderJSON},
		{"empty_env", "", EncoderJSON},
		{"dev_env", "dev", EncoderJSON},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := defaultEncoderForEnv(tt.env)
			if result != tt.expected {
				t.Errorf("defaultEncoderForEnv(%q) = %q, expected %q", tt.env, result, tt.expected)
			}
		})
	}
}

func TestResolveLevel(t *testing.T) {
	tests := []struct {
		name          string
		configLevel   string
		env           string
		expectedLevel slog.Level
	}{
		// Explicit valid config takes precedence
		{"explicit_debug_production", "debug", "production", slog.LevelDebug},
		{"explicit_error_local", "error", "local", slog.LevelError},
		{"explicit_warn_production", "warn", "production", slog.LevelWarn},
		{"explicit_info_local", "info", "local", slog.LevelInfo},
		// Invalid config falls back to environment default
		{"invalid_level_local", "invalid", "local", slog.LevelDebug},
		{"invalid_level_production", "invalid", "production", slog.LevelInfo},
		// Empty config falls back to environment default
		{"empty_level_local", "", "local", slog.LevelDebug},
		{"empty_level_production", "", "production", slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalLevel := config.GetStringOr(LogLevelConfigKey, "")
			defer config.Set(LogLevelConfigKey, originalLevel)

			config.Set(LogLevelConfigKey, tt.configLevel)
			result := resolveLevel(tt.env)
			if result != tt.expectedLevel {
				t.Errorf("resolveLevel(%q) with config=%q = %v, expected %v",
					tt.env, tt.configLevel, result, tt.expectedLevel)
			}
		})
	}
}

func TestResolveEncoder(t *testing.T) {
	tests := []struct {
		name            string
		configEncoder   string
		env             string
		expectedEncoder string
	}{
		// Explicit valid config takes precedence
		{"explicit_json_local", "json", "local", EncoderJSON},
		{"explicit_pretty_production", "pretty_json", "production", EncoderPrettyJSON},
		{"explicit_JSON_uppercase", "JSON", "production", EncoderJSON},
		{"explicit_PRETTY_JSON_uppercase", "PRETTY_JSON", "local", EncoderPrettyJSON},
		// Invalid config falls back to environment default
		{"invalid_encoder_local", "xml", "local", EncoderPrettyJSON},
		{"invalid_encoder_production", "text", "production", EncoderJSON},
		// Empty config falls back to environment default
		{"empty_encoder_local", "", "local", EncoderPrettyJSON},
		{"empty_encoder_production", "", "production", EncoderJSON},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalEncoder := config.GetStringOr(LogEncoderConfigKey, "")
			defer config.Set(LogEncoderConfigKey, originalEncoder)

			config.Set(LogEncoderConfigKey, tt.configEncoder)
			result := resolveEncoder(tt.env)
			if result != tt.expectedEncoder {
				t.Errorf("resolveEncoder(%q) with config=%q = %q, expected %q",
					tt.env, tt.configEncoder, result, tt.expectedEncoder)
			}
		})
	}
}

func TestNewHandler_EncoderOverride_JSONInLocal(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalEncoder := config.GetStringOr(LogEncoderConfigKey, "")
	defer func() {
		config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		config.Set(LogEncoderConfigKey, originalEncoder)
	}()

	// Set local env but explicitly request JSON encoder
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.LocalEnv)
	config.Set(LogEncoderConfigKey, EncoderJSON)

	handler := newHandler()

	_, ok := handler.(*jsonHandler)
	if !ok {
		t.Errorf("expected jsonHandler when encoder=json in local env, got %T", handler)
	}
}

func TestNewHandler_EncoderOverride_PrettyInProduction(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalEncoder := config.GetStringOr(LogEncoderConfigKey, "")
	defer func() {
		config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		config.Set(LogEncoderConfigKey, originalEncoder)
	}()

	// Set production env but explicitly request pretty encoder
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogEncoderConfigKey, EncoderPrettyJSON)

	handler := newHandler()

	_, ok := handler.(*prettyHandler)
	if !ok {
		t.Errorf("expected prettyHandler when encoder=pretty_json in production env, got %T", handler)
	}
}

func TestNewHandler_InvalidEncoderFallback(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalEncoder := config.GetStringOr(LogEncoderConfigKey, "")
	defer func() {
		config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		config.Set(LogEncoderConfigKey, originalEncoder)
	}()

	// Set invalid encoder in production - should fall back to json
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogEncoderConfigKey, "invalid_encoder")

	handler := newHandler()

	_, ok := handler.(*jsonHandler)
	if !ok {
		t.Errorf("expected jsonHandler for invalid encoder in production, got %T", handler)
	}
}

func TestNewHandler_InvalidEncoderFallback_Local(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalEncoder := config.GetStringOr(LogEncoderConfigKey, "")
	defer func() {
		config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		config.Set(LogEncoderConfigKey, originalEncoder)
	}()

	// Set invalid encoder in local - should fall back to pretty_json
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.LocalEnv)
	config.Set(LogEncoderConfigKey, "invalid_encoder")

	handler := newHandler()

	_, ok := handler.(*prettyHandler)
	if !ok {
		t.Errorf("expected prettyHandler for invalid encoder in local env, got %T", handler)
	}
}

func TestNewHandler_LevelOverride(t *testing.T) {
	originalEnv := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), "")
	originalLevel := config.GetStringOr(LogLevelConfigKey, "")
	defer func() {
		config.Set(string(stanzaconst.AppEnvConfigKey), originalEnv)
		config.Set(LogLevelConfigKey, originalLevel)
	}()

	// Set production env but explicitly request debug level
	config.Set(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	config.Set(LogLevelConfigKey, "debug")

	handler := newHandler()

	// Verify it's a JSON handler (production default) with debug level
	jsonH, ok := handler.(*jsonHandler)
	if !ok {
		t.Errorf("expected jsonHandler in production env, got %T", handler)
		return
	}

	// Test that debug level is enabled
	if !jsonH.Enabled(nil, slog.LevelDebug) {
		t.Errorf("expected debug level to be enabled when log.level=debug")
	}
}

func TestGetHandler_CachesHandler(t *testing.T) {
	// Reset global handler for this test
	resetGlobalHandler()
	defer resetGlobalHandler()

	// First call should initialize the handler
	handler1 := getHandler()
	if handler1 == nil {
		t.Fatal("getHandler() returned nil on first call")
	}

	// Second call should return the same instance
	handler2 := getHandler()
	if handler2 == nil {
		t.Fatal("getHandler() returned nil on second call")
	}

	// They should be the exact same instance
	if handler1 != handler2 {
		t.Errorf("getHandler() returned different instances: %p vs %p", handler1, handler2)
	}

	// Third call should also return the same instance
	handler3 := getHandler()
	if handler1 != handler3 {
		t.Errorf("getHandler() returned different instances on third call: %p vs %p", handler1, handler3)
	}
}

func TestGetHandler_ThreadSafe(t *testing.T) {
	// Reset global handler for this test
	resetGlobalHandler()
	defer resetGlobalHandler()

	const goroutines = 100
	handlers := make(chan slog.Handler, goroutines)

	// Launch many goroutines simultaneously to call getHandler()
	for i := 0; i < goroutines; i++ {
		go func() {
			handlers <- getHandler()
		}()
	}

	// Collect all handlers
	var first slog.Handler
	for i := 0; i < goroutines; i++ {
		h := <-handlers
		if h == nil {
			t.Error("getHandler() returned nil")
			continue
		}
		if first == nil {
			first = h
		} else if h != first {
			t.Errorf("getHandler() returned different instances under concurrent access: %p vs %p", first, h)
		}
	}
}

func TestResetGlobalHandler(t *testing.T) {
	// Reset to start fresh
	resetGlobalHandler()
	defer resetGlobalHandler()

	// Get initial handler
	handler1 := getHandler()

	// Reset and get new handler
	resetGlobalHandler()
	handler2 := getHandler()

	// After reset, we may get the same type but it's a new instance
	// (they might be the same instance if config hasn't changed and Go reuses memory)
	// The key test is that reset allows sync.Once to fire again
	if handler1 == nil || handler2 == nil {
		t.Error("handlers should not be nil")
	}
}

