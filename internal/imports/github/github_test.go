package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/contracts/points/importer"
)

const testGitHubToken = "ghp_test0123456789abcdefABCDEF"

type fakeGitHub struct {
	t      *testing.T
	srv    *httptest.Server
	mu     sync.Mutex
	paths  []string
	answer func(w http.ResponseWriter, r *http.Request) bool
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.paths = append(f.paths, r.URL.RequestURI())
	f.mu.Unlock()
	if got := r.Header.Get("Authorization"); got != "Bearer "+testGitHubToken {
		f.t.Errorf("Authorization = %q", got)
	}
	if r.Header.Get("Accept") != "application/vnd.github+json" || r.Header.Get("X-GitHub-Api-Version") != "2022-11-28" {
		f.t.Errorf("headers = %v", r.Header)
	}
	if f.answer != nil && f.answer(w, r) {
		return
	}
	q := r.URL.Query()
	dir := "testdata"
	switch r.URL.Path {
	case "/repos/example-org/web-app/issues":
		if q.Get("per_page") != "100" {
			f.t.Errorf("per_page = %q", q.Get("per_page"))
		}
		if q.Get("page") == "2" {
			serveRecordedJSON(f.t, w, filepath.Join(dir, "issues_page2.json"))
			return
		}
		next := f.srv.URL + "/repos/example-org/web-app/issues?" + url.Values{
			"state": {q.Get("state")}, "per_page": {"100"}, "page": {"2"},
		}.Encode()
		w.Header().Set("Link", `<`+next+`>; rel="next", <`+next+`>; rel="last"`)
		serveRecordedJSON(f.t, w, filepath.Join(dir, "issues_page1.json"))
	case "/repos/example-org/web-app/issues/1/sub_issues":
		serveRecordedJSON(f.t, w, filepath.Join(dir, "sub_issues_1.json"))
	case "/repos/example-org/web-app/issues/comments":
		serveRecordedJSON(f.t, w, filepath.Join(dir, "comments.json"))
	default:
		f.t.Errorf("unexpected request %s", r.URL)
		w.WriteHeader(http.StatusNotFound)
		serveRecordedJSON(f.t, w, filepath.Join(dir, "not_found.json"))
	}
}

func newTestGitHub(t *testing.T, f *fakeGitHub, repo string, o importer.Options) importer.Source {
	t.Helper()
	f.t = t
	f.srv = httptest.NewServer(f)
	t.Cleanup(f.srv.Close)
	return NewGitHub(f.srv.URL+"/", testGitHubToken, repo, o)
}

func TestGitHubFetch(t *testing.T) {
	f := &fakeGitHub{}
	s := newTestGitHub(t, f, "example-org/web-app", importer.Options{})
	if s.Name() != "github" {
		t.Fatalf("Name = %q", s.Name())
	}
	var counts []int
	b, err := s.Fetch(context.Background(), func(n int) { counts = append(counts, n) })
	if err != nil {
		t.Fatal(err)
	}
	host := strings.TrimPrefix(f.srv.URL, "http://")
	if b.Site != host+"/example-org/web-app" || b.Label != "GitHub example-org/web-app" {
		t.Fatalf("Site, Label = %q, %q", b.Site, b.Label)
	}
	if len(counts) != 2 || counts[0] != 2 || counts[1] != 4 {
		t.Fatalf("found calls = %v", counts)
	}
	if !strings.Contains(f.paths[0], "state=all") {
		t.Fatalf("first request = %s", f.paths[0])
	}
	var keys []string
	byKey := map[string]importer.Item{}
	for _, it := range b.Items {
		keys = append(keys, it.Key)
		byKey[it.Key] = it
	}
	if strings.Join(keys, ",") != "#1,#3,#4,#5" {
		t.Fatalf("keys = %v (the pull request should be left out)", keys)
	}

	one := byKey["#1"]
	if one.URL != "https://github.com/example-org/web-app/issues/1" || one.Title != "Dark mode for the settings page" ||
		!strings.HasPrefix(one.Description, "Follow the system setting.") {
		t.Fatalf("#1 = %+v", one)
	}
	if one.Status != (importer.Status{Name: "Open", Kind: "unstarted"}) || one.Priority != "none" {
		t.Fatalf("#1 status, priority = %+v, %q", one.Status, one.Priority)
	}
	if strings.Join(one.Labels, ",") != "enhancement,ui" || one.Module != "v2.0" || one.DueDate != "" || one.Cycle != nil {
		t.Fatalf("#1 labels, module, due, cycle = %v, %q, %q, %v", one.Labels, one.Module, one.DueDate, one.Cycle)
	}
	if len(one.Assignees) != 2 || one.Assignees[1] != (importer.Person{Name: "octo-sam", Login: "octo-sam"}) {
		t.Fatalf("#1 assignees = %+v", one.Assignees)
	}
	if !one.CreatedAt.Equal(time.Date(2026, 10, 1, 9, 15, 0, 0, time.UTC)) {
		t.Fatalf("#1 created = %v", one.CreatedAt)
	}
	if len(one.Comments) != 2 {
		t.Fatalf("#1 comments = %+v", one.Comments)
	}
	c := one.Comments[0]
	if c.ID != "9000000001" || c.Author != (importer.Person{Name: "octo-sam", Login: "octo-sam"}) ||
		!c.At.Equal(time.Date(2026, 10, 2, 10, 0, 0, 0, time.UTC)) || c.Body != "The profile page needs it too." {
		t.Fatalf("#1 first comment = %+v", c)
	}

	if three := byKey["#3"]; three.Status != (importer.Status{Name: "Closed", Kind: "completed"}) || three.ParentKey != "#1" || len(three.Comments) != 1 {
		t.Fatalf("#3 = %+v", three)
	}
	if four := byKey["#4"]; four.Status != (importer.Status{Name: "Closed as not planned", Kind: "cancelled"}) || four.ParentKey != "" {
		t.Fatalf("#4 = %+v", four)
	}
	if five := byKey["#5"]; five.ParentKey != "#1" || five.Module != "v2.0" {
		t.Fatalf("#5 = %+v", five)
	}
	if len(b.Skipped) != 1 || b.Skipped[0].Key != "https://github.com/example-org/design-system/issues/9" ||
		!strings.Contains(b.Skipped[0].Reason, "#1") {
		t.Fatalf("skipped = %+v", b.Skipped)
	}
}

