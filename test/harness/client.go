//go:build e2e

package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"kam/test/harness/check"
)

// Exchange is one request and its answer, as the checkers see them.
type Exchange = check.Exchange

// Checker looks at every answer a suite gets and says what in it breaks its standard.
type Checker = check.Checker

// Client is one person, or one program, talking to kam over HTTP. A person keeps their session in the cookie jar,
// as a browser does; a program sends its token.
type Client struct {
	Name   string
	env    *Env
	http   *http.Client
	token  string
	origin bool
	// AppSecret is the key of their authenticator app, once they set one up.
	AppSecret []byte
}

// NewClient is someone with no session yet.
func (e *Env) NewClient(name string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{
		Name: name, env: e, origin: true,
		http: &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}
}

// WithToken is the same client sending a bearer token and no browser origin, like a program does.
func (c *Client) WithToken(token string) *Client {
	copied := *c
	copied.token, copied.origin = token, false
	copied.http = &http.Client{Timeout: c.http.Timeout, CheckRedirect: c.http.CheckRedirect}
	return &copied
}

// Response is an answer. Its methods fail the test with the body, so a failure says what kam answered.
type Response struct {
	t      *testing.T
	env    *Env
	id     string
	what   string
	Status int
	Header http.Header
	Body   []byte
}

func (c *Client) Get(t *testing.T, path string) *Response {
	t.Helper()
	return c.Do(t, "GET", path, nil)
}

func (c *Client) Post(t *testing.T, path string, body any) *Response {
	t.Helper()
	return c.Do(t, "POST", path, body)
}

// Do sends a request. A body that is url.Values goes as a form, []byte as it is, anything else as JSON.
func (c *Client) Do(t *testing.T, method, path string, body any) *Response {
	t.Helper()
	var raw []byte
	kind := ""
	switch b := body.(type) {
	case nil:
	case url.Values:
		raw, kind = []byte(b.Encode()), "application/x-www-form-urlencoded"
	case []byte:
		raw, kind = b, "application/octet-stream"
	default:
		encoded, err := json.Marshal(b)
		if err != nil {
			t.Fatalf("%s %s: encode the body: %v", method, path, err)
		}
		raw, kind = encoded, "application/json"
	}
	return c.Send(t, method, path, kind, raw, nil)
}

// Send is Do with the body and headers exactly as given, for webhooks and other signed requests.
func (c *Client) Send(t *testing.T, method, path, kind string, raw []byte, header http.Header) *Response {
	t.Helper()
	request, err := http.NewRequest(method, c.env.URL+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	for name, values := range header {
		request.Header[name] = values
	}
	if kind != "" {
		request.Header.Set("Content-Type", kind)
	}
	if request.Header.Get("X-Request-Id") == "" {
		request.Header.Set("X-Request-Id", newRequestID())
	}
	if request.Header.Get("Accept") == "" {
		request.Header.Set("Accept", "application/json")
	}
	if c.origin {
		request.Header.Set("Origin", c.env.URL)
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	answer, err := c.http.Do(request)
	if err != nil {
		t.Fatalf("%s %s as %s: %v", method, path, c.Name, err)
	}
	defer answer.Body.Close()
	body, err := io.ReadAll(answer.Body)
	if err != nil {
		t.Fatalf("%s %s as %s: read the answer: %v", method, path, c.Name, err)
	}
	exchange := Exchange{Method: method, Path: path, RequestHeader: request.Header, Request: raw, RequestType: kind, Status: answer.StatusCode, Header: answer.Header, Body: body}
	for _, checker := range c.env.Checkers {
		for _, problem := range checker.Check(exchange) {
			c.report(t, fmt.Sprintf("%s %s as %s → %d: %s", method, path, c.Name, answer.StatusCode, problem))
		}
	}
	if location := answer.Header.Get("Location"); answer.StatusCode == 201 && c.env.FollowCreated && strings.HasPrefix(location, "/api/") {
		if made := c.Get(t, location); made.Status != 200 {
			c.report(t, fmt.Sprintf("%s %s as %s made something at %s, which answers %d: %s", method, path, c.Name, location, made.Status, short(made.Body)))
		}
	}
	return &Response{t: t, env: c.env, id: request.Header.Get("X-Request-Id"), what: method + " " + path + " as " + c.Name, Status: answer.StatusCode, Header: answer.Header, Body: body}
}

// report fails the test with a checker's finding, unless it is known and waiting for a fix.
func (c *Client) report(t *testing.T, problem string) {
	t.Helper()
	if why := knownFinding(problem); why != "" {
		t.Logf("known (%s): %s", why, problem)
		return
	}
	t.Error(problem)
}

// Want fails the test unless the status is one of these.
func (r *Response) Want(status ...int) *Response {
	r.t.Helper()
	for _, one := range status {
		if r.Status == one {
			return r
		}
	}
	r.t.Fatalf("%s answered %d, want %v: %s", r.what, r.Status, status, short(r.Body))
	return r
}

// JSON reads the body into v.
func (r *Response) JSON(v any) *Response {
	r.t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		r.t.Fatalf("%s: the answer is not the JSON expected: %v: %s", r.what, err, short(r.Body))
	}
	return r
}

// Map is the body as a JSON object.
func (r *Response) Map() map[string]any {
	r.t.Helper()
	var m map[string]any
	r.JSON(&m)
	return m
}

func short(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > 600 {
		return text[:600] + "…"
	}
	return text
}
