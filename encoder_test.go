package log

import (
	"encoding/json"
	"testing"
	"time"
)

func TestAppendEscapedString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple", "hello", "hello"},
		{"empty", "", ""},
		{"quote", `say "hello"`, `say \"hello\"`},
		{"backslash", `path\to\file`, `path\\to\\file`},
		{"newline", "line1\nline2", `line1\nline2`},
		{"carriage_return", "line1\rline2", `line1\rline2`},
		{"tab", "col1\tcol2", `col1\tcol2`},
		{"mixed_escapes", "say \"hi\"\nbye", `say \"hi\"\nbye`},
		{"unicode", "こんにちは", "こんにちは"},
		{"emoji", "Hello 👋 World", "Hello 👋 World"},
		{"control_char_null", "a\x00b", `a\u0000b`},
		{"control_char_bell", "a\x07b", `a\u0007b`},
		{"control_char_backspace", "a\x08b", `a\u0008b`},
		{"control_char_form_feed", "a\x0cb", `a\u000cb`},
		{"unicode_replacement", string([]byte{0xff, 0xfe}), `\ufffd\ufffd`},
		{"special_chars", "<>&'", "<>&'"},
		{"json_injection", `{"key":"value"}`, `{\"key\":\"value\"}`},
		{"url", "https://example.com/path?q=1&b=2", "https://example.com/path?q=1&b=2"},
		{"multiline", "line1\nline2\nline3", `line1\nline2\nline3`},
		{"whitespace_mixed", "a \t\n\r b", `a \t\n\r b`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf []byte
			buf = appendEscapedString(buf, tt.input)
			result := string(buf)
			if result != tt.expected {
				t.Errorf("appendEscapedString(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestAppendEscapedString_JSONValid(t *testing.T) {
	testStrings := []string{
		"hello",
		"say \"hello\"",
		"path\\to\\file",
		"line1\nline2",
		"こんにちは",
		"Hello 👋 World",
		"a\x00b",
		"a\tb",
		`{"nested":"json"}`,
		"<script>alert('xss')</script>",
	}

	for _, s := range testStrings {
		var buf []byte
		buf = append(buf, '"')
		buf = appendEscapedString(buf, s)
		buf = append(buf, '"')

		var decoded string
		if err := json.Unmarshal(buf, &decoded); err != nil {
			t.Errorf("Invalid JSON for input %q: %v\nOutput: %s", s, err, buf)
		} else if decoded != s && s != string([]byte{0xff, 0xfe}) {
			t.Errorf("Roundtrip mismatch for %q: got %q", s, decoded)
		}
	}
}

func TestAppendString(t *testing.T) {
	var buf []byte
	appendString(&buf, "user", "john")
	expected := `"user":"john"`
	if string(buf) != expected {
		t.Errorf("appendString = %q, expected %q", buf, expected)
	}
}

func TestAppendInt(t *testing.T) {
	tests := []struct {
		name     string
		value    int64
		expected string
	}{
		{"positive", 42, `"count":42`},
		{"negative", -100, `"count":-100`},
		{"zero", 0, `"count":0`},
		{"large", 9223372036854775807, `"count":9223372036854775807`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf []byte
			appendInt(&buf, "count", tt.value)
			if string(buf) != tt.expected {
				t.Errorf("appendInt = %q, expected %q", buf, tt.expected)
			}
		})
	}
}

func TestAppendUint(t *testing.T) {
	var buf []byte
	appendUint(&buf, "bytes", 18446744073709551615)
	expected := `"bytes":18446744073709551615`
	if string(buf) != expected {
		t.Errorf("appendUint = %q, expected %q", buf, expected)
	}
}

func TestAppendFloat(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		contains string
	}{
		{"positive", 3.14159, "3.14159"},
		{"negative", -273.15, "-273.15"},
		{"zero", 0.0, "0"},
		{"integer", 42.0, "42"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf []byte
			appendFloat(&buf, "rate", tt.value)
			result := string(buf)
			if result != `"rate":`+tt.contains {
				t.Errorf("appendFloat = %q, expected to contain %q", result, tt.contains)
			}
		})
	}
}