func TestGitHubOnlyOpenNoComments(t *testing.T) {
	f := &fakeGitHub{answer: func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/repos/example-org/web-app/issues" && r.URL.Query().Get("state") != "open" {
			t.Errorf("state = %q", r.URL.Query().Get("state"))
		}
		return false
	}}
	b, err := newTestGitHub(t, f, "example-org/web-app", importer.Options{OnlyOpen: true, NoComments: true}).Fetch(context.Background(), nil)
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
	if strings.Join(keys, ",") != "#1,#5" {
		t.Fatalf("keys = %v", keys)
	}
	for _, p := range f.paths {
		if strings.Contains(p, "/comments") {
			t.Fatalf("asked for comments with NoComments: %s", p)
		}
	}
}

func TestGitHubNoSubIssues(t *testing.T) {
	f := &fakeGitHub{answer: func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, "/sub_issues") {
			w.WriteHeader(http.StatusNotFound)
			serveRecordedJSON(t, w, filepath.Join("testdata", "not_found.json"))
			return true
		}
		return false
	}}
	b, err := newTestGitHub(t, f, "example-org/web-app", importer.Options{NoComments: true}).Fetch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range b.Items {
		if it.ParentKey != "" {
			t.Fatalf("%s has parent %s", it.Key, it.ParentKey)
		}
	}
}

func TestGitHubErrors(t *testing.T) {
	cases := []struct {
		name   string
		answer func(w http.ResponseWriter)
		want   string
	}{
		{"bad token", func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusUnauthorized)
			serveRecordedJSON(t, w, filepath.Join("testdata", "bad_credentials.json"))
		}, "GitHub refused the token. Check it and that it can read example-org/web-app."},
		{"no repository", func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusNotFound)
			serveRecordedJSON(t, w, filepath.Join("testdata", "not_found.json"))
		}, "GitHub has no repository example-org/web-app that this token can read."},
		{"rate limit", func(w http.ResponseWriter) {
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
		}, "GitHub asks to wait; try again in a few minutes."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeGitHub{answer: func(w http.ResponseWriter, _ *http.Request) bool { tc.answer(w); return true }}
			_, err := newTestGitHub(t, f, "example-org/web-app", importer.Options{}).Fetch(context.Background(), nil)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if strings.Contains(err.Error(), testGitHubToken) {
				t.Fatal("the error has the token in it")
			}
		})
	}
}

func TestGitHubBadRepo(t *testing.T) {
	for _, repo := range []string{"", "web-app", "a/b/c", "../x"} {
		_, err := NewGitHub("", testGitHubToken, repo, importer.Options{}).Fetch(context.Background(), nil)
		if err == nil || !strings.Contains(err.Error(), "owner/name") {
			t.Fatalf("%q: err = %v", repo, err)
		}
	}
}

func TestGitHubNextLinkStaysOnServer(t *testing.T) {
	g := NewGitHub("", testGitHubToken, "example-org/web-app", importer.Options{}).(*github)
	if got := g.nextPage(`<https://elsewhere.example/repos/x/y/issues?page=2>; rel="next"`); got != "" {
		t.Fatalf("followed a link to another server: %q", got)
	}
	want := "https://api.github.com/repositories/1/issues?page=2"
	if got := g.nextPage(`<https://api.github.com/repositories/1/issues?page=1>; rel="prev", <` + want + `>; rel="next"`); got != want {
		t.Fatalf("next = %q", got)
	}
}

func TestGitHubWithoutToken(t *testing.T) {
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/repos/example-org/public/issues":
			w.Write([]byte(`[{"number":1,"title":"Open to all","state":"open"}]`))
		case "/repos/example-org/public/issues/comments":
			w.Write([]byte(`[]`))
		case "/repos/example-org/busy/issues":
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	batch, err := NewGitHub(srv.URL, "", "example-org/public", importer.Options{}).Fetch(context.Background(), func(int) {})
	if err != nil || len(batch.Items) != 1 || strings.Join(auth, "") != "" {
		t.Fatal(err, batch.Items, auth)
	}
	_, err = NewGitHub(srv.URL, "", "example-org/private", importer.Options{}).Fetch(context.Background(), func(int) {})
	if err == nil || !strings.Contains(err.Error(), "no public repository") {
		t.Fatal(err)
	}
	_, err = NewGitHub(srv.URL, "", "example-org/busy", importer.Options{}).Fetch(context.Background(), func(int) {})
	if err == nil || !strings.Contains(err.Error(), "without a token") {
		t.Fatal(err)
	}
	if _, err := open(importer.Request{Repository: "example-org/public"}); err != nil {
		t.Fatal(err)
	}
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
