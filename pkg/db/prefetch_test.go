package db

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

func TestPrefetchReader(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789abcdef"), 1000) // 16,000 bytes

	t.Run("returns the source unchanged across chunk boundaries", func(t *testing.T) {
		// 7-byte chunks, so nearly every read spans more than one.
		p := newPrefetchReader(bytes.NewReader(data), 7, 3)
		defer p.Close()
		got, err := io.ReadAll(p)
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		if !bytes.Equal(got, data) {
			t.Errorf("got %d bytes, want the %d written", len(got), len(data))
		}
	})

	t.Run("passes on a read error after the data before it", func(t *testing.T) {
		broken := errors.New("zip: checksum error")
		src := io.MultiReader(bytes.NewReader(data[:100]), iotest.ErrReader(broken))
		p := newPrefetchReader(src, 64, 2)
		defer p.Close()
		got, err := io.ReadAll(p)
		if !errors.Is(err, broken) {
			t.Errorf("err: got %v, want %v", err, broken)
		}
		if !bytes.Equal(got, data[:100]) {
			t.Errorf("got %d bytes before the error, want 100", len(got))
		}
	})

	t.Run("closing before the end stops the reader", func(t *testing.T) {
		p := newPrefetchReader(bytes.NewReader(data), 16, 2)
		if _, err := p.Read(make([]byte, 10)); err != nil {
			t.Fatalf("Read: %v", err)
		}
		p.Close() // must return, not leave the goroutine blocked on a full queue
	})
}
