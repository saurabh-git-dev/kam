package imports

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	jiraTestEmail = "bot@example.com"
	jiraTestToken = "secret-token-123"
)

// fakeJira answers like Jira Cloud from the files in testdata/jira and remembers what it was asked.
type fakeJira struct {
	t        *testing.T
	fields   string // file served for /rest/api/3/field
	mu       sync.Mutex
	searches []string // the jql of each search
	fieldSet []string // the fields of each search
	comments []string // the query of each comment page
}

func (f *fakeJira) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, pass, ok := r.BasicAuth()
	if !ok || user != jiraTestEmail || pass != jiraTestToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	file := ""
	switch {
	case r.URL.Path == "/rest/api/3/field":
		file = f.fields
	case r.URL.Path == "/rest/api/3/search/jql":
		q := r.URL.Query()
		f.searches = append(f.searches, q.Get("jql"))
		f.fieldSet = append(f.fieldSet, q.Get("fields"))
		if q.Get("maxResults") != "100" {
			f.t.Errorf("maxResults = %q", q.Get("maxResults"))
		}
		switch q.Get("nextPageToken") {
		case "":
			file = "search_page1.json"
		case "page-2-token":
			file = "search_page2.json"
		default:
			f.t.Errorf("unexpected nextPageToken %q", q.Get("nextPageToken"))
		}
	case r.URL.Path == "/rest/api/3/issue/PROJ-1/comment":
		f.comments = append(f.comments, r.URL.RawQuery)
		file = "comments_PROJ-1.json"
	}
	if file == "" {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(filepath.Join("testdata", "jira", file))
	if err != nil {
		f.t.Fatal(err)
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}

func newFakeJira(t *testing.T, fields string) (*fakeJira, *httptest.Server) {
	t.Helper()
	f := &fakeJira{t: t, fields: fields}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv
}

func testJira(srv *httptest.Server, token string, o Options) *jira {
	o.HTTP = srv.Client()
	j := NewJira("acme.atlassian.net", jiraTestEmail, token, "proj", o).(*jira)
	j.base = srv.URL
	return j
}

func fetchJira(t *testing.T, j *jira) (Batch, []int) {
	t.Helper()
	var counts []int
	b, err := j.Fetch(context.Background(), func(n int) { counts = append(counts, n) })
	if err != nil {
		t.Fatal(err)
	}
	return b, counts
}

func jiraItem(t *testing.T, b Batch, key string) Item {
	t.Helper()
	for _, it := range b.Items {
		if it.Key == key {
			return it
		}
	}
	t.Fatalf("no item %s", key)
	return Item{}
}

func TestJiraFetch(t *testing.T) {
	f, srv := newFakeJira(t, "fields.json")
	j := testJira(srv, jiraTestToken, Options{})
	b, counts := fetchJira(t, j)

	if j.Name() != "jira" {
		t.Errorf("Name = %q", j.Name())
	}
	if want := strings.TrimPrefix(srv.URL, "http://"); b.Site != want {
		t.Errorf("Site = %q, want %q", b.Site, want)
	}
	if b.Label != "Jira PROJ" {
		t.Errorf("Label = %q", b.Label)
	}
	if len(b.Items) != 4 {
		t.Fatalf("got %d items", len(b.Items))
	}
	if fmt.Sprint(counts) != "[2 4]" {
		t.Errorf("found called with %v", counts)
	}
	if len(f.searches) != 2 {
		t.Fatalf("searched %d times", len(f.searches))
	}
	if want := `project="PROJ" ORDER BY created ASC`; f.searches[0] != want {
		t.Errorf("jql = %q, want %q", f.searches[0], want)
	}
	if !strings.HasSuffix(f.fieldSet[0], ",customfield_10020") || !strings.Contains(f.fieldSet[0], "comment") {
		t.Errorf("fields = %q", f.fieldSet[0])
	}

	one := jiraItem(t, b, "PROJ-1")
	if one.URL != srv.URL+"/browse/PROJ-1" || one.Title != "Build the login page" {
		t.Errorf("PROJ-1 = %q %q", one.URL, one.Title)
	}
	if want := "The page needs **two** fields:\n\n- email\n- password"; one.Description != want {
		t.Errorf("description = %q, want %q", one.Description, want)
	}
	if one.Status != (Status{Name: "In Progress", Kind: "started"}) || one.Priority != "high" {
		t.Errorf("status %+v priority %q", one.Status, one.Priority)
	}
	if strings.Join(one.Labels, ",") != "backend,api" {
		t.Errorf("labels = %v", one.Labels)
	}
	if len(one.Assignees) != 1 || one.Assignees[0] != (Person{Name: "Jane Doe"}) {
		t.Errorf("assignees = %+v", one.Assignees)
	}
	if one.DueDate != "2024-03-01" || one.Module != "v1.2" {
		t.Errorf("due %q module %q", one.DueDate, one.Module)
	}
	if one.Cycle == nil || *one.Cycle != (Plan{Name: "Sprint 2", StartsOn: "2024-01-15", EndsOn: "2024-01-28"}) {
		t.Errorf("cycle = %+v", one.Cycle)
	}
	if !one.CreatedAt.Equal(time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)) {
		t.Errorf("created = %v", one.CreatedAt)
	}
	if len(one.Comments) != 3 {
		t.Fatalf("PROJ-1 has %d comments", len(one.Comments))
	}
	if len(f.comments) != 1 || !strings.Contains(f.comments[0], "startAt=2") {
		t.Errorf("comment pages = %v", f.comments)
	}
	c0, c1, c2 := one.Comments[0], one.Comments[1], one.Comments[2]
	if c0.ID != "100" || c0.Author != (Person{Name: "Jane Doe", Email: "jane@example.com"}) || c0.Body != "Started on this." ||
		!c0.At.Equal(time.Date(2024, 1, 16, 8, 0, 0, 0, time.UTC)) {
		t.Errorf("comment 0 = %+v", c0)
	}
	if c1.Body != "@Jane Doe looks good" || c1.Author.Name != "Sam Lee" || c1.Author.Email != "" {
		t.Errorf("comment 1 = %+v", c1)
	}
	if c2.ID != "102" || c2.Body != "Done, see [https://example.com/pr/7](https://example.com/pr/7)" {
		t.Errorf("comment 2 = %+v", c2)
	}

	two := jiraItem(t, b, "PROJ-2")
	if two.ParentKey != "PROJ-1" || two.Description != "" || two.Cycle != nil || len(two.Assignees) != 0 {
		t.Errorf("PROJ-2 = %+v", two)
	}
	if two.Status.Kind != "cancelled" || two.Priority != "low" || two.Open() {
		t.Errorf("PROJ-2 status %+v priority %q", two.Status, two.Priority)
	}

	three := jiraItem(t, b, "PROJ-3")
	if three.Status.Kind != "completed" || three.Priority != "urgent" {
		t.Errorf("PROJ-3 status %+v priority %q", three.Status, three.Priority)
	}
	if three.Cycle == nil || *three.Cycle != (Plan{Name: "Sprint 3", StartsOn: "2024-02-01", EndsOn: "2024-02-14"}) {
		t.Errorf("PROJ-3 cycle = %+v", three.Cycle)
	}

	four := jiraItem(t, b, "PROJ-4")
	if four.Status.Kind != "unstarted" || four.Priority != "medium" || !four.Open() {
		t.Errorf("PROJ-4 status %+v priority %q", four.Status, four.Priority)
	}
	if four.Cycle == nil || *four.Cycle != (Plan{Name: "Later"}) {
		t.Errorf("PROJ-4 cycle = %+v", four.Cycle)
	}
}

