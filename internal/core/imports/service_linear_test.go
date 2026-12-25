package imports

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/contracts/importer"
)

const testLinearKey = "lin_api_test_0123456789abcdef"

type fakeLinear struct {
	t      *testing.T
	mu     sync.Mutex
	auths  []string
	bodies []string
	answer func(w http.ResponseWriter, query string) bool
}

func (f *fakeLinear) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.auths = append(f.auths, r.Header.Get("Authorization"))
	f.bodies = append(f.bodies, req.Query)
	f.mu.Unlock()
	if f.answer != nil && f.answer(w, req.Query) {
		return
	}
	file := ""
	switch {
	case strings.Contains(req.Query, "teams("):
		if req.Variables["key"] == "ENG" {
			file = "teams.json"
		} else {
			file = "teams_empty.json"
		}
	case strings.Contains(req.Query, "issue(id"):
		if req.Variables["after"] != "comments-cursor-1" || req.Variables["issue"] != "a1000000-0000-4000-8000-000000000001" {
			f.t.Errorf("unexpected comments request %v", req.Variables)
		}
		file = "comments_page2.json"
	case strings.Contains(req.Query, "issues("):
		if req.Variables["team"] != "5b1c9e3a-2f4d-4c8e-9a7b-1d2e3f4a5b6c" {
			f.t.Errorf("issues asked for team %v", req.Variables["team"])
		}
		switch req.Variables["after"] {
		case nil:
			file = "issues_page1.json"
		case "issues-cursor-1":
			file = "issues_page2.json"
		default:
			f.t.Errorf("unexpected cursor %v", req.Variables["after"])
		}
	}
	serveRecordedJSON(f.t, w, filepath.Join("testdata", "linear", file))
}

