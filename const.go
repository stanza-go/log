package log

// TimestampFormat is the format used for timestamps in log entries (ISO 8601 with microseconds).
const TimestampFormat = "2006-01-02T15:04:05.000000Z"

// LogEncoderConfigKey is the config key used to set the log encoder.
// Valid values: "json" (compact), "pretty_json" (indented).
// If not set or invalid, defaults based on app.env: "pretty_json" for local, "json" for others.
const LogEncoderConfigKey = "log.encoder"

// LogLevelConfigKey is the config key used to set the minimum log level.
// Valid values: "debug", "info", "warn", "warning", "error" (lowest to highest).
// Logs at the configured level and above are output; lower levels are filtered.
// Example: "info" outputs info, warn, error (filters out debug).
// If not set or invalid, defaults based on app.env: "debug" for local, "info" for others.
const LogLevelConfigKey = "log.level"

// Encoder type constants.
const (
	EncoderJSON       = "json"        // Compact single-line JSON (production default)
	EncoderPrettyJSON = "pretty_json" // Indented multi-line JSON (local default)
)

// Log entry field keys used in JSON output.
const (
	FunctionNameLogKey  = "func"       // Function name field key
	CorrelationIDLogKey = "cxid"       // Correlation ID field key
	CallerLogKey        = "caller"     // Caller file:line field key
	StacktraceLogKey    = "stacktrace" // Stacktrace field key
	ErrorLogKey         = "error"      // Error message field key
	TimestampLogKey     = "ts"         // Timestamp field key
	LevelLogKey         = "level"      // Log level field key
	MessageLogKey       = "msg"        // Message field key
)
