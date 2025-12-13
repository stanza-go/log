package log

import (
	"strings"
	"testing"
)

func TestFormatFuncName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "github_with_internal",
			input:    "github.com/company/repo/internal/domain/user/service.GetUser",
			expected: "internal.domain.user.service.GetUser",
		},
		{
			name:     "github_with_pkg",
			input:    "github.com/org/myproject/pkg/handler.HandleRequest",
			expected: "pkg.handler.HandleRequest",
		},
		{
			name:     "github_with_pointer_receiver",
			input:    "github.com/company/repo/internal/service.(*UserService).GetUser",
			expected: "internal.service.UserService.GetUser",
		},
		{
			name:     "gitlab_module",
			input:    "gitlab.com/org/repo/internal/api.Handler",
			expected: "internal.api.Handler",
		},
		{
			name:     "bitbucket_module",
			input:    "bitbucket.org/team/project/pkg/util.Helper",
			expected: "pkg.util.Helper",
		},
		{
			name:     "simple_package",
			input:    "main.main",
			expected: "main.main",
		},
		{
			name:     "root_package_github",
			input:    "github.com/org/repo.Init",
			expected: "repo.Init",
		},
		{
			name:     "no_module_prefix",
			input:    "mypackage/subpkg.Function",
			expected: "subpkg.Function",
		},
		{
			name:     "gopkg_in",
			input:    "gopkg.in/yaml.v3/internal.Parse",
			expected: "internal.Parse",
		},
		{
			name:     "golang_org",
			input:    "golang.org/x/tools/internal/pkg.Do",
			expected: "internal.pkg.Do",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatFuncName(tt.input)
			if result != tt.expected {
				t.Errorf("formatFuncName(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExtractModulePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "internal_path",
			input:    "/Users/me/go/src/github.com/company/repo/internal/domain/user/service.go",
			expected: "internal/domain/user/service.go",
		},
		{
			name:     "pkg_path",
			input:    "/home/user/project/pkg/util/helper.go",
			expected: "pkg/util/helper.go",
		},
		{
			name:     "cmd_path",
			input:    "/app/cmd/server/main.go",
			expected: "cmd/server/main.go",
		},
		{
			name:     "api_path",
			input:    "/workspace/api/v1/handler.go",
			expected: "api/v1/handler.go",
		},
		{
			name:     "app_path",
			input:    "/code/app/service/user.go",
			expected: "app/service/user.go",
		},
		{
			name:     "src_path",
			input:    "/project/src/module/file.go",
			expected: "src/module/file.go",
		},
		{
			name:     "handler_path",
			input:    "/code/handler/user_handler.go",
			expected: "handler/user_handler.go",
		},
		{
			name:     "service_path",
			input:    "/code/service/user_service.go",
			expected: "service/user_service.go",
		},
		{
			name:     "domain_path",
			input:    "/code/domain/user/entity.go",
			expected: "domain/user/entity.go",
		},
		{
			name:     "github_fallback",
			input:    "/go/mod/github.com/org/repo/file.go",
			expected: "file.go",
		},
		{
			name:     "short_path",
			input:    "/a/b.go",
			expected: "/a/b.go",
		},
		{
			name:     "very_long_path_fallback",
			input:    "/very/long/path/without/indicators/to/some/deep/file.go",
			expected: "to/some/deep/file.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractModulePath(tt.input)
			if result != tt.expected {
				t.Errorf("extractModulePath(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestShortenPathN(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		n        int
		expected string
	}{
		{"4_components", "/a/b/c/d/e/f.go", 4, "c/d/e/f.go"},
		{"3_components", "/a/b/c/d/e.go", 3, "c/d/e.go"},
		{"2_components", "/a/b/c.go", 2, "b/c.go"},
		{"1_component", "/a/b/c.go", 1, "c.go"},
		{"path_shorter_than_n", "a/b.go", 5, "a/b.go"},
		{"exact_match", "a/b/c/d.go", 4, "a/b/c/d.go"},
		{"single_file", "file.go", 3, "file.go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shortenPathN(tt.path, tt.n)
			if result != tt.expected {
				t.Errorf("shortenPathN(%q, %d) = %q, expected %q", tt.path, tt.n, result, tt.expected)
			}
		})
	}
}

func TestCaptureStacktrace(t *testing.T) {
	stacktrace := helperCaptureStacktrace()

	if stacktrace == "" {
		t.Error("expected non-empty stacktrace")
	}

	// Should contain the test function name
	if !strings.Contains(stacktrace, "TestCaptureStacktrace") {
		t.Errorf("expected stacktrace to contain 'TestCaptureStacktrace', got: %s", stacktrace)
	}

	// Should contain file:line format
	if !strings.Contains(stacktrace, ".go:") {
		t.Errorf("expected stacktrace to contain file:line, got: %s", stacktrace)
	}

	// Should NOT contain runtime frames
	if strings.Contains(stacktrace, "runtime/") {
		t.Errorf("expected stacktrace to NOT contain runtime frames, got: %s", stacktrace)
	}
}

func helperCaptureStacktrace() string {
	return captureStacktrace(2)
}

func TestCaptureStacktrace_FiltersLogPackage(t *testing.T) {
	stacktrace := captureStacktrace(1)

	internalFiles := []string{
		"/log/log.go",
		"/log/handler.go",
		"/log/json.go",
		"/log/pretty.go",
	}

	for _, file := range internalFiles {
		if strings.Contains(stacktrace, file) {
			t.Errorf("stacktrace should NOT contain %s, got: %s", file, stacktrace)
		}
	}
}

func TestCaptureStacktrace_SkipParameter(t *testing.T) {
	stack1 := captureStacktrace(1)
	stack2 := captureStacktrace(2)

	if stack1 == "" || stack2 == "" {
		t.Error("expected non-empty stacktraces")
	}
}

func TestCaptureStacktrace_NoFrames(t *testing.T) {
	// Pass very high skip value to trigger n==0 (no valid frames)
	result := captureStacktrace(10000)
	if result != "" {
		t.Errorf("expected empty stacktrace for very high skip, got: %s", result)
	}
}

func TestGetCallerInfo(t *testing.T) {
	caller, funcName := getCallerInfo(1)

	if caller == "unknown" {
		t.Error("expected valid caller, got 'unknown'")
	}
	if !strings.Contains(caller, "stacktrace_test.go:") {
		t.Errorf("expected caller to contain 'stacktrace_test.go:', got: %s", caller)
	}
	if !strings.Contains(funcName, "TestGetCallerInfo") {
		t.Errorf("expected func name to contain 'TestGetCallerInfo', got: %s", funcName)
	}
}

func TestGetCallerInfo_InvalidSkip(t *testing.T) {
	// Pass very high skip value to trigger both !ok and fn==nil paths
	caller, funcName := getCallerInfo(10000)

	if caller != "unknown" {
		t.Errorf("expected caller='unknown' for invalid skip, got: %s", caller)
	}
	if funcName != "unknown" {
		t.Errorf("expected funcName='unknown' for invalid skip, got: %s", funcName)
	}
}

func TestExtractShortFuncName_SingleSlash(t *testing.T) {
	// Test the slashCount==1 branch
	result := extractShortFuncName("repo/pkg.Func")
	expected := "pkg.Func"
	if result != expected {
		t.Errorf("extractShortFuncName('repo/pkg.Func') = %q, expected %q", result, expected)
	}
}

func TestExtractShortFuncName_NoSlash(t *testing.T) {
	// Test case with no slashes (slashCount==0)
	result := extractShortFuncName("pkg.Func")
	expected := "pkg.Func"
	if result != expected {
		t.Errorf("extractShortFuncName('pkg.Func') = %q, expected %q", result, expected)
	}
}

func TestExtractShortFuncName_TwoSlashes(t *testing.T) {
	// Test the normal case (slashCount>=2)
	result := extractShortFuncName("org/repo/pkg.Func")
	expected := "pkg.Func"
	if result != expected {
		t.Errorf("extractShortFuncName('org/repo/pkg.Func') = %q, expected %q", result, expected)
	}
}

func TestCleanFuncName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"no_pointer", "pkg.Method", "pkg.Method"},
		{"with_pointer", "pkg.(*Type).Method", "pkg.Type.Method"},
		{"multiple_pointers", "pkg.(*A).(*B).Method", "pkg.A.B.Method"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanFuncName(tt.input)
			if result != tt.expected {
				t.Errorf("cleanFuncName(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsLogPackageFrame(t *testing.T) {
	tests := []struct {
		name     string
		funcName string
		expected bool
	}{
		{"log_internal_func", "github.com/stanza-go/log.captureStacktrace", true},
		{"log_handler", "github.com/stanza-go/log.(*jsonHandler).Handle", true},
		{"test_function", "github.com/stanza-go/log.TestSomething", false},
		{"benchmark_function", "github.com/stanza-go/log.BenchmarkSomething", false},
		{"other_package", "github.com/other/pkg.Function", false},
		{"helper_function", "github.com/stanza-go/log.helperCaptureStacktrace", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isLogPackageFrame(tt.funcName)
			if result != tt.expected {
				t.Errorf("isLogPackageFrame(%q) = %v, expected %v", tt.funcName, result, tt.expected)
			}
		})
	}
}

