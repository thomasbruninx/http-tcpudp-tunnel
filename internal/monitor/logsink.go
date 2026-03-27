package monitor

import (
	"bytes"
	"io"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

type LogSink struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	lines  chan string
	closed bool
}

func NewLogSink(buffer int) *LogSink {
	if buffer < 1 {
		buffer = 1
	}
	return &LogSink{lines: make(chan string, buffer)}
}

func (s *LogSink) Lines() <-chan string {
	return s.lines
}

func (s *LogSink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return len(p), nil
	}

	_, _ = s.buf.Write(p)
	for {
		line, err := s.buf.ReadString('\n')
		if err != nil {
			break
		}
		s.emitLine(trimNewline(line))
	}
	return len(p), nil
}

func (s *LogSink) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	if s.buf.Len() > 0 {
		s.emitLine(trimNewline(s.buf.String()))
		s.buf.Reset()
	}
	close(s.lines)
}

func (s *LogSink) emitLine(line string) {
	if line == "" {
		return
	}
	select {
	case s.lines <- line:
	default:
		select {
		case <-s.lines:
		default:
		}
		s.lines <- line
	}
}

func trimNewline(s string) string {
	for len(s) > 0 {
		last := s[len(s)-1]
		if last != '\n' && last != '\r' {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}

func RedirectStderrToSink(sink io.Writer) (restore func() error, err error) {
	origFD, err := unix.Dup(int(os.Stderr.Fd()))
	if err != nil {
		return nil, err
	}

	r, w, err := os.Pipe()
	if err != nil {
		_ = unix.Close(origFD)
		return nil, err
	}
	if err := unix.Dup2(int(w.Fd()), int(os.Stderr.Fd())); err != nil {
		_ = unix.Close(origFD)
		_ = r.Close()
		_ = w.Close()
		return nil, err
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(sink, r)
	}()

	restore = func() error {
		_ = unix.Dup2(origFD, int(os.Stderr.Fd()))
		_ = unix.Close(origFD)
		_ = w.Close()
		wg.Wait()
		return r.Close()
	}
	return restore, nil
}
