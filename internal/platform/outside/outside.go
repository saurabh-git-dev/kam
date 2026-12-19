// Package outside connects Pilot to other tools over MCP. It decides which addresses may be reached, and it treats
// everything that comes back as text by someone else.
package outside

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"kam/internal/platform/linkpreview"
	"kam/internal/platform/product"
)

const (
	maxTools  = 200
	maxSchema = 12 << 10
	maxAbout  = 1000
	maxBody   = 4 << 20
)

var (
	// ErrSignIn means that the service did not accept the key or the sign-in.
	ErrSignIn = errors.New("the service did not accept the sign-in")
	errTarget = errors.New("this address may not be reached")
)

// Service is one connection, ready to use.
type Service struct {
	URL string
	// Headers are sent with each request to the service itself, and nowhere else.
	Headers []Header
}

// Header is one line that signs a request in.
type Header struct {
	Name  string `json:"name" check:"max=200"`
	Value string `json:"value" check:"max=4000"`
}

// The ways to write a key into headers.
const (
	Bearer = "bearer"
	Basic  = "basic"
	Plain  = "headers"
)

var headerName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,60}$`)

// These decide where a request goes or how it is read, so they cannot carry a key.
var otherHeaders = []string{"host", "content-length", "content-type", "transfer-encoding", "connection", "accept", "cookie", "mcp-session-id", "mcp-protocol-version"}

// HeaderNames checks the headers that an admin named.
func HeaderNames(names []string) error {
	if len(names) > 10 {
		return Problem("Use up to 10 headers.")
	}
	seen := map[string]bool{}
	for _, name := range names {
		low := strings.ToLower(name)
		if !headerName.MatchString(name) || slices.Contains(otherHeaders, low) {
			return Problem("The header “" + tidy(name, 60) + "” cannot carry a key.")
		}
		if seen[low] {
			return Problem("The header “" + name + "” is there twice.")
		}
		seen[low] = true
	}
	return nil
}

// Headers writes what someone typed in the way that the service reads it.
func Headers(way string, names, typed []string) ([]Header, error) {
	want := map[string]int{Bearer: 1, Basic: 2, Plain: len(names)}[way]
	if want == 0 || len(typed) != want {
		return nil, Problem("Fill in every field of the key.")
	}
	values := make([]string, want)
	for i, value := range typed {
		values[i] = strings.TrimSpace(value)
		if values[i] == "" {
			return nil, Problem("Fill in every field of the key.")
		}
		if len(value) > 4000 || strings.ContainsFunc(values[i], func(r rune) bool { return r < 32 || r == 127 || r > 126 && way != Basic }) {
			return nil, Problem("This key has characters that cannot be sent.")
		}
	}
	switch way {
	case Bearer:
		return []Header{{"Authorization", "Bearer " + strings.TrimPrefix(values[0], "Bearer ")}}, nil
	case Basic:
		if strings.Contains(values[0], ":") {
			return nil, Problem("A user name cannot contain a colon.")
		}
		return []Header{{"Authorization", "Basic " + base64.StdEncoding.EncodeToString([]byte(values[0]+":"+values[1]))}}, nil
	}
	if err := HeaderNames(names); err != nil {
		return nil, err
	}
	all := make([]Header, want)
	for i, name := range names {
		all[i] = Header{name, values[i]}
	}
	return all, nil
}

// Tool is what a service offers.
type Tool struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	About string `json:"about"`
	// Effect is what the service says: reads, changes, or unknown.
	Effect string          `json:"effect"`
	Schema json.RawMessage `json:"schema,omitempty"`
	// Problem says why the tool cannot be used.
	Problem string `json:"problem,omitempty"`
	On      bool   `json:"on"`
}

// Allowable reports whether an admin may turn it on. Pilot only reads at other services.
func (t Tool) Allowable() bool { return t.Problem == "" && t.Effect != "changes" }

// Same reports whether a tool is still what an admin allowed.
func (t Tool) Same(other Tool) bool {
	return t.Name == other.Name && t.Title == other.Title && t.About == other.About && t.Effect == other.Effect && bytes.Equal(compact(t.Schema), compact(other.Schema))
}

func compact(raw json.RawMessage) []byte {
	// Through a value, because the database orders the fields in its own way.
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return raw
	}
	out, _ := json.Marshal(value)
	return out
}

// Address checks what an admin typed.
func Address(typed string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(typed))
	if err != nil || len(typed) > 500 || u.Scheme != "https" && u.Scheme != "http" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return "", errors.New("Use a full address, such as https://mcp.example.com/mcp.")
	}
	return u.String(), nil
}

// Addresses of cloud machines that hand out credentials to anyone who asks.
var metadata = []netip.Addr{netip.MustParseAddr("100.100.100.200"), netip.MustParseAddr("fd00:ec2::254"), netip.MustParseAddr("192.0.0.192")}

// reachable allows the own network, because an admin chose the address. Without encryption it allows nothing else.
func reachable(encrypted bool) func(netip.AddrPort) bool {
	return func(target netip.AddrPort) bool {
		address := target.Addr().Unmap()
		if address.IsUnspecified() || address.IsMulticast() || address.IsLinkLocalUnicast() || slices.Contains(metadata, address) {
			return false
		}
		return encrypted || address.IsLoopback() || address.IsPrivate()
	}
}

func transport(allowed func(netip.AddrPort) bool) *http.Transport {
	dialer := &net.Dialer{Timeout: 5 * time.Second, ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
		// This runs after the name was looked up, so a name cannot point somewhere else in between.
		if target, err := netip.ParseAddrPort(address); err != nil || !allowed(target) {
			return errTarget
		}
		return nil
	}}
	return &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 30 * time.Second, IdleConnTimeout: 30 * time.Second, MaxIdleConnsPerHost: 2, ForceAttemptHTTP2: true}
}

var (
	plainRoute  = transport(reachable(false))
	sealedRoute = transport(reachable(true))
	publicRoute = transport(linkpreview.Public)
)

// route sends requests for the service itself to the address an admin chose. A service can name other addresses for its
// sign-in. Those must be public, unless the service is in the own network too.
type route struct {
	host    string
	headers []Header
	inside  bool
	// most is how long an answer may be. Zero is the usual limit.
	most    int64
	refused atomic.Bool
}

func (r *route) RoundTrip(req *http.Request) (*http.Response, error) {
	own := req.URL.Host == r.host
	if own && len(r.headers) > 0 {
		req = req.Clone(req.Context())
		for _, one := range r.headers {
			req.Header.Set(one.Name, one.Value)
		}
	}
	way := publicRoute
	switch {
	case req.URL.Scheme == "http" && (own || r.inside):
		way = plainRoute
	case req.URL.Scheme == "https" && (own || r.inside):
		way = sealedRoute
	case req.URL.Scheme != "https":
		return nil, errTarget
	}
	res, err := way.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if own && (res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden) {
		r.refused.Store(true)
	}
	res.Body = &limited{res.Body, max(maxBody, r.most)}
	return res, nil
}

// limited fails instead of ending quietly, so a cut answer is never taken for a whole one.
type limited struct {
	io.ReadCloser
	left int64
}

func (l *limited) Read(p []byte) (int, error) {
	n, err := l.ReadCloser.Read(p)
	if l.left -= int64(n); l.left < 0 {
		return 0, errors.New("the answer is too large")
	}
	return n, err
}

func (s Service) client(ctx context.Context) (*http.Client, *route) {
	u, _ := url.Parse(s.URL)
	r := &route{host: u.Host, headers: s.Headers}
	if found, err := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname()); err == nil {
		r.inside = !slices.ContainsFunc(found, func(a netip.Addr) bool { return linkpreview.Public(netip.AddrPortFrom(a, 443)) })
	}
	// A redirect could carry the key somewhere else.
	return &http.Client{Transport: r, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, r
}

// Session is an open connection to a service. It is used for one answer.
type Session struct {
	session *mcp.ClientSession
	route   *route
}

func (s Service) Open(ctx context.Context) (*Session, error) {
	client, way := s.client(ctx)
	// No capabilities: a service cannot ask kam or the person for anything.
	one := mcp.NewClient(&mcp.Implementation{Name: product.Name, Title: product.Name, Version: "1"}, &mcp.ClientOptions{Capabilities: &mcp.ClientCapabilities{}})
	session, err := one.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: s.URL, HTTPClient: client, MaxRetries: -1, DisableStandaloneSSE: true}, nil)
	if err != nil {
		return nil, way.explain(err)
	}
	return &Session{session, way}, nil
}

func (r *route) explain(err error) error {
	if r.refused.Load() {
		return ErrSignIn
	}
	return err
}

func (s *Session) Close() { _ = s.session.Close() }

// Tools asks what the service offers.
func (s *Session) Tools(ctx context.Context) ([]Tool, error) {
	tools := []Tool{}
	for one, err := range s.session.Tools(ctx, nil) {
		if err != nil {
			return nil, s.route.explain(err)
		}
		if len(tools) == maxTools {
			break
		}
		tool := Tool{Name: one.Name, Title: tidy(one.Title, 120), About: tidy(one.Description, maxAbout), Effect: "unknown"}
		if a := one.Annotations; a != nil {
			if tool.Title == "" {
				tool.Title = tidy(a.Title, 120)
			}
			switch {
			case a.ReadOnlyHint:
				tool.Effect = "reads"
			case a.DestructiveHint != nil:
				// It describes what changes look like, so it makes them.
				tool.Effect = "changes"
			}
		}
		if tool.Title == "" {
			tool.Title = tidy(one.Name, 120)
		}
		var err error
		if tool.Schema, err = schema(one.InputSchema); err != nil {
			tool.Problem = err.Error()
		}
		if one.Name == "" || len(one.Name) > 200 {
			continue
		}
		tools = append(tools, tool)
	}
	slices.SortStableFunc(tools, func(a, b Tool) int { return strings.Compare(a.Name, b.Name) })
	return slices.CompactFunc(tools, func(a, b Tool) bool { return a.Name == b.Name }), nil
}

var propertyName = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,64}$`)

