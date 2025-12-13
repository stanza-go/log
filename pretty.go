package log

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
)

type prettyHandler struct {
	out   io.Writer
	level slog.Level
	attrs []slog.Attr
	mu    *sync.Mutex
	group string // group prefix for field keys (e.g., "request" -> "request.field")
}

func newPrettyHandler(out io.Writer, level slog.Level) *prettyHandler {
	return &prettyHandler{
		out:   out,
		level: level,
		mu:    &sync.Mutex{},
	}
}

func (h *prettyHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *prettyHandler) Handle(ctx context.Context, r slog.Record) error {
	buf := getBuffer()
	defer putBuffer(buf)

	b := buf.Bytes()[:0]
	appendObjectStart(&b)
	appendNewline(&b)

	appendPrettyString(&b, LevelLogKey, r.Level.String())
	appendComma(&b)
	appendNewline(&b)
	appendPrettyTime(&b, TimestampLogKey, r.Time)
	appendComma(&b)
	appendNewline(&b)
	appendPrettyString(&b, MessageLogKey, r.Message)

	for _, attr := range h.attrs {
		appendComma(&b)
		appendNewline(&b)
		h.appendAttr(&b, attr)
	}

	r.Attrs(func(attr slog.Attr) bool {
		appendComma(&b)
		appendNewline(&b)
		h.appendAttr(&b, attr)
		return true
	})

	appendNewline(&b)
	appendObjectEnd(&b)
	appendNewline(&b)
	appendNewline(&b) // blank line between entries

	h.mu.Lock()
	defer h.mu.Unlock()

	_, err := h.out.Write(b)
	return err
}

func (h *prettyHandler) appendAttr(buf *[]byte, attr slog.Attr) {
	key := attr.Key
	if h.group != "" {
		key = h.group + "." + key
	}

	v := attr.Value
	switch v.Kind() {
	case slog.KindString:
		appendPrettyString(buf, key, v.String())
	case slog.KindInt64:
		appendPrettyInt(buf, key, v.Int64())
	case slog.KindUint64:
		appendPrettyUint(buf, key, v.Uint64())
	case slog.KindFloat64:
		appendPrettyFloat(buf, key, v.Float64())
	case slog.KindBool:
		appendPrettyBool(buf, key, v.Bool())
	case slog.KindTime:
		appendPrettyTime(buf, key, v.Time())
	case slog.KindDuration:
		appendPrettyDuration(buf, key, v.Duration())
	case slog.KindAny:
		h.appendAny(buf, key, v.Any())
	default:
		h.appendAny(buf, key, v.Any())
	}
}

func (h *prettyHandler) appendAny(buf *[]byte, key string, value any) {
	switch v := value.(type) {
	case string:
		appendPrettyString(buf, key, v)
	case int:
		appendPrettyInt(buf, key, int64(v))
	case int64:
		appendPrettyInt(buf, key, v)
	case int32:
		appendPrettyInt(buf, key, int64(v))
	case uint:
		appendPrettyUint(buf, key, uint64(v))
	case uint64:
		appendPrettyUint(buf, key, v)
	case uint32:
		appendPrettyUint(buf, key, uint64(v))
	case float64:
		appendPrettyFloat(buf, key, v)
	case float32:
		appendPrettyFloat(buf, key, float64(v))
	case bool:
		appendPrettyBool(buf, key, v)
	case error:
		appendPrettyString(buf, key, v.Error())
	default:
		appendPrettyString(buf, key, prettyToString(v))
	}
}

func prettyToString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if stringer, ok := v.(interface{ String() string }); ok {
		return stringer.String()
	}
	return fmt.Sprintf("%v", v)
}

func (h *prettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs), len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	newAttrs = append(newAttrs, attrs...)

	return &prettyHandler{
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
func (h *prettyHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	newGroup := name
	if h.group != "" {
		newGroup = h.group + "." + name
	}
	return &prettyHandler{
		out:   h.out,
		level: h.level,
		attrs: h.attrs,
		mu:    h.mu,
		group: newGroup,
	}
}
