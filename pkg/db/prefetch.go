package db

import (
	"errors"
	"io"
)

// prefetchReader reads src on its own goroutine, up to depth chunks ahead of
// the consumer. Importing a backup is single-threaded and CPU-bound, so this
// takes decompressing it off the parsing goroutine.
type prefetchReader struct {
	chunks   chan prefetchChunk
	free     chan []byte
	done     chan struct{}
	finished chan struct{}

	buf []byte // the chunk being consumed, returned to free once used up
	cur []byte // its unread remainder
	err error  // returned once cur is used up
}

type prefetchChunk struct {
	data []byte
	err  error
}

func newPrefetchReader(src io.Reader, size, depth int) *prefetchReader {
	p := &prefetchReader{
		chunks:   make(chan prefetchChunk, depth),
		free:     make(chan []byte, depth+2),
		done:     make(chan struct{}),
		finished: make(chan struct{}),
	}
	// depth chunks queued, one being consumed and one being filled.
	for i := 0; i < depth+2; i++ {
		p.free <- make([]byte, size)
	}
	go p.fill(src)
	return p
}

func (p *prefetchReader) fill(src io.Reader) {
	defer close(p.finished)
	for {
		var buf []byte
		select {
		case buf = <-p.free:
		case <-p.done:
			return
		}

		n, err := io.ReadFull(src, buf)
		if errors.Is(err, io.ErrUnexpectedEOF) {
			err = io.EOF
		}
		select {
		case p.chunks <- prefetchChunk{data: buf[:n], err: err}:
		case <-p.done:
			return
		}
		if err != nil {
			return
		}
	}
}

func (p *prefetchReader) Read(b []byte) (int, error) {
	for len(p.cur) == 0 {
		if p.buf != nil {
			p.free <- p.buf[:cap(p.buf)]
			p.buf = nil
		}
		if p.err != nil {
			return 0, p.err
		}
		c := <-p.chunks
		p.buf, p.cur, p.err = c.data, c.data, c.err
	}
	n := copy(b, p.cur)
	p.cur = p.cur[n:]
	return n, nil
}

// Close stops the reading goroutine and waits for it, after which src is no
// longer in use.
func (p *prefetchReader) Close() {
	close(p.done)
	<-p.finished
}
