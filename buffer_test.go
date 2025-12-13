package log

import (
	"testing"
)

func TestGetBuffer(t *testing.T) {
	buf := getBuffer()
	if buf == nil {
		t.Fatal("expected non-nil buffer from pool")
	}

	// Buffer should be reset (empty)
	if buf.Len() != 0 {
		t.Errorf("expected empty buffer, got length %d", buf.Len())
	}

	putBuffer(buf)
}

func TestPutBuffer_NormalSize(t *testing.T) {
	buf := getBuffer()

	// Write some data (less than maxBufferSize)
	data := make([]byte, 1024)
	buf.Write(data)

	// This should return buffer to pool (not discard)
	putBuffer(buf)

	// Get another buffer - could be the same one or a new one
	buf2 := getBuffer()
	if buf2 == nil {
		t.Fatal("expected non-nil buffer from pool")
	}
	putBuffer(buf2)
}

func TestPutBuffer_LargeBuffer(t *testing.T) {
	buf := getBuffer()

	// Grow buffer beyond maxBufferSize (64KB)
	largeData := make([]byte, 65*1024)
	buf.Write(largeData)

	if buf.Cap() <= maxBufferSize {
		t.Skip("buffer didn't grow large enough for this test")
	}

	// This should NOT panic and should discard the large buffer
	putBuffer(buf)

	// Get a new buffer - it should be a fresh one (not the large one)
	newBuf := getBuffer()
	if newBuf == nil {
		t.Fatal("expected non-nil buffer from pool")
	}

	// The new buffer should have reasonable capacity (not the huge one)
	// Note: We can't guarantee it's not the same buffer due to sync.Pool behavior,
	// but we can verify it's been reset
	if newBuf.Len() != 0 {
		t.Errorf("expected empty buffer, got length %d", newBuf.Len())
	}

	putBuffer(newBuf)
}

func TestBufferPool_Reuse(t *testing.T) {
	// Get and return multiple buffers to test pool reuse
	for i := 0; i < 10; i++ {
		buf := getBuffer()
		if buf == nil {
			t.Fatalf("iteration %d: expected non-nil buffer", i)
		}
		buf.WriteString("test data")
		putBuffer(buf)
	}
}
