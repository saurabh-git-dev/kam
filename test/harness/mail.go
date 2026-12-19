//go:build e2e

package harness

import (
	"bufio"
	"io"
	"net"
	"net/mail"
	"net/textproto"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// Mail catches what kam sends over SMTP, so a suite can read a message and the code in it. It speaks just enough
// SMTP (RFC 5321) for kam's client: no TLS, no authentication.
type Mail struct {
	Addr     string
	mu       sync.Mutex
	messages []Message
	arrived  chan struct{}
}

// Message is one email that kam sent.
type Message struct {
	From    string
	To      []string
	Subject string
	Body    string
}

func startMail(t *testing.T) *Mail {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("start the mail catcher: %v", err)
	}
	m := &Mail{Addr: listener.Addr().String(), arrived: make(chan struct{}, 100)}
	t.Cleanup(func() { listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go m.serve(conn)
		}
	}()
	return m
}

func (m *Mail) serve(conn net.Conn) {
	defer conn.Close()
	text := textproto.NewConn(conn)
	say := func(code int, line string) { _ = text.PrintfLine("%d %s", code, line) }
	say(220, "kam-e2e ready")
	var one Message
	for {
		line, err := text.ReadLine()
		if err != nil {
			return
		}
		verb, rest, _ := strings.Cut(line, " ")
		switch strings.ToUpper(verb) {
		case "EHLO", "HELO":
			say(250, "kam-e2e")
		case "MAIL":
			one = Message{From: address(rest)}
			say(250, "OK")
		case "RCPT":
			one.To = append(one.To, address(rest))
			say(250, "OK")
		case "DATA":
			say(354, "go on")
			raw, err := io.ReadAll(text.DotReader())
			if err != nil {
				return
			}
			if parsed, err := mail.ReadMessage(bufio.NewReader(strings.NewReader(string(raw)))); err == nil {
				body, _ := io.ReadAll(parsed.Body)
				one.Subject = parsed.Header.Get("Subject")
				one.Body = string(body)
			}
			m.mu.Lock()
			m.messages = append(m.messages, one)
			m.mu.Unlock()
			select {
			case m.arrived <- struct{}{}:
			default:
			}
			say(250, "OK")
		case "RSET", "NOOP":
			say(250, "OK")
		case "QUIT":
			say(221, "bye")
			return
		default:
			say(502, "not here")
		}
	}
}

// address takes the address out of "FROM:<a@b>" or "TO:<a@b>".
func address(arg string) string {
	_, after, _ := strings.Cut(arg, "<")
	before, _, _ := strings.Cut(after, ">")
	return strings.ToLower(before)
}

// To waits for the next message to this address, and fails the test if none comes within ten seconds.
func (m *Mail) To(t *testing.T, to string) Message {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		m.mu.Lock()
		for i, one := range m.messages {
			for _, address := range one.To {
				if address == strings.ToLower(to) {
					m.messages = append(m.messages[:i], m.messages[i+1:]...)
					m.mu.Unlock()
					return one
				}
			}
		}
		m.mu.Unlock()
		select {
		case <-m.arrived:
		case <-time.After(200 * time.Millisecond):
		case <-deadline:
			t.Fatalf("no email to %s within ten seconds", to)
		}
	}
}

var sixDigits = regexp.MustCompile(`\b\d{6}\b`)

// Code is the six-digit code in a message, for sign-in steps that send one.
func (one Message) Code(t *testing.T) string {
	t.Helper()
	code := sixDigits.FindString(one.Body)
	if code == "" {
		t.Fatalf("no six-digit code in the email %q", one.Subject)
	}
	return code
}
