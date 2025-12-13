package log

import (
	"bytes"
	"context"
	"errors"
	"io"
	"runtime"
	"sync"
	"testing"
	"time"

	stanzaconst "github.com/stanza-go/const"
)

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }

func BenchmarkLogger_Info(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Info("benchmark message")
	}
}

func BenchmarkLogger_Info_WithFields(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Info("benchmark message",
			String("user_id", "user-123"),
			Int("count", 42),
			Bool("active", true),
		)
	}
}

func BenchmarkLogger_With(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = logger.With(
			String("agency_id", "agency-001"),
			String("user_id", "user-xyz"),
		)
	}
}

func BenchmarkLogger_With_Chain(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		l := logger.With(String("a", "1"))
		l = l.With(String("b", "2"))
		l = l.With(String("c", "3"))
		_ = l
	}
}

func BenchmarkLogger_Debug(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Debug("debug message")
	}
}

func BenchmarkLogger_Warn(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Warn("warning message")
	}
}

func BenchmarkLogger_Error(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Error("error message")
	}
}

func BenchmarkLogger_Error_WithStacktrace(b *testing.B) {
	logger := createBenchLogger()
	err := errors.New("benchmark error")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Error("error with stacktrace", Err(err))
	}
}

func BenchmarkLogger_Disabled_Level(b *testing.B) {
	logger := &Logger{
		handler: newJSONHandler(discardWriter{}, parseLevel("warn")),
		attrs:   nil,
		now:     time.Now,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Debug("this should be filtered out")
	}
}

func BenchmarkLogger_Parallel(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			logger.Info("parallel benchmark",
				String("goroutine", "test"),
				Int("iteration", 1),
			)
		}
	})
}

func BenchmarkLogger_Parallel_WithFields(b *testing.B) {
	logger := createBenchLogger()

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			l := logger.With(String("request_id", "req-123"))
			l.Info("parallel with fields",
				String("user_id", "user-456"),
				Int("count", 100),
			)
		}
	})
}

func BenchmarkFromContext(b *testing.B) {
	ctx := context.WithValue(context.Background(), stanzaconst.CorrelationIdContextKey, "bench-cxid")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = FromContext(ctx)
	}
}

func BenchmarkField_String(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = String("key", "value")
	}
}

func BenchmarkField_Int(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = Int("key", 42)
	}
}

func BenchmarkField_Err(b *testing.B) {
	err := errors.New("test error")
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = Err(err)
	}
}

func BenchmarkField_Err_Nil(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = Err(nil)
	}
}

func BenchmarkCaptureStacktrace(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = captureStacktrace(1)
	}
}

func TestNoGoroutineLeak(t *testing.T) {
	runtime.GC()
	time.Sleep(10 * time.Millisecond)
	initialGoroutines := runtime.NumGoroutine()

	logger := createBenchLogger()

	// Run parallel logging
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				logger.Info("concurrent test", Int("iteration", n*100+j))
			}
		}(i)
	}
	wg.Wait()

	runtime.GC()
	time.Sleep(100 * time.Millisecond)

	finalGoroutines := runtime.NumGoroutine()

	if finalGoroutines > initialGoroutines+5 {
		t.Errorf("Potential goroutine leak: started with %d, ended with %d",
			initialGoroutines, finalGoroutines)
	}
}

func TestNoMemoryLeak(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	logger := createBenchLogger()
	err := errors.New("test error")

	// Run many iterations
	for i := 0; i < 10000; i++ {
		l := logger.With(
			String("request_id", "req-123"),
			String("user_id", "user-456"),
		)
		l.Info("test message", String("iteration", "test"))
		l.Error("error message", Err(err))
	}

	runtime.GC()
}

func BenchmarkJSONHandler(b *testing.B) {
	handler := newJSONHandler(discardWriter{}, parseLevel("debug"))
	logger := &Logger{
		handler: handler,
		attrs:   nil,
		now:     time.Now,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Info("benchmark", String("key", "value"))
	}
}

func BenchmarkPrettyHandler(b *testing.B) {
	handler := newPrettyHandler(discardWriter{}, parseLevel("debug"))
	logger := &Logger{
		handler: handler,
		attrs:   nil,
		now:     time.Now,
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Info("benchmark", String("key", "value"))
	}
}

func BenchmarkHighThroughput(b *testing.B) {
	var buf bytes.Buffer
	handler := newJSONHandler(&buf, parseLevel("info"))
	logger := &Logger{
		handler: handler,
		attrs:   nil,
		now:     time.Now,
	}
	logger = logger.With(
		String(CorrelationIDLogKey, "high-throughput-test"),
		String("service", "benchmark"),
		String("version", "1.0.0"),
	)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		logger.Info("request processed",
			String("method", "GET"),
			String("path", "/api/users"),
			Int("status", 200),
			Duration("latency", 150*time.Millisecond),
		)
		buf.Reset()
	}
}

func createBenchLogger() *Logger {
	handler := newJSONHandler(io.Discard, parseLevel("debug"))
	return &Logger{
		handler: handler,
		attrs:   nil,
		now:     time.Now,
	}
}

// ============================================================================
// Config Resolution Benchmarks
// ============================================================================

// BenchmarkResolveLevel benchmarks the level resolution function
func BenchmarkResolveLevel(b *testing.B) {
	b.Run("with_config", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = resolveLevel("production")
		}
	})

	b.Run("fallback_to_env", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = resolveLevel("local")
		}
	})
}

// BenchmarkResolveEncoder benchmarks the encoder resolution function
func BenchmarkResolveEncoder(b *testing.B) {
	b.Run("with_config", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = resolveEncoder("production")
		}
	})

	b.Run("fallback_to_env", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = resolveEncoder("local")
		}
	})
}

// BenchmarkNewHandler benchmarks handler creation with new config logic
func BenchmarkNewHandler(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = newHandler()
	}
}


