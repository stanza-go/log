package log

import (
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/stanza-go/config"
	stanzaconst "github.com/stanza-go/const"
)

var (
	globalHandler     slog.Handler
	globalHandlerOnce sync.Once
)

// getHandler returns a cached handler instance, initializing it on first call.
// This eliminates repeated config lookups and handler creation on each FromContext() call.
func getHandler() slog.Handler {
	globalHandlerOnce.Do(func() {
		globalHandler = newHandler()
	})
	return globalHandler
}

// resetGlobalHandler resets the cached handler for testing purposes only.
// This allows tests to verify handler caching behavior.
func resetGlobalHandler() {
	globalHandler = nil
	globalHandlerOnce = sync.Once{}
}

func newHandler() slog.Handler {
	env := config.GetStringOr(string(stanzaconst.AppEnvConfigKey), stanzaconst.ProductionEnv)
	level := resolveLevel(env)
	encoder := resolveEncoder(env)

	if encoder == EncoderPrettyJSON {
		return newPrettyHandler(os.Stdout, level)
	}
	return newJSONHandler(os.Stdout, level)
}

// resolveLevel determines the log level based on config and environment.
// Priority: explicit valid config > environment default.
func resolveLevel(env string) slog.Level {
	configuredLevel := config.GetStringOr(LogLevelConfigKey, "")
	if configuredLevel != "" {
		if level, ok := parseLevelStrict(configuredLevel); ok {
			return level
		}
	}
	return parseLevel(defaultLevelForEnv(env))
}

// resolveEncoder determines the encoder based on config and environment.
// Priority: explicit valid config > environment default.
func resolveEncoder(env string) string {
	configuredEncoder := config.GetStringOr(LogEncoderConfigKey, "")
	if configuredEncoder != "" {
		if isValidEncoder(configuredEncoder) {
			return strings.ToLower(configuredEncoder)
		}
	}
	return defaultEncoderForEnv(env)
}

// parseLevelStrict returns the slog.Level and a bool indicating if the input was valid.
func parseLevelStrict(s string) (slog.Level, bool) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, true
	case "info":
		return slog.LevelInfo, true
	case "warn", "warning":
		return slog.LevelWarn, true
	case "error":
		return slog.LevelError, true
	default:
		return slog.LevelInfo, false
	}
}

// isValidEncoder checks if the encoder string is a valid encoder type.
func isValidEncoder(encoder string) bool {
	switch strings.ToLower(encoder) {
	case EncoderJSON, EncoderPrettyJSON:
		return true
	default:
		return false
	}
}

// defaultEncoderForEnv returns the default encoder for the given environment.
func defaultEncoderForEnv(env string) string {
	if env == stanzaconst.LocalEnv {
		return EncoderPrettyJSON
	}
	return EncoderJSON
}

func parseLevel(levelStr string) slog.Level {
	switch strings.ToLower(levelStr) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func defaultLevelForEnv(env string) string {
	if env == stanzaconst.LocalEnv {
		return "debug"
	}
	return "info"
}