// schema keeps what Claude accepts. One bad schema would make Claude refuse every question, so it is checked here.
func schema(from any) (json.RawMessage, error) {
	raw, err := json.Marshal(from)
	var whole map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &whole) != nil {
		return nil, errors.New("Its input is not described correctly.")
	}
	kept := map[string]json.RawMessage{"type": json.RawMessage(`"object"`)}
	for _, name := range []string{"properties", "required", "$defs", "definitions", "additionalProperties"} {
		if value, ok := whole[name]; ok && string(value) != "null" {
			kept[name] = value
		}
	}
	if raw, err = json.Marshal(kept); err != nil || len(raw) > maxSchema {
		return nil, errors.New("Its input is too complicated.")
	}
	var parsed jsonschema.Schema
	if json.Unmarshal(raw, &parsed) != nil {
		return nil, errors.New("Its input is not described correctly.")
	}
	if _, err := parsed.Resolve(nil); err != nil {
		return nil, errors.New("Its input is not described correctly.")
	}
	for name := range parsed.Properties {
		if !propertyName.MatchString(name) {
			return nil, errors.New("Claude does not accept the name of one of its fields.")
		}
	}
	return raw, nil
}

// tidy makes one line of words that someone else wrote.
func tidy(text string, limit int) string {
	text = strings.Join(strings.Fields(strings.ToValidUTF8(text, "")), " ")
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return text
}