func serveRecordedJSON(t *testing.T, w http.ResponseWriter, name string) {
	b, err := os.ReadFile(name)
	if err != nil {
		t.Errorf("read %s: %v", name, err)
		http.Error(w, "missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(b)
}

func newTestLinear(t *testing.T, f *fakeLinear, team string, o importer.Options) importer.Source {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	s := NewLinear(testLinearKey, team, o)
	s.(*linear).api = srv.URL
	return s
}

func TestLinearFetch(t *testing.T) {
	f := &fakeLinear{t: t}
	s := newTestLinear(t, f, "ENG", importer.Options{})
	if s.Name() != "linear" {
		t.Fatalf("Name = %q", s.Name())
	}
	var counts []int
	b, err := s.Fetch(context.Background(), func(n int) { counts = append(counts, n) })
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range f.auths {
		if a != testLinearKey {
			t.Fatalf("Authorization = %q, want the bare key", a)
		}
	}
	if b.Site != "linear:5b1c9e3a-2f4d-4c8e-9a7b-1d2e3f4a5b6c" || b.Label != "Linear ENG" {
		t.Fatalf("Site, Label = %q, %q", b.Site, b.Label)
	}
	if len(counts) != 2 || counts[0] != 2 || counts[1] != 5 {
		t.Fatalf("found calls = %v", counts)
	}
	if len(b.Items) != 5 {
		t.Fatalf("got %d items", len(b.Items))
	}
	byKey := map[string]importer.Item{}
	for _, it := range b.Items {
		byKey[it.Key] = it
	}

	one := byKey["ENG-1"]
	if one.Priority != "urgent" || one.Status != (importer.Status{Name: "In Progress", Kind: "started"}) {
		t.Fatalf("ENG-1 priority, status = %q, %+v", one.Priority, one.Status)
	}
	if one.URL != "https://linear.app/example/issue/ENG-1/sign-in-fails-on-slow-networks" || !strings.Contains(one.Description, "**5 seconds**") {
		t.Fatalf("ENG-1 url, description = %q, %q", one.URL, one.Description)
	}
	if strings.Join(one.Labels, ",") != "Bug,Backend" {
		t.Fatalf("ENG-1 labels = %v", one.Labels)
	}
	if len(one.Assignees) != 1 || one.Assignees[0] != (importer.Person{Name: "Alex Rivera", Email: "alex@example.com"}) {
		t.Fatalf("ENG-1 assignees = %+v", one.Assignees)
	}
	if one.DueDate != "2026-11-20" || one.Module != "Website" {
		t.Fatalf("ENG-1 due, module = %q, %q", one.DueDate, one.Module)
	}
	if one.Cycle == nil || *one.Cycle != (importer.Plan{Name: "Cycle 4", StartsOn: "2026-11-02", EndsOn: "2026-11-16"}) {
		t.Fatalf("ENG-1 cycle = %+v", one.Cycle)
	}
	if !one.CreatedAt.Equal(time.Date(2026, 10, 1, 9, 15, 0, 0, time.UTC)) {
		t.Fatalf("ENG-1 created = %v", one.CreatedAt)
	}
	if len(one.Comments) != 2 {
		t.Fatalf("ENG-1 comments = %+v", one.Comments)
	}
	c := one.Comments[1]
	if c.ID != "c-2" || c.Author != (importer.Person{Name: "Alex Rivera", Email: "alex@example.com"}) ||
		!c.At.Equal(time.Date(2026, 10, 4, 16, 30, 0, 0, time.UTC)) || !strings.HasPrefix(c.Body, "Fixed by") {
		t.Fatalf("second comment = %+v", c)
	}

	two := byKey["ENG-2"]
	if two.ParentKey != "ENG-1" || two.Priority != "none" || two.Status.Kind != "backlog" || two.Cycle != nil {
		t.Fatalf("ENG-2 = %+v", two)
	}
	three := byKey["ENG-3"]
	if three.Priority != "medium" || three.Status.Kind != "completed" ||
		*three.Cycle != (importer.Plan{Name: "Sprint Alpha", StartsOn: "2026-10-19", EndsOn: "2026-11-02"}) {
		t.Fatalf("ENG-3 = %+v", three)
	}
	if four := byKey["ENG-4"]; four.Priority != "low" || four.Status.Kind != "cancelled" {
		t.Fatalf("ENG-4 = %+v", four)
	}
	if five := byKey["ENG-5"]; five.Priority != "high" || five.Status.Kind != "unstarted" {
		t.Fatalf("ENG-5 = %+v", five)
	}
}

func TestLinearOnlyOpenNoComments(t *testing.T) {
	f := &fakeLinear{t: t}
	s := newTestLinear(t, f, "ENG", importer.Options{OnlyOpen: true, NoComments: true})
	b, err := s.Fetch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, it := range b.Items {
		keys = append(keys, it.Key)
		if len(it.Comments) != 0 {
			t.Fatalf("%s has comments", it.Key)
		}
	}
	if strings.Join(keys, ",") != "ENG-1,ENG-2,ENG-5" {
		t.Fatalf("keys = %v", keys)
	}
	for _, q := range f.bodies {
		if strings.Contains(q, "comments") {
			t.Fatalf("asked for comments with NoComments: %s", q)
		}
	}
}

func TestLinearUnknownTeam(t *testing.T) {
	s := newTestLinear(t, &fakeLinear{t: t}, "OPS", importer.Options{})
	_, err := s.Fetch(context.Background(), nil)
	if err == nil || err.Error() != "Linear has no team with the key OPS that this API key can read." {
		t.Fatalf("err = %v", err)
	}
}

func TestLinearErrors(t *testing.T) {
	cases := []struct {
		name   string
		answer func(w http.ResponseWriter)
		want   string
	}{
		{"graphql auth", func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusBadRequest)
			b, _ := os.ReadFile(filepath.Join("testdata", "linear", "auth_error.json"))
			_, _ = w.Write(b)
		}, "Linear refused the API key. Check it and that it can read team ENG."},
		{"http 401", func(w http.ResponseWriter) {
			http.Error(w, "unauthorized "+testLinearKey, http.StatusUnauthorized)
		}, "Linear refused the API key. Check it and that it can read team ENG."},
		{"rate limited", func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusBadRequest)
			b, _ := os.ReadFile(filepath.Join("testdata", "linear", "ratelimited.json"))
			_, _ = w.Write(b)
		}, "Linear asks to wait; try again in a few minutes."},
		{"http 429", func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusTooManyRequests)
		}, "Linear asks to wait; try again in a few minutes."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeLinear{t: t, answer: func(w http.ResponseWriter, _ string) bool { tc.answer(w); return true }}
			_, err := newTestLinear(t, f, "ENG", importer.Options{}).Fetch(context.Background(), nil)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if strings.Contains(err.Error(), testLinearKey) {
				t.Fatal("the error has the key in it")
			}
		})
	}
}

func TestLinearCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := newTestLinear(t, &fakeLinear{t: t}, "ENG", importer.Options{}).Fetch(ctx, nil)
	if err == nil {
		t.Fatal("no error after the context ended")
	}
}
