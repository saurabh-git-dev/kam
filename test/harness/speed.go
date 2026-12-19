//go:build e2e

package harness

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// SpeedPrefix starts the log line in which each suite gives what its requests cost. The summary reads it.
const SpeedPrefix = "e2e-speed: "

// Cost is what one request took: its database queries and their time, and the whole answer.
type Cost struct {
	Route   string        `json:"route"`
	Status  int           `json:"status"`
	Queries int64         `json:"queries"`
	InDB    time.Duration `json:"inDb"`
	Total   time.Duration `json:"total"`
}

type requestKey struct{}

// measured is one request on its way through kam.
type measured struct {
	queries atomic.Int64
	inDB    atomic.Int64
}

// speed keeps the cost of every request of one kam, by the request id that the harness sends.
type speed struct {
	mu    sync.Mutex
	costs map[string]Cost
	order []string
}

// tracer counts the queries made for a request. Queries outside a request, such as background jobs, are not counted.
type tracer struct{}

type queryStart struct{}

func (tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	if _, ok := ctx.Value(requestKey{}).(*measured); !ok {
		return ctx
	}
	return context.WithValue(ctx, queryStart{}, time.Now())
}

func (tracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
	one, ok := ctx.Value(requestKey{}).(*measured)
	started, timed := ctx.Value(queryStart{}).(time.Time)
	if !ok || !timed {
		return
	}
	one.queries.Add(1)
	one.inDB.Add(int64(time.Since(started)))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = 200
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// measure wraps kam so each request carries its counter, which the tracer finds in the context of every query.
func (s *speed) measure(handler http.Handler, route func(method, path string) string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		one := &measured{}
		started := time.Now()
		writer := &statusWriter{ResponseWriter: w}
		handler.ServeHTTP(writer, r.WithContext(context.WithValue(r.Context(), requestKey{}, one)))
		name := route(r.Method, r.URL.Path)
		if id == "" || name == "" {
			return
		}
		s.mu.Lock()
		s.costs[id] = Cost{Route: name, Status: writer.status, Queries: one.queries.Load(), InDB: time.Duration(one.inDB.Load()), Total: time.Since(started)}
		s.order = append(s.order, id)
		s.mu.Unlock()
	})
}

// cost waits for the request to be recorded: the answer can reach the client a moment before kam's handler returns.
func (s *speed) cost(id string) (Cost, bool) {
	deadline := time.Now().Add(2 * time.Second)
	for {
		s.mu.Lock()
		one, ok := s.costs[id]
		s.mu.Unlock()
		if ok || time.Now().After(deadline) {
			return one, ok
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// report logs every cost in one line for the summary.
func (s *speed) report(t *testing.T) {
	s.mu.Lock()
	costs := make([]Cost, 0, len(s.order))
	for _, id := range s.order {
		costs = append(costs, s.costs[id])
	}
	s.mu.Unlock()
	sort.SliceStable(costs, func(i, j int) bool { return costs[i].Route < costs[j].Route })
	line, _ := json.Marshal(costs)
	t.Log(SpeedPrefix + string(line))
}

func newRequestID() string {
	raw := make([]byte, 15)
	_, _ = rand.Read(raw)
	return "e2e" + strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw))
}

// Queries is how many database queries kam made for this answer. It is how a suite finds N+1: the count must not
// grow with the length of a list.
func (r *Response) Queries() int64 {
	r.t.Helper()
	if r.env == nil || r.id == "" {
		r.t.Fatalf("%s: no cost recorded", r.what)
	}
	one, ok := r.env.speed.cost(r.id)
	if !ok {
		r.t.Fatalf("%s: no cost recorded for request %s", r.what, r.id)
	}
	return one.Queries
}
