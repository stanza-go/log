package log

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
)

type jsonHandler struct {
	out   io.Writer
	level slog.Level
	attrs []slog.Attr
	mu    *sync.Mutex
	group string // group prefix for field keys (e.g., "request" -> "request.field")
}

func newJSONHandler(out io.Writer, level slog.Level) *jsonHandler {
	return &jsonHandler{
		out:   out,
		level: level,
		mu:    &sync.Mutex{},
	}
}

func (h *jsonHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *jsonHandler) Handle(ctx context.Context, r slog.Record) error {
	buf := getBuffer()
	defer putBuffer(buf)

	b := buf.Bytes()[:0]
	appendObjectStart(&b)

	appendString(&b, LevelLogKey, r.Level.String())
	appendComma(&b)
	appendTime(&b, TimestampLogKey, r.Time)
	appendComma(&b)
	appendString(&b, MessageLogKey, r.Message)

	for _, attr := range h.attrs {
		appendComma(&b)
		h.appendAttr(&b, attr)
	}

	r.Attrs(func(attr slog.Attr) bool {
		appendComma(&b)
		h.appendAttr(&b, attr)
		return true
	})

	appendObjectEnd(&b)
	appendNewline(&b)

	h.mu.Lock()
	defer h.mu.Unlock()

	_, err := h.out.Write(b)
	return err
}

func (h *jsonHandler) appendAttr(buf *[]byte, attr slog.Attr) {
	key := attr.Key
	if h.group != "" {
		key = h.group + "." + key
	}

	v := attr.Value
	switch v.Kind() {
	case slog.KindString:
		appendString(buf, key, v.String())
	case slog.KindInt64:
		appendInt(buf, key, v.Int64())
	case slog.KindUint64:
		appendUint(buf, key, v.Uint64())
	case slog.KindFloat64:
		appendFloat(buf, key, v.Float64())
	case slog.KindBool:
		appendBool(buf, key, v.Bool())
	case slog.KindTime:
		appendTime(buf, key, v.Time())
	case slog.KindDuration:
		appendDuration(buf, key, v.Duration())
	case slog.KindAny:
		h.appendAny(buf, key, v.Any())
	default:
		h.appendAny(buf, key, v.Any())
	}
}

func (h *jsonHandler) appendAny(buf *[]byte, key string, value any) {
	switch v := value.(type) {
	case string:
		appendString(buf, key, v)
	case int:
		appendInt(buf, key, int64(v))
	case int64:
		appendInt(buf, key, v)
	case int32:
		appendInt(buf, key, int64(v))
	case uint:
		appendUint(buf, key, uint64(v))
	case uint64:
		appendUint(buf, key, v)
	case uint32:
		appendUint(buf, key, uint64(v))
	case float64:
		appendFloat(buf, key, v)
	case float32:
		appendFloat(buf, key, float64(v))
	case bool:
		appendBool(buf, key, v)
	case error:
		appendString(buf, key, v.Error())
	default:
		appendString(buf, key, toString(v))
	}
}

func (h *jsonHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	newAttrs = append(newAttrs, attrs...)

	return &jsonHandler{
		out:   h.out,
		level: h.level,
		attrs: newAttrs,
		mu:    h.mu,
		group: h.group,
	}
}

// WithGroup returns a new handler with the given group name.
// Fields added via WithAttrs or during logging will be prefixed with the group name.
// Nested groups are supported (e.g., "a.b.field").
func (h *jsonHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	newGroup := name
	if h.group != "" {
		newGroup = h.group + "." + name
	}
	return &jsonHandler{
		out:   h.out,
		level: h.level,
		attrs: h.attrs,
		mu:    h.mu,
		group: newGroup,
	}
}

func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if stringer, ok := v.(interface{ String() string }); ok {
		return stringer.String()
	}
	// Fallback to fmt.Sprintf for types without Stringer.
	// This allocates but only for rare edge case types.
	return fmt.Sprintf("%v", v)
}