func TestJiraWithoutSprintField(t *testing.T) {
	f, srv := newFakeJira(t, "fields_nosprint.json")
	b, _ := fetchJira(t, testJira(srv, jiraTestToken, Options{}))
	if strings.Contains(f.fieldSet[0], "customfield") {
		t.Errorf("fields = %q", f.fieldSet[0])
	}
	for _, it := range b.Items {
		if it.Cycle != nil {
			t.Errorf("%s has cycle %+v", it.Key, it.Cycle)
		}
	}
}

func TestJiraOnlyOpen(t *testing.T) {
	f, srv := newFakeJira(t, "fields.json")
	fetchJira(t, testJira(srv, jiraTestToken, Options{OnlyOpen: true}))
	if want := `project="PROJ" AND statusCategory != Done ORDER BY created ASC`; f.searches[0] != want {
		t.Errorf("jql = %q, want %q", f.searches[0], want)
	}
}

func TestJiraNoComments(t *testing.T) {
	f, srv := newFakeJira(t, "fields.json")
	b, _ := fetchJira(t, testJira(srv, jiraTestToken, Options{NoComments: true}))
	for _, it := range b.Items {
		if len(it.Comments) != 0 {
			t.Errorf("%s has %d comments", it.Key, len(it.Comments))
		}
	}
	if len(f.comments) != 0 {
		t.Errorf("read comment pages %v", f.comments)
	}
}

