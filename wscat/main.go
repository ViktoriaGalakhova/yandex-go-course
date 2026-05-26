//go:build !solution

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

func dialWS(addr string) (*websocket.Conn, error) {
	c, resp, err := websocket.DefaultDialer.Dial(addr, nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	return c, err
}

func sendCloseFrame(c *websocket.Conn, mu *sync.Mutex) {
	mu.Lock()
	_ = c.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
		time.Now().Add(50*time.Millisecond),
	)
	mu.Unlock()
}

func closeConnOnce(c *websocket.Conn, once *sync.Once) {
	once.Do(func() {
		_ = c.Close()
	})
}

func watchSignals(ctx context.Context, cancel context.CancelFunc, c *websocket.Conn, mu *sync.Mutex, once *sync.Once) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case sig := <-sigCh:
		log.Printf("received signal %s", sig)
		cancel()
		sendCloseFrame(c, mu)
		closeConnOnce(c, once)
	case <-ctx.Done():
		return
	}
}

func recvLoop(ctx context.Context, c *websocket.Conn, cancel context.CancelFunc, once *sync.Once) {
	for {
		_, msg, err := c.ReadMessage()
		if err != nil {
			cancel()
			closeConnOnce(c, once)
			return
		}
		_, _ = os.Stdout.Write(msg)
		if ctx.Err() != nil {
			return
		}
	}
}

func writeText(c *websocket.Conn, mu *sync.Mutex, b []byte) error {
	mu.Lock()
	err := c.WriteMessage(websocket.TextMessage, b)
	mu.Unlock()
	return err
}

type stdinState struct {
	conn   *websocket.Conn
	mu     *sync.Mutex
	cancel context.CancelFunc
	once   *sync.Once
	acc    []byte
	buf    []byte
}

func newStdinState(c *websocket.Conn, mu *sync.Mutex, cancel context.CancelFunc, once *sync.Once) *stdinState {
	return &stdinState{
		conn:   c,
		mu:     mu,
		cancel: cancel,
		once:   once,
		buf:    make([]byte, 4096),
	}
}

func (s *stdinState) flushLine(line []byte) bool {
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	payload := append([]byte(nil), line...)
	if err := writeText(s.conn, s.mu, payload); err != nil {
		s.cancel()
		closeConnOnce(s.conn, s.once)
		return false
	}
	return true
}

func (s *stdinState) processChunk(n int) bool {
	if n == 0 {
		return true
	}
	s.acc = append(s.acc, s.buf[:n]...)
	for {
		idx := bytes.IndexByte(s.acc, '\n')
		if idx < 0 {
			break
		}
		line := s.acc[:idx]
		s.acc = append([]byte(nil), s.acc[idx+1:]...)
		if !s.flushLine(line) {
			return false
		}
	}
	return true
}

func (s *stdinState) flushPending() bool {
	if len(s.acc) == 0 {
		return true
	}
	line := s.acc
	s.acc = nil
	return s.flushLine(line)
}

func (s *stdinState) handleError(err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, io.EOF) {
		if !s.flushPending() {
			return false
		}
		s.cancel()
		return false
	}
	var pe *os.PathError
	if errors.As(err, &pe) && errors.Is(pe.Err, syscall.EAGAIN) {
		time.Sleep(5 * time.Millisecond)
		return true
	}
	if errors.Is(err, syscall.EAGAIN) {
		time.Sleep(5 * time.Millisecond)
		return true
	}
	s.cancel()
	closeConnOnce(s.conn, s.once)
	return false
}

func stdinLoop(ctx context.Context, c *websocket.Conn, mu *sync.Mutex, cancel context.CancelFunc, once *sync.Once) {
	state := newStdinState(c, mu, cancel, once)
	fd := int(os.Stdin.Fd())
	_ = syscall.SetNonblock(fd, true)

	for {
		if ctx.Err() != nil {
			return
		}
		n, err := os.Stdin.Read(state.buf)
		if !state.processChunk(n) {
			return
		}
		if !state.handleError(err) {
			return
		}
	}
}

func runClient(ctx context.Context, c *websocket.Conn, cancel context.CancelFunc) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var once sync.Once

	wg.Add(1)
	go func() {
		defer wg.Done()
		watchSignals(ctx, cancel, c, &mu, &once)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		recvLoop(ctx, c, cancel, &once)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		stdinLoop(ctx, c, &mu, cancel, &once)
	}()

	<-ctx.Done()
	wg.Wait()
	sendCloseFrame(c, &mu)
	closeConnOnce(c, &once)
}

func main() {
	addr := flag.String("addr", "", "")
	flag.Parse()

	c, err := dialWS(*addr)
	if err != nil {
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	runClient(ctx, c, cancel)
}
