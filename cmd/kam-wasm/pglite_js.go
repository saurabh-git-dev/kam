//go:build js

package main

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"sync"
	"syscall/js"
	"time"
)

// pgliteConn is a net.Conn whose other end is PGlite. Write splits the frontend bytes into messages and hands each
// to globalThis.kamPg, which returns a Promise of PGlite's answer; Read returns those answers. It handles the SSL
// and cancel requests itself, as pglite-socket does.
type pgliteConn struct {
	mu       sync.Mutex
	wake     *sync.Cond
	pending  []byte
	answers  []byte
	closed   bool
	started  bool
	deadline time.Time
	timer    *time.Timer
}

func dialPGlite(context.Context, string, string) (net.Conn, error) {
	c := &pgliteConn{}
	c.wake = sync.NewCond(&c.mu)
	return c, nil
}

const (
	sslRequest     = 80877103
	gssRequest     = 80877104
	cancelRequest  = 80877102
	protocolV3     = 196608
	terminateFrame = 'X'
)

func (c *pgliteConn) Write(b []byte) (int, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return 0, net.ErrClosed
	}
	c.pending = append(c.pending, b...)
	var messages [][]byte
	for {
		buf := c.pending
		if !c.started && len(buf) >= 8 {
			size, code := binary.BigEndian.Uint32(buf), binary.BigEndian.Uint32(buf[4:])
			if size == 8 && (code == sslRequest || code == gssRequest) {
				c.answers = append(c.answers, 'N')
				c.pending = buf[8:]
				continue
			}
			if size == 16 && code == cancelRequest {
				c.pending = buf[16:]
				continue
			}
			if code == protocolV3 && len(buf) >= int(size) {
				messages = append(messages, buf[:size:size])
				c.pending = buf[size:]
				c.started = true
				continue
			}
		}
		if len(buf) < 5 {
			break
		}
		size := 1 + int(binary.BigEndian.Uint32(buf[1:]))
		if len(buf) < size {
			break
		}
		messages = append(messages, buf[:size:size])
		c.pending = buf[size:]
	}
	c.wake.Broadcast()
	c.mu.Unlock()
	for _, m := range messages {
		if m[0] == terminateFrame {
			continue
		}
		answer, err := pgliteExec(m)
		if err != nil {
			return 0, err
		}
		c.mu.Lock()
		c.answers = append(c.answers, answer...)
		c.wake.Broadcast()
		c.mu.Unlock()
	}
	return len(b), nil
}

// pgliteExec sends one message and waits for the Promise; this goroutine blocks while the JS event loop runs.
func pgliteExec(message []byte) ([]byte, error) {
	in := js.Global().Get("Uint8Array").New(len(message))
	js.CopyBytesToJS(in, message)
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	onAnswer := js.FuncOf(func(_ js.Value, args []js.Value) any {
		data := make([]byte, args[0].Get("length").Int())
		js.CopyBytesToGo(data, args[0])
		done <- result{data: data}
		return nil
	})
	onError := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{err: errors.New("pglite: " + js.Global().Get("String").Invoke(args[0]).String())}
		return nil
	})
	defer onAnswer.Release()
	defer onError.Release()
	js.Global().Call("kamPg", in).Call("then", onAnswer, onError)
	r := <-done
	return r.data, r.err
}

func (c *pgliteConn) Read(b []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.answers) == 0 {
		if c.closed {
			return 0, net.ErrClosed
		}
		if !c.deadline.IsZero() && !time.Now().Before(c.deadline) {
			return 0, os.ErrDeadlineExceeded
		}
		c.wake.Wait()
	}
	n := copy(b, c.answers)
	c.answers = c.answers[n:]
	return n, nil
}

func (c *pgliteConn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.wake.Broadcast()
	c.mu.Unlock()
	return nil
}

func (c *pgliteConn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deadline = t
	if c.timer != nil {
		c.timer.Stop()
	}
	if !t.IsZero() {
		c.timer = time.AfterFunc(time.Until(t), func() {
			c.mu.Lock()
			c.wake.Broadcast()
			c.mu.Unlock()
		})
	}
	c.wake.Broadcast()
	return nil
}

func (c *pgliteConn) SetDeadline(t time.Time) error    { return c.SetReadDeadline(t) }
func (c *pgliteConn) SetWriteDeadline(time.Time) error { return nil }
func (c *pgliteConn) LocalAddr() net.Addr              { return pgliteAddr{} }
func (c *pgliteConn) RemoteAddr() net.Addr             { return pgliteAddr{} }

type pgliteAddr struct{}

func (pgliteAddr) Network() string { return "pglite" }
func (pgliteAddr) String() string  { return "pglite" }