func TestJiraErrors(t *testing.T) {
	cases := []struct {
		name   string
		token  string
		status int
		want   string
	}{
		{"wrong token", "wrong-token-456", 0, "Jira refused the email and API token. Check them and that they can browse project PROJ."},
		{"unknown project", jiraTestToken, http.StatusBadRequest, "Jira has no project PROJ that this account can browse."},
		{"rate limit", jiraTestToken, http.StatusTooManyRequests, "Jira asks to wait; try again in a few minutes."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, srv := newFakeJira(t, "fields.json")
			j := testJira(srv, c.token, Options{})
			if c.status != 0 {
				// The field list answers, so the error comes from the search.
				j.o.HTTP = &http.Client{Transport: statusAfterFields{status: c.status, next: srv.Client().Transport}}
			}
			_, err := j.Fetch(context.Background(), nil)
			if err == nil {
				t.Fatal("no error")
			}
			if err.Error() != c.want {
				t.Errorf("error = %q, want %q", err, c.want)
			}
			if strings.Contains(err.Error(), c.token) {
				t.Errorf("error shows the token: %q", err)
			}
		})
	}
}

// statusAfterFields lets the field list through and answers every other call with status.
type statusAfterFields struct {
	status int
	next   http.RoundTripper
}

func (s statusAfterFields) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path == "/rest/api/3/field" {
		return s.next.RoundTrip(r)
	}
	rec := httptest.NewRecorder()
	rec.WriteHeader(s.status)
	return rec.Result(), nil
}

func TestJiraCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, srv := newFakeJira(t, "fields.json")
	if _, err := testJira(srv, jiraTestToken, Options{}).Fetch(ctx, nil); err == nil {
		t.Fatal("no error on a cancelled context")
	}
}

func TestJiraBase(t *testing.T) {
	cases := map[string]string{
		"acme.atlassian.net":                                "https://acme.atlassian.net",
		" https://Acme.atlassian.net/ ":                     "https://acme.atlassian.net",
		"http://acme.atlassian.net":                         "https://acme.atlassian.net",
		"https://acme.atlassian.net/jira/software/projects": "https://acme.atlassian.net",
	}
	for in, want := range cases {
		if got := jiraBase(in); got != want {
			t.Errorf("jiraBase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJiraStatusAndPriority(t *testing.T) {
	statuses := []struct{ category, name, want string }{
		{"new", "To Do", "unstarted"},
		{"indeterminate", "In Review", "started"},
		{"done", "Done", "completed"},
		{"done", "Won't Do", "cancelled"},
		{"done", "Won’t Fix", "cancelled"},
		{"done", "Cancelled", "cancelled"},
		{"done", "Canceled", "cancelled"},
		{"done", "Declined", "cancelled"},
		{"done", "Duplicate", "cancelled"},
		{"undefined", "Odd", ""},
	}
	for _, s := range statuses {
		if got := jiraStatusKind(s.category, s.name); got != s.want {
			t.Errorf("jiraStatusKind(%q, %q) = %q, want %q", s.category, s.name, got, s.want)
		}
	}
	priorities := map[string]string{
		"Highest": "urgent", "Blocker": "urgent", "Critical": "urgent", "High": "high", "Medium": "medium",
		"Low": "low", "Lowest": "low", "Minor": "low", "Trivial": "low", "P9": "none", "": "none",
	}
	for name, want := range priorities {
		if got := jiraPriority(name); got != want {
			t.Errorf("jiraPriority(%q) = %q, want %q", name, got, want)
		}
	}
}
