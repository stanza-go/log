package log

import (
	"runtime"
	"strconv"
	"strings"
)

// logPackagePath is the import path of this package, used for filtering stacktraces.
const logPackagePath = "github.com/stanza-go/log"

func captureStacktrace(skip int) string {
	const maxDepth = 32
	var pcs [maxDepth]uintptr
	n := runtime.Callers(skip, pcs[:])
	if n == 0 {
		return ""
	}

	frames := runtime.CallersFrames(pcs[:n])
	buf := getBuffer()
	defer putBuffer(buf)

	first := true
	for {
		frame, more := frames.Next()

		// Skip runtime frames
		if strings.HasPrefix(frame.Function, "runtime.") {
			if !more {
				break
			}
			continue
		}

		// Skip this log package frames (robust: checks function's package path)
		if isLogPackageFrame(frame.Function) {
			if !more {
				break
			}
			continue
		}

		if !first {
			buf.WriteByte('\n')
		}
		first = false

		buf.WriteString(frame.Function)
		buf.WriteString("\n\t")
		buf.WriteString(frame.File)
		buf.WriteByte(':')
		buf.WriteString(strconv.Itoa(frame.Line))

		if !more {
			break
		}
	}

	return buf.String()
}

// isLogPackageFrame checks if a function belongs to this log package's internal code.
// Uses the function's full name which includes the package path,
// making it robust against vendoring and file renames.
// Test functions are not filtered to preserve useful stacktrace info during testing.
func isLogPackageFrame(funcName string) bool {
	// Function names look like: github.com/stanza-go/log.captureStacktrace
	// or github.com/stanza-go/log.(*jsonHandler).Handle
	if !strings.HasPrefix(funcName, logPackagePath+".") {
		return false
	}

	// Don't filter test-related functions to preserve test stacktraces
	shortName := funcName[len(logPackagePath)+1:]
	if strings.HasPrefix(shortName, "Test") ||
		strings.HasPrefix(shortName, "Benchmark") ||
		strings.Contains(shortName, "_test.") ||
		strings.HasPrefix(shortName, "helper") {
		return false
	}

	return true
}

// getCallerInfo returns both caller location and function name from a single runtime.Caller() call.
// This is more efficient than calling getCaller() and getFuncName() separately.
func getCallerInfo(skip int) (caller, funcName string) {
	pc, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown", "unknown"
	}

	// Build caller string
	file = extractModulePath(file)
	buf := getBuffer()
	buf.WriteString(file)
	buf.WriteByte(':')
	buf.WriteString(strconv.Itoa(line))
	caller = buf.String()
	putBuffer(buf)

	// Get func name (reuse pc from same call)
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return caller, "unknown"
	}
	funcName = formatFuncName(fn.Name())

	return caller, funcName
}

func formatFuncName(fullName string) string {
	// Fast path: check for github.com (most common case)
	if idx := strings.Index(fullName, "github.com/"); idx >= 0 {
		return extractShortFuncName(fullName[idx+len("github.com/"):])
	}

	// Check other common prefixes
	for _, prefix := range [...]string{"gitlab.com/", "bitbucket.org/", "golang.org/", "gopkg.in/"} {
		if idx := strings.Index(fullName, prefix); idx >= 0 {
			return extractShortFuncName(fullName[idx+len(prefix):])
		}
	}

	// Fallback: just use the part after the last slash
	if idx := strings.LastIndexByte(fullName, '/'); idx >= 0 {
		return cleanFuncName(fullName[idx+1:])
	}

	return cleanFuncName(fullName)
}

// extractShortFuncName extracts a short function name from a path like "org/repo/pkg.Func"
// Input: "stanza-go/log/pkg.(*Type).Method" -> "pkg.Type.Method"
func extractShortFuncName(afterPrefix string) string {
	// Find the second slash (after org/repo)
	slashCount := 0
	for i := 0; i < len(afterPrefix); i++ {
		if afterPrefix[i] == '/' {
			slashCount++
			if slashCount == 2 {
				// Found org/repo/, now get everything after
				return cleanFuncName(strings.ReplaceAll(afterPrefix[i+1:], "/", "."))
			}
		}
	}

	// Only one slash (e.g., "repo/pkg.Func")
	if slashCount == 1 {
		if slashIdx := strings.IndexByte(afterPrefix, '/'); slashIdx >= 0 {
			return cleanFuncName(afterPrefix[slashIdx+1:])
		}
	}

	return cleanFuncName(afterPrefix)
}

// cleanFuncName removes pointer receiver markers: "(*Type)" -> "Type"
func cleanFuncName(name string) string {
	// Fast path: no pointer receiver
	if !strings.Contains(name, "(*") {
		return name
	}
	// Remove "(*" and ")" - these always come in pairs
	name = strings.ReplaceAll(name, "(*", "")
	name = strings.ReplaceAll(name, ")", "")
	return name
}

func extractModulePath(path string) string {
	rootIndicators := []string{
		"/internal/",
		"/cmd/",
		"/pkg/",
		"/api/",
		"/app/",
		"/src/",
		"/handler/",
		"/service/",
		"/domain/",
		"/example/",
	}

	for _, indicator := range rootIndicators {
		if idx := strings.Index(path, indicator); idx >= 0 {
			return path[idx+1:]
		}
	}

	if idx := strings.Index(path, "github.com/"); idx >= 0 {
		afterGithub := path[idx+len("github.com/"):]
		slashCount := 0
		for i, c := range afterGithub {
			if c == '/' {
				slashCount++
				if slashCount == 2 {
					return afterGithub[i+1:]
				}
			}
		}
	}

	return shortenPathN(path, 4)
}

func shortenPathN(path string, n int) string {
	parts := strings.Split(path, "/")
	if len(parts) <= n {
		return path
	}
	return strings.Join(parts[len(parts)-n:], "/")
}