func TestAppendBool(t *testing.T) {
	var bufTrue []byte
	appendBool(&bufTrue, "active", true)
	if string(bufTrue) != `"active":true` {
		t.Errorf("appendBool(true) = %q", bufTrue)
	}

	var bufFalse []byte
	appendBool(&bufFalse, "active", false)
	if string(bufFalse) != `"active":false` {
		t.Errorf("appendBool(false) = %q", bufFalse)
	}
}

func TestAppendTime(t *testing.T) {
	fixedTime := time.Date(2024, 12, 10, 15, 30, 45, 123456000, time.UTC)
	var buf []byte
	appendTime(&buf, "ts", fixedTime)
	expected := `"ts":"2024-12-10T15:30:45.123456Z"`
	if string(buf) != expected {
		t.Errorf("appendTime = %q, expected %q", buf, expected)
	}
}

func TestAppendTime_NonUTC(t *testing.T) {
	loc, _ := time.LoadLocation("America/New_York")
	localTime := time.Date(2024, 12, 10, 10, 30, 45, 123456000, loc)
	var buf []byte
	appendTime(&buf, "ts", localTime)

	result := string(buf)
	if result != `"ts":"2024-12-10T15:30:45.123456Z"` {
		t.Errorf("appendTime with non-UTC = %q", result)
	}
}

func TestAppendDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{"milliseconds", 150 * time.Millisecond, `"latency":"150ms"`},
		{"seconds", 5 * time.Second, `"latency":"5s"`},
		{"minutes", 2 * time.Minute, `"latency":"2m0s"`},
		{"complex", 1*time.Hour + 30*time.Minute + 45*time.Second, `"latency":"1h30m45s"`},
		{"zero", 0, `"latency":"0s"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf []byte
			appendDuration(&buf, "latency", tt.duration)
			if string(buf) != tt.expected {
				t.Errorf("appendDuration = %q, expected %q", buf, tt.expected)
			}
		})
	}
}

func TestAppendIntWidth(t *testing.T) {
	tests := []struct {
		n        int
		width    int
		expected string
	}{
		{5, 2, "05"},
		{12, 2, "12"},
		{123, 3, "123"},
		{7, 3, "007"},
		{0, 2, "00"},
		{2024, 4, "2024"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			var buf []byte
			buf = appendIntWidth(buf, tt.n, tt.width)
			if string(buf) != tt.expected {
				t.Errorf("appendIntWidth(%d, %d) = %q, expected %q", tt.n, tt.width, buf, tt.expected)
			}
		})
	}
}

func TestCompleteJSONObject(t *testing.T) {
	var buf []byte
	appendObjectStart(&buf)
	appendString(&buf, "level", "INFO")
	appendComma(&buf)
	appendString(&buf, "msg", "hello world")
	appendComma(&buf)
	appendInt(&buf, "count", 42)
	appendComma(&buf)
	appendBool(&buf, "active", true)
	appendObjectEnd(&buf)

	var parsed map[string]any
	if err := json.Unmarshal(buf, &parsed); err != nil {
		t.Fatalf("Invalid JSON: %v\nOutput: %s", err, buf)
	}

	if parsed["level"] != "INFO" {
		t.Errorf("level = %v", parsed["level"])
	}
	if parsed["msg"] != "hello world" {
		t.Errorf("msg = %v", parsed["msg"])
	}
	if parsed["count"] != float64(42) {
		t.Errorf("count = %v", parsed["count"])
	}
	if parsed["active"] != true {
		t.Errorf("active = %v", parsed["active"])
	}
}

func BenchmarkAppendEscapedString_Simple(b *testing.B) {
	s := "hello world this is a simple string"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var buf []byte
		buf = appendEscapedString(buf, s)
		_ = buf
	}
}

func BenchmarkAppendEscapedString_WithEscapes(b *testing.B) {
	s := "hello \"world\" with\nnewlines\tand\ttabs"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var buf []byte
		buf = appendEscapedString(buf, s)
		_ = buf
	}
}

func BenchmarkAppendEscapedString_Unicode(b *testing.B) {
	s := "こんにちは世界 Hello 👋 World"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		var buf []byte
		buf = appendEscapedString(buf, s)
		_ = buf
	}
}