// Call uses a tool. The second result says that the tool itself reported a failure.
func (s *Session) Call(ctx context.Context, name string, input json.RawMessage) (string, bool, error) {
	var arguments map[string]any
	if err := json.Unmarshal(input, &arguments); err != nil {
		return "", false, err
	}
	if arguments == nil {
		arguments = map[string]any{}
	}
	result, err := s.session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		return "", false, s.route.explain(err)
	}
	var parts []string
	for _, content := range result.Content {
		switch one := content.(type) {
		case *mcp.TextContent:
			parts = append(parts, one.Text)
		case *mcp.EmbeddedResource:
			if one.Resource != nil && one.Resource.Text != "" {
				parts = append(parts, one.Resource.URI+"\n"+one.Resource.Text)
			}
		case *mcp.ResourceLink:
			parts = append(parts, fmt.Sprintf("%s: %s", one.Name, one.URI))
		default:
			parts = append(parts, "[A picture or a recording, which can't be read here]")
		}
	}
	if len(parts) == 0 && result.StructuredContent != nil {
		if raw, err := json.Marshal(result.StructuredContent); err == nil {
			parts = append(parts, string(raw))
		}
	}
	if len(parts) == 0 {
		parts = []string{"The tool gave no text."}
	}
	return strings.ReplaceAll(strings.ToValidUTF8(strings.Join(parts, "\n\n"), ""), "\x00", ""), result.IsError, nil
}
