//go:build e2e

// Package webhooks holds what the e2e suites need for webhooks: a receiver for those kam sends, which checks each call
// against Standard Webhooks (https://www.standardwebhooks.com, spec v1), and signers for those that code hosts and
// Slack send to kam.
package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Call is one call that the receiver took, with what was wrong with it.
type Call struct {
	ID       string
	At       time.Time
	Body     []byte
	Event    Event
	Problems []string
}

// Event is the body of a Standard Webhooks call.
type Event struct {
	Type      string          `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// Receiver is a web server on this machine that kam can call.
type Receiver struct {
	URL    string
	secret []byte
	mu     sync.Mutex
	calls  []Call
	answer []int
	got    chan struct{}
	read   int
}

// NewReceiver starts a receiver. Its secret is set once kam shows it, with Secret.
func NewReceiver(t *testing.T) *Receiver {
	r := &Receiver{got: make(chan struct{}, 100)}
	server := httptest.NewServer(http.HandlerFunc(r.serve))
	t.Cleanup(server.Close)
	r.URL = server.URL + "/hook"
	return r
}

// Secret takes the secret as kam shows it: whsec_ and the key in base64 (Standard Webhooks, "Signature scheme").
func (r *Receiver) Secret(t *testing.T, shown string) {
	t.Helper()
	key, ok := strings.CutPrefix(shown, "whsec_")
	raw, err := base64.StdEncoding.DecodeString(key)
	if !ok || err != nil || len(raw) < 24 || len(raw) > 64 {
		t.Fatalf("secret %q is not whsec_ and 24 to 64 bytes in base64 (Standard Webhooks)", shown)
	}
	r.mu.Lock()
	r.secret = raw
	r.mu.Unlock()
}

// AnswerNext makes the next calls get these statuses, one each; later calls get 204.
func (r *Receiver) AnswerNext(statuses ...int) {
	r.mu.Lock()
	r.answer = append(r.answer, statuses...)
	r.mu.Unlock()
}

// Wait gives the next call, or fails the test after the timeout.
func (r *Receiver) Wait(t *testing.T, timeout time.Duration) Call {
	t.Helper()
	select {
	case <-r.got:
	case <-time.After(timeout):
		t.Fatalf("no webhook call within %s", timeout)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.read++
	return r.calls[r.read-1]
}

// Calls are all calls so far.
func (r *Receiver) Calls() []Call {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Call(nil), r.calls...)
}

func (r *Receiver) serve(w http.ResponseWriter, request *http.Request) {
	body, _ := io.ReadAll(request.Body)
	r.mu.Lock()
	call := Call{ID: request.Header.Get("webhook-id"), At: time.Now(), Body: body}
	call.Problems = Verify(r.secret, request.Method, request.Header, body, call.At)
	if err := json.Unmarshal(body, &call.Event); err != nil {
		call.Problems = append(call.Problems, "the body is not {type, timestamp, data}: "+err.Error())
	} else if call.Event.Type == "" || call.Event.Timestamp.IsZero() || len(call.Event.Data) == 0 || call.Event.Data[0] != '{' {
		call.Problems = append(call.Problems, "the body needs type, timestamp and a data object (Standard Webhooks, \"Payload structure\")")
	}
	status := http.StatusNoContent
	if len(r.answer) > 0 {
		status, r.answer = r.answer[0], r.answer[1:]
	}
	r.calls = append(r.calls, call)
	r.mu.Unlock()
	w.WriteHeader(status)
	r.got <- struct{}{}
}

var messageID = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)

// Tolerance is how far the timestamp may be from now; the spec suggests five minutes against replays.
const Tolerance = 5 * time.Minute

// Verify checks one call as a receiver must, and gives what is wrong with it.
func Verify(secret []byte, method string, header http.Header, body []byte, now time.Time) []string {
	var problems []string
	if method != http.MethodPost {
		problems = append(problems, "webhooks are POST, not "+method)
	}
	if kind, _, _ := mime.ParseMediaType(header.Get("Content-Type")); kind != "application/json" {
		problems = append(problems, fmt.Sprintf("content type %q, want application/json", kind))
	}
	id, stamp, signatures := header.Get("webhook-id"), header.Get("webhook-timestamp"), header.Get("webhook-signature")
	if !messageID.MatchString(id) {
		problems = append(problems, fmt.Sprintf("webhook-id %q is missing or has odd characters (Standard Webhooks, \"Webhook metadata\")", id))
	}
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return append(problems, fmt.Sprintf("webhook-timestamp %q is not whole seconds since 1970", stamp))
	}
	if at := time.Unix(seconds, 0); at.Before(now.Add(-Tolerance)) || at.After(now.Add(Tolerance)) {
		problems = append(problems, fmt.Sprintf("webhook-timestamp is %s from now, outside the tolerance", now.Sub(at)))
	}
	if secret == nil {
		return problems
	}
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "%s.%s.%s", id, stamp, body)
	want := mac.Sum(nil)
	// Several signatures are separated by spaces, each "version,signature" (Standard Webhooks, "Signature scheme").
	matched := false
	for _, one := range strings.Fields(signatures) {
		version, signature, _ := strings.Cut(one, ",")
		got, err := base64.StdEncoding.DecodeString(signature)
		if version == "v1" && err == nil && hmac.Equal(got, want) {
			matched = true
		}
	}
	if !matched {
		problems = append(problems, fmt.Sprintf("no v1 signature in %q matches HMAC-SHA256 of id.timestamp.body", signatures))
	}
	return problems
}
