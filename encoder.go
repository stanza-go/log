package log

import (
	"strconv"
	"time"
	"unicode/utf8"
)

// appendKey appends a JSON key to the buffer.
func appendKey(buf *[]byte, key string) {
	*buf = append(*buf, '"')
	*buf = appendEscapedString(*buf, key)
	*buf = append(*buf, '"', ':')
}

// appendString appends a JSON string field to the buffer.
func appendString(buf *[]byte, key, value string) {
	appendKey(buf, key)
	*buf = append(*buf, '"')
	*buf = appendEscapedString(*buf, value)
	*buf = append(*buf, '"')
}

// appendInt appends a JSON int field to the buffer.
func appendInt(buf *[]byte, key string, value int64) {
	appendKey(buf, key)
	*buf = strconv.AppendInt(*buf, value, 10)
}

// appendUint appends a JSON uint field to the buffer.
func appendUint(buf *[]byte, key string, value uint64) {
	appendKey(buf, key)
	*buf = strconv.AppendUint(*buf, value, 10)
}

// appendFloat appends a JSON float field to the buffer.
func appendFloat(buf *[]byte, key string, value float64) {
	appendKey(buf, key)
	*buf = strconv.AppendFloat(*buf, value, 'f', -1, 64)
}

// appendBool appends a JSON bool field to the buffer.
func appendBool(buf *[]byte, key string, value bool) {
	appendKey(buf, key)
	*buf = strconv.AppendBool(*buf, value)
}

// appendTime appends a JSON time field to the buffer in ISO 8601 format.
func appendTime(buf *[]byte, key string, t time.Time) {
	appendKey(buf, key)
	*buf = append(*buf, '"')
	*buf = appendTimeValue(*buf, t)
	*buf = append(*buf, '"')
}

// appendDuration appends a JSON duration field to the buffer.
func appendDuration(buf *[]byte, key string, d time.Duration) {
	appendKey(buf, key)
	*buf = append(*buf, '"')
	*buf = append(*buf, d.String()...)
	*buf = append(*buf, '"')
}

// appendTimeValue appends a time value in ISO 8601 format with microsecond precision without allocating.
func appendTimeValue(buf []byte, t time.Time) []byte {
	t = t.UTC()
	year, month, day := t.Date()
	hour, min, sec := t.Clock()
	us := t.Nanosecond() / 1e3 // microseconds

	buf = appendIntWidth(buf, year, 4)
	buf = append(buf, '-')
	buf = appendIntWidth(buf, int(month), 2)
	buf = append(buf, '-')
	buf = appendIntWidth(buf, day, 2)
	buf = append(buf, 'T')
	buf = appendIntWidth(buf, hour, 2)
	buf = append(buf, ':')
	buf = appendIntWidth(buf, min, 2)
	buf = append(buf, ':')
	buf = appendIntWidth(buf, sec, 2)
	buf = append(buf, '.')
	buf = appendIntWidth(buf, us, 6) // 6 digits for microseconds
	buf = append(buf, 'Z')

	return buf
}

// appendIntWidth appends an integer with zero-padding to the specified width.
func appendIntWidth(buf []byte, n int, width int) []byte {
	var digits [20]byte
	i := len(digits)
	for n > 0 || i > len(digits)-width {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return append(buf, digits[i:]...)
}

// appendEscapedString appends a string with JSON escaping.
func appendEscapedString(buf []byte, s string) []byte {
	for i := 0; i < len(s); {
		if b := s[i]; b < utf8.RuneSelf {
			if b >= 0x20 && b != '"' && b != '\\' {
				buf = append(buf, b)
				i++
				continue
			}
			switch b {
			case '"':
				buf = append(buf, '\\', '"')
			case '\\':
				buf = append(buf, '\\', '\\')
			case '\n':
				buf = append(buf, '\\', 'n')
			case '\r':
				buf = append(buf, '\\', 'r')
			case '\t':
				buf = append(buf, '\\', 't')
			default:
				buf = append(buf, '\\', 'u', '0', '0')
				buf = append(buf, hexDigits[b>>4], hexDigits[b&0xF])
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			buf = append(buf, '\\', 'u', 'f', 'f', 'f', 'd')
			i++
			continue
		}
		buf = append(buf, s[i:i+size]...)
		i += size
	}
	return buf
}

const hexDigits = "0123456789abcdef"
const prettyIndent = "  "

// appendObjectStart appends the start of a JSON object.
func appendObjectStart(buf *[]byte) {
	*buf = append(*buf, '{')
}

// appendObjectEnd appends the end of a JSON object.
func appendObjectEnd(buf *[]byte) {
	*buf = append(*buf, '}')
}

// appendComma appends a comma separator.
func appendComma(buf *[]byte) {
	*buf = append(*buf, ',')
}

// appendNewline appends a newline character.
func appendNewline(buf *[]byte) {
	*buf = append(*buf, '\n')
}

// Pretty append functions (with indentation for local/dev mode)

// appendPrettyKey appends an indented JSON key to the buffer.
func appendPrettyKey(buf *[]byte, key string) {
	*buf = append(*buf, prettyIndent...)
	*buf = append(*buf, '"')
	*buf = appendEscapedString(*buf, key)
	*buf = append(*buf, '"', ':', ' ')
}

// appendPrettyString appends an indented JSON string field to the buffer.
func appendPrettyString(buf *[]byte, key, value string) {
	appendPrettyKey(buf, key)
	*buf = append(*buf, '"')
	*buf = appendEscapedString(*buf, value)
	*buf = append(*buf, '"')
}

// appendPrettyInt appends an indented JSON int field to the buffer.
func appendPrettyInt(buf *[]byte, key string, value int64) {
	appendPrettyKey(buf, key)
	*buf = strconv.AppendInt(*buf, value, 10)
}

// appendPrettyUint appends an indented JSON uint field to the buffer.
func appendPrettyUint(buf *[]byte, key string, value uint64) {
	appendPrettyKey(buf, key)
	*buf = strconv.AppendUint(*buf, value, 10)
}

// appendPrettyFloat appends an indented JSON float field to the buffer.
func appendPrettyFloat(buf *[]byte, key string, value float64) {
	appendPrettyKey(buf, key)
	*buf = strconv.AppendFloat(*buf, value, 'f', -1, 64)
}

// appendPrettyBool appends an indented JSON bool field to the buffer.
func appendPrettyBool(buf *[]byte, key string, value bool) {
	appendPrettyKey(buf, key)
	*buf = strconv.AppendBool(*buf, value)
}

// appendPrettyTime appends an indented JSON time field to the buffer in ISO 8601 format.
func appendPrettyTime(buf *[]byte, key string, t time.Time) {
	appendPrettyKey(buf, key)
	*buf = append(*buf, '"')
	*buf = appendTimeValue(*buf, t)
	*buf = append(*buf, '"')
}

// appendPrettyDuration appends an indented JSON duration field to the buffer.
func appendPrettyDuration(buf *[]byte, key string, d time.Duration) {
	appendPrettyKey(buf, key)
	*buf = append(*buf, '"')
	*buf = append(*buf, d.String()...)
	*buf = append(*buf, '"')
}

