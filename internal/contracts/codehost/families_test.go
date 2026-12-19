package codehost_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"kam/internal/contracts/codehost"
	"kam/internal/integrations/all"
)

// gitHub is the kind the GitHub provider registers.
const gitHub = "github"

func init() { all.MustRegister() }

// Each kind of host gives the same things in its own way.
func TestCode(t *testing.T) {
	raw := codehost.Packed(t, "shop/pay.go", "package pay")
	const commit = "0123456789abcdef0123456789abcdef01234567"
	for kind, test := range map[string]struct {
		answers map[string]string
		archive string
		page    string
	}{
		codehost.Gitea: {map[string]string{
			"/api/v1/repositories/7":                   `{"id":7,"full_name":"team/shop","default_branch":"main/v2","private":false,"internal":true}`,
			"/api/v1/repos/team/shop/branches/main/v2": `{"commit":{"id":"` + commit + `"}}`,
			"/api/v1/repos/team/shop/commits":          `[{"sha":"abc","commit":{"message":"Fix it","author":{"name":"Nora","date":"2026-12-01T00:00:00Z"}}}]`,
			"/api/v1/repositories/8":                   `{"id":8,"full_name":"team/new","default_branch":"main","empty":true}`,
		}, "/api/v1/repos/team/shop/archive/" + commit + ".tar.gz", "/team/shop/src/commit/" + commit + "/a%20b/pay.go#L3"},
		codehost.GitLab: {map[string]string{
			"/api/v4/projects/7":                             `{"id":7,"path_with_namespace":"team/shop","default_branch":"main/v2","visibility":"internal"}`,
			"/api/v4/projects/7/repository/branches/main/v2": `{"commit":{"id":"` + commit + `"}}`,
			"/api/v4/projects/7/repository/commits":          `[{"id":"abc","message":"Fix it","author_name":"Nora","created_at":"2026-12-01T00:00:00Z"}]`,
			"/api/v4/projects/8":                             `{"id":8,"path_with_namespace":"team/new","default_branch":null,"visibility":"public"}`,
		}, "/api/v4/projects/7/repository/archive.tar.gz", "/team/shop/-/blob/" + commit + "/a%20b/pay.go#L3"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" && r.Header.Get("PRIVATE-TOKEN") == "" {
				w.WriteHeader(401)
			} else if r.URL.Path == test.archive {
				_, _ = w.Write(raw)
			} else if answer := test.answers[r.URL.Path]; answer != "" {
				fmt.Fprint(w, answer)
			} else {
				w.WriteHeader(404)
			}
		}))
		code, err := codehost.OpenCode(kind, server.URL, "token")
		if err != nil {
			t.Fatal(err)
		}
		source, err := code.Source(t.Context(), 7)
		if err != nil || source != (codehost.Source{7, "team/shop", "main/v2", commit, false}) {
			t.Fatalf("%s: %+v %v", kind, source, err)
		}
		if empty, err := code.Source(t.Context(), 8); !errors.Is(err, codehost.ErrEmpty) || empty.Path != "team/new" || !empty.Open {
			t.Errorf("%s: %+v %v", kind, empty, err)
		}
		if _, err := code.Source(t.Context(), 9); !errors.Is(err, codehost.ErrHidden) {
			t.Errorf("%s: %v", kind, err)
		}
		body, err := code.Archive(t.Context(), source)
		if err != nil {
			t.Fatal(kind, err)
		}
		got, err := io.ReadAll(body)
		body.Close()
		if err != nil || !bytes.Equal(got, raw) {
			t.Errorf("%s: the code did not arrive: %v", kind, err)
		}
		if past, err := code.History(t.Context(), source, "pay.go"); err != nil || len(past) != 1 || past[0].Who != "Nora" || past[0].At.IsZero() {
			t.Errorf("%s: %+v %v", kind, past, err)
		}
		if page := code.FileURL(source, "a b/pay.go", 3); page != server.URL+test.page {
			t.Errorf("%s: %s", kind, page)
		}
		server.Close()
	}
}

// Each host has its own addresses for lines of a file, an issue and a pull request.
func TestReadLink(t *testing.T) {
	for _, test := range []struct {
		kind, address, typed string
		want                 codehost.Link
		ok                   bool
	}{
		{gitHub, "https://github.com", "https://github.com/team/shop/blob/" + codehost.SomeCommit + "/src/core/call.ts#L76-L100",
			codehost.Link{Path: "team/shop", Kind: codehost.Lines, Commit: codehost.SomeCommit, File: "src/core/call.ts", First: 76, Last: 100}, true},
		{gitHub, "https://github.com", "https://github.com/team/shop/blob/" + codehost.SomeCommit + "/a%20b.go?plain=1#L5",
			codehost.Link{Path: "team/shop", Kind: codehost.Lines, Commit: codehost.SomeCommit, File: "a b.go", First: 5, Last: 5}, true},
		{gitHub, "https://github.com", "https://github.com/team/shop/pull/12/files", codehost.Link{Path: "team/shop", Kind: codehost.PullRequest, Number: 12}, true},
		{gitHub, "https://github.com", "https://github.com/team/shop/issues/3", codehost.Link{Path: "team/shop", Kind: codehost.Issue, Number: 3}, true},
		// A branch moves, a file without lines shows nothing, and only github.com is GitHub.
		{gitHub, "https://github.com", "https://github.com/team/shop/blob/main/src/call.ts#L3", codehost.Link{}, false},
		{gitHub, "https://github.com", "https://github.com/team/shop/blob/" + codehost.SomeCommit + "/src/call.ts", codehost.Link{}, false},
		{gitHub, "https://github.com", "https://github.example.com/team/shop/issues/3", codehost.Link{}, false},
		{gitHub, "https://github.com", "https://github.com/team/shop/blob/" + codehost.SomeCommit + "/../secret#L1", codehost.Link{}, false},
		// A GitHub Enterprise server reads its own links, and github.com's are not its own.
		{gitHub, "https://github.example.com", "https://github.example.com/team/shop/pull/12", codehost.Link{Path: "team/shop", Kind: codehost.PullRequest, Number: 12}, true},
		{gitHub, "https://github.example.com", "https://github.example.com/team/shop/blob/" + codehost.SomeCommit + "/a.go#L2", codehost.Link{Path: "team/shop", Kind: codehost.Lines, Commit: codehost.SomeCommit, File: "a.go", First: 2, Last: 2}, true},
		{gitHub, "https://github.example.com", "https://github.com/team/shop/issues/3", codehost.Link{}, false},
		{codehost.GitLab, "https://git.example.com", "https://git.example.com/group/sub/app/-/blob/" + codehost.SomeCommit + "/main.go#L9-12",
			codehost.Link{Path: "group/sub/app", Kind: codehost.Lines, Commit: codehost.SomeCommit, File: "main.go", First: 9, Last: 12}, true},
		{codehost.GitLab, "https://git.example.com", "https://git.example.com/group/app/-/merge_requests/4", codehost.Link{Path: "group/app", Kind: codehost.PullRequest, Number: 4}, true},
		{codehost.GitLab, "https://git.example.com", "https://other.example.com/group/app/-/issues/4", codehost.Link{}, false},
		{codehost.Forgejo, "https://code.example.com", "https://code.example.com/team/shop/src/commit/" + codehost.SomeCommit + "/pay.go#L20-L10",
			codehost.Link{Path: "team/shop", Kind: codehost.Lines, Commit: codehost.SomeCommit, File: "pay.go", First: 10, Last: 20}, true},
		{codehost.Gitea, "https://code.example.com", "https://code.example.com/team/shop/pulls/8", codehost.Link{Path: "team/shop", Kind: codehost.PullRequest, Number: 8}, true},
		{codehost.Gitea, "https://code.example.com", "https://code.example.com/team/shop/src/branch/main/pay.go#L2", codehost.Link{}, false},
	} {
		got, ok := codehost.ReadLink(test.kind, test.address, test.typed)
		if ok != test.ok || got != test.want {
			t.Errorf("%s %s: %+v %v", test.kind, test.typed, got, ok)
		}
	}
}

// Every host reads a file at a commit and a pull request's card, with the person's own token.
func TestPreviewReads(t *testing.T) {
	file := "package pay\n\nfunc Pay() {}\n"
	for kind, answers := range map[string]map[string]string{
		codehost.Gitea: {
			"/api/v1/repos/team/shop/raw/src/pay.go": file,
			"/api/v1/repos/team/shop/pulls/8":        `{"number":8,"title":"Pay faster","state":"closed","merged":true,"user":{"login":"lee"}}`,
			"/api/v1/repos/team/shop/raw/logo.png":   "\x89PNG\x00",
		},
		codehost.GitLab: {
			"/api/v4/projects/team%2Fshop/repository/files/src%2Fpay.go/raw": file,
			"/api/v4/projects/team%2Fshop/merge_requests/8":                  `{"iid":8,"title":"Pay faster","state":"merged","author":{"username":"lee"}}`,
			"/api/v4/projects/team%2Fshop/repository/files/logo.png/raw":     "\x89PNG\x00",
		},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" && r.Header.Get("PRIVATE-TOKEN") == "" {
				w.WriteHeader(401)
			} else if answer := answers[r.URL.EscapedPath()]; answer != "" && (!strings.Contains(r.URL.Path, "/raw") || r.URL.Query().Get("ref") == codehost.SomeCommit) {
				fmt.Fprint(w, answer)
			} else {
				w.WriteHeader(404)
			}
		}))
		code, err := codehost.OpenCode(kind, server.URL, "token")
		if err != nil {
			t.Fatal(err)
		}
		if got, err := code.File(t.Context(), "team/shop", codehost.SomeCommit, "src/pay.go"); err != nil || got != file {
			t.Errorf("%s: %q %v", kind, got, err)
		}
		if _, err := code.File(t.Context(), "team/shop", codehost.SomeCommit, "logo.png"); !errors.Is(err, codehost.ErrNotText) {
			t.Errorf("%s: %v", kind, err)
		}
		if _, err := code.File(t.Context(), "team/secret", codehost.SomeCommit, "src/pay.go"); !errors.Is(err, codehost.ErrHidden) {
			t.Errorf("%s: %v", kind, err)
		}
		if got, err := code.Summary(t.Context(), "team/shop", codehost.PullRequest, 8); err != nil || got != (codehost.Summary{codehost.PullRequest, "Pay faster", "lee", "merged"}) {
			t.Errorf("%s: %+v %v", kind, got, err)
		}
		server.Close()
	}
}

// fake answers with recorded bodies by path. A path it does not know is refused, as a host does without the right.
func fake(t *testing.T, answers map[string]string) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if answer := answers[r.URL.Path]; answer != "" {
			fmt.Fprint(w, answer)
		} else {
			w.WriteHeader(403)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestGiteaProgress(t *testing.T) {
	for _, test := range []struct {
		reviews, status string
		want            codehost.Progress
	}{
		// The last word of each reviewer counts, and asking for changes outweighs an approval.
		{`[{"user":{"login":"lee"},"state":"REQUEST_CHANGES"},{"user":{"login":"lee"},"state":"APPROVED"},{"user":{"login":"sam"},"state":"COMMENT"}]`,
			`{"state":"pending","total_count":2}`, codehost.Progress{codehost.Approved, codehost.ChecksRunning}},
		{`[{"user":{"login":"lee"},"state":"APPROVED"},{"user":{"login":"sam"},"state":"REQUEST_CHANGES"}]`,
			`{"state":"failure","total_count":1}`, codehost.Progress{codehost.ChangesRequested, codehost.ChecksFailed}},
		// A dismissed review and one asked for again do not count. No statuses means no checks.
		{`[{"user":{"login":"lee"},"state":"APPROVED","dismissed":true},{"user":{"login":"sam"},"state":"APPROVED"},{"user":{"login":"sam"},"state":"REQUEST_REVIEW"}]`,
			`{"state":"","total_count":0}`, codehost.Progress{codehost.ReviewPending, ""}},
		// Without the right to read statuses, the review is still shown.
		{`[]`, ``, codehost.Progress{codehost.ReviewPending, ""}},
		{`[{"user":{"login":"lee"},"state":"APPROVED"}]`, `{"state":"success","total_count":3}`, codehost.Progress{codehost.Approved, codehost.ChecksPassed}},
	} {
		server := fake(t, map[string]string{
			"/api/v1/repos/team/shop/pulls/4":            `{"number":4,"head":{"sha":"abc"}}`,
			"/api/v1/repos/team/shop/pulls/4/reviews":    test.reviews,
			"/api/v1/repos/team/shop/commits/abc/status": test.status,
		})
		for _, kind := range []string{codehost.Gitea, codehost.Forgejo} {
			host, _ := codehost.Open(kind, server.URL, "token")
			got, err := host.Progress(t.Context(), codehost.Repository{ID: 7, Path: "team/shop"}, 4)
			if err != nil || got != test.want {
				t.Errorf("%s %s: %+v %v", kind, test.reviews, got, err)
			}
		}
	}
	server := fake(t, nil)
	host, _ := codehost.Open(codehost.Gitea, server.URL, "token")
	if _, err := host.Progress(t.Context(), codehost.Repository{ID: 7, Path: "team/shop"}, 4); err != codehost.ErrHidden {
		t.Error("a pull request the account may not read:", err)
	}
}

func TestGitLabProgress(t *testing.T) {
	for _, test := range []struct {
		merge, approvals, reviewers string
		want                        codehost.Progress
	}{
		// GitLab Free: asking for changes shows only on the reviewer. It outweighs an earlier approval of someone else.
		{`{"iid":4,"project_id":7,"detailed_merge_status":"mergeable","head_pipeline":{"status":"running"}}`,
			`{"approvals_left":0,"approved_by":[{"user":{"id":1}}]}`, `[{"state":"approved"},{"state":"requested_changes"}]`, codehost.Progress{codehost.ChangesRequested, codehost.ChecksRunning}},
		{`{"iid":4,"project_id":7,"head_pipeline":{"status":"success"}}`, ``, `[{"state":"approved"},{"state":"unreviewed"}]`, codehost.Progress{codehost.Approved, codehost.ChecksPassed}},
		{`{"iid":4,"project_id":7,"detailed_merge_status":"mergeable","head_pipeline":{"status":"success"}}`,
			`{"approved":true,"approvals_left":0,"approved_by":[{"user":{"id":1}}]}`, ``, codehost.Progress{codehost.Approved, codehost.ChecksPassed}},
		{`{"iid":4,"project_id":7,"detailed_merge_status":"requested_changes","head_pipeline":{"status":"running"}}`,
			`{"approved":true,"approvals_left":0,"approved_by":[{"user":{"id":1}}]}`, ``, codehost.Progress{codehost.ChangesRequested, codehost.ChecksRunning}},
		// One of two approvals given. A guest sees no pipeline and no approvals.
		{`{"iid":4,"project_id":7,"detailed_merge_status":"not_approved","head_pipeline":{"status":"failed"}}`,
			`{"approved":false,"approvals_left":1,"approved_by":[{"user":{"id":1}}]}`, ``, codehost.Progress{codehost.ReviewPending, codehost.ChecksFailed}},
		{`{"iid":4,"project_id":7,"detailed_merge_status":"mergeable","head_pipeline":null}`, ``, ``, codehost.Progress{codehost.ReviewPending, ""}},
		// Approved by nobody is not approved, even where no approval is required.
		{`{"iid":4,"project_id":7,"head_pipeline":{"status":"manual"}}`, `{"approved":true,"approvals_left":0,"approved_by":[]}`, ``, codehost.Progress{codehost.ReviewPending, codehost.ChecksRunning}},
	} {
		server := fake(t, map[string]string{
			"/api/v4/projects/7/merge_requests/4":           test.merge,
			"/api/v4/projects/7/merge_requests/4/approvals": test.approvals,
			"/api/v4/projects/7/merge_requests/4/reviewers": test.reviewers,
		})
		host, _ := codehost.Open(codehost.GitLab, server.URL, "token")
		// kam keeps a merge request below zero.
		got, err := host.Progress(t.Context(), codehost.Repository{ID: 7, Path: "team/shop"}, -4)
		if err != nil || got != test.want {
			t.Errorf("%s: %+v %v", test.merge, got, err)
		}
	}
	server := fake(t, map[string]string{"/api/v4/projects/7/merge_requests/4": `{"iid":4,"project_id":8}`})
	host, _ := codehost.Open(codehost.GitLab, server.URL, "token")
	if _, err := host.Progress(t.Context(), codehost.Repository{ID: 7, Path: "team/shop"}, -4); err == nil {
		t.Error("a merge request of another project was read")
	}
}

func TestFind(t *testing.T) {
	const signIn = `{"message":"Only signed in user is allowed to call APIs."}`
	for name, test := range map[string]struct {
		path    string // The path that answers.
		status  int
		open    string // The answer without a token.
		version string // The answer with a token.
		kind    string
		told    bool // The token may be sent.
	}{
		"gitea":          {"/api/v1/version", 200, `{"version":"1.22.0"}`, "", codehost.Gitea, false},
		"forgejo":        {"/api/v1/version", 200, `{"version":"11.0.1+gitea-1.22.0"}`, "", codehost.Forgejo, false},
		"closed gitea":   {"/api/v1/version", 403, signIn, `{"version":"1.22.0"}`, codehost.Gitea, true},
		"closed forgejo": {"/api/v1/version", 403, signIn, `{"version":"11.0.1+gitea-1.22.0"}`, codehost.Forgejo, true},
		"gitlab":         {"/api/v4/version", 401, `{"message":"401 Unauthorized"}`, "", codehost.GitLab, false},
		"other 403":      {"/api/v1/version", 403, `{"message":"Forbidden"}`, `{"version":"1.22.0"}`, "", false},
		"other 401":      {"/api/v1/version", 401, signIn, `{"version":"1.22.0"}`, "", false},
		"login page":     {"/api/v1/version", 200, `<html>`, `{"version":"1.22.0"}`, "", false},
		"no version":     {"/api/v1/version", 200, `{"ok":true}`, `{"version":"1.22.0"}`, "", false},
		"redirect":       {"/api/v1/version", 302, `{"version":"1.22.0"}`, `{"version":"1.22.0"}`, "", false},
	} {
		var told []string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			signed := r.Header.Get("Authorization") != "" || r.Header.Get("PRIVATE-TOKEN") != ""
			if signed {
				told = append(told, r.URL.Path)
			}
			switch {
			case r.URL.Path != test.path:
				w.WriteHeader(404)
			case signed:
				fmt.Fprint(w, test.version)
			default:
				w.WriteHeader(test.status)
				fmt.Fprint(w, test.open)
			}
		}))
		kind, err := codehost.Find(t.Context(), server.URL, "token")
		server.Close()
		if kind != test.kind || test.kind == "" && !errors.Is(err, codehost.ErrUnknown) || test.kind != "" && err != nil {
			t.Errorf("%s: %q %v", name, kind, err)
		}
		if test.told != slices.Equal(told, []string{"/api/v1/version"}) || !test.told && len(told) > 0 {
			t.Errorf("%s: the token went to %q", name, told)
		}
	}
}

const diff = `diff --git a/pay.go b/pay.go
index 1..2 100644
--- a/pay.go
+++ b/pay.go
@@ -1,2 +1,2 @@
 package pay
-const limit = 10
+const limit = 25
diff --git a/notes.md b/notes.md
new file mode 100644
--- /dev/null
+++ b/notes.md
@@ -0,0 +1 @@
+Hello
`

// Each kind of host gives an issue or a pull request in the same shape.
func TestDiscussion(t *testing.T) {
	for kind, test := range map[string]struct {
		answers map[string]string
		number  int64
	}{
		codehost.Gitea: {map[string]string{
			"/api/v1/repositories/7":                    `{"id":7,"full_name":"team/shop","private":true}`,
			"/api/v1/repos/team/shop/pulls/4":           `{"number":4,"title":"Raise the limit","body":"Why","state":"open","head":{"ref":"atl-1"},"user":{"login":"nora"},"updated_at":"2026-12-01T00:00:00Z"}`,
			"/api/v1/repos/team/shop/issues/4/comments": `[{"body":"Looks fine","user":{"login":"sam"},"created_at":"2026-12-02T00:00:00Z"},{"body":"","user":{"login":"x"},"created_at":"2026-12-02T00:00:00Z"}]`,
			"/api/v1/repos/team/shop/pulls/4/reviews":   `[{"body":"Too small","state":"REQUEST_CHANGES","user":{"login":"lee"},"submitted_at":"2026-12-01T12:00:00Z"}]`,
			"/api/v1/repos/team/shop/pulls/4.diff":      diff,
		}, 4},
		codehost.GitLab: {map[string]string{
			"/api/v4/projects/7":                        `{"id":7,"path_with_namespace":"team/shop","visibility":"private"}`,
			"/api/v4/projects/7/merge_requests/4":       `{"iid":4,"project_id":7,"title":"Raise the limit","description":"Why","state":"opened","source_branch":"atl-1","author":{"username":"nora"},"updated_at":"2026-12-01T00:00:00Z"}`,
			"/api/v4/projects/7/merge_requests/4/notes": `[{"body":"Too small","author":{"username":"lee"},"created_at":"2026-12-01T12:00:00Z","position":{"new_path":"pay.go"}},{"body":"changed the description","system":true,"author":{"username":"nora"},"created_at":"2026-12-01T13:00:00Z"},{"body":"Looks fine","author":{"username":"sam"},"created_at":"2026-12-02T00:00:00Z"}]`,
			"/api/v4/projects/7/merge_requests/4/diffs": `[{"old_path":"pay.go","new_path":"pay.go","diff":"@@ -1,2 +1,2 @@\n package pay\n-const limit = 10\n+const limit = 25\n"},{"old_path":"notes.md","new_path":"notes.md","new_file":true,"diff":"@@ -0,0 +1 @@\n+Hello\n"}]`,
		}, -4},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" && r.Header.Get("PRIVATE-TOKEN") == "" {
				w.WriteHeader(401)
			} else if answer := test.answers[r.URL.Path]; answer != "" {
				fmt.Fprint(w, answer)
			} else {
				w.WriteHeader(404)
			}
		}))
		code, err := codehost.OpenCode(kind, server.URL, "token")
		if err != nil {
			t.Fatal(err)
		}
		path, open, err := code.Look(t.Context(), 7)
		if err != nil || path != "team/shop" || open {
			t.Fatal(kind, path, open, err)
		}
		if _, _, err := code.Look(t.Context(), 8); err != codehost.ErrHidden {
			t.Error(kind, err)
		}
		d, err := code.Discussion(t.Context(), codehost.Repository{ID: 7, Path: path}, codehost.PullRequest, test.number)
		if err != nil {
			t.Fatal(kind, err)
		}
		var got strings.Builder
		fmt.Fprintf(&got, "%s|%s|%s|%s|%s\n", d.Title, d.State, d.Author, d.Branch, d.Body)
		for _, n := range d.Comments {
			fmt.Fprintf(&got, "%s %s: %s\n", n.Who, n.At.Format("02T15"), n.Text)
		}
		for _, f := range d.Files {
			fmt.Fprintf(&got, "%s %s +%d -%d %q\n", f.Name, f.Status, f.Added, f.Removed, f.Patch)
		}
		want := `Raise the limit|open|nora|atl-1|Why
lee 01T12: Asked for changes. Too small
sam 02T00: Looks fine
pay.go modified +1 -1 "@@ -1,2 +1,2 @@\n package pay\n-const limit = 10\n+const limit = 25"
notes.md added +1 -0 "@@ -0,0 +1 @@\n+Hello"
`
		if kind == codehost.GitLab { // A note of GitLab is not a review with a decision.
			want = strings.Replace(want, "Asked for changes. ", "", 1)
		}
		if got.String() != want {
			t.Errorf("%s:\ngot  %s\nwant %s", kind, got.String(), want)
		}
		if _, err := code.Discussion(t.Context(), codehost.Repository{ID: 7, Path: path}, codehost.Issue, 5); err != codehost.ErrHidden {
			t.Error(kind, err)
		}
		if url := code.SubjectURL(path, codehost.PullRequest, test.number); !strings.HasPrefix(url, server.URL+"/team/shop/") || !strings.HasSuffix(url, "/4") {
			t.Error(kind, url)
		}
		server.Close()
	}
}

// The order of the families is the order Find asks them and the API lists their kinds.
func TestFamilies(t *testing.T) {
	if got := codehost.Kinds(); !slices.Equal(got, []string{codehost.GitLab, codehost.Gitea, codehost.Forgejo}) {
		t.Error("kinds", got)
	}
	var names []string
	for _, f := range codehost.Families.All() {
		names = append(names, f.Kind+"="+f.Impl.Name())
	}
	if !slices.Equal(names, []string{"gitlab=gitlab", "gitea=gitea", "forgejo=forgejo", "github=github"}) {
		t.Error("families", names)
	}
	if f, ok := codehost.Lookup(codehost.Forgejo); !ok || f.Name() != codehost.Forgejo || codehost.Name(codehost.Forgejo) != "Forgejo" {
		t.Error("Forgejo is a family of its own", f.Name(), ok)
	}
	// GitHub is reached through its App: no admin connects it, so it is no kind to connect, and its hosts read their own
	// addresses.
	if f, ok := codehost.Lookup(gitHub); !ok || f.Reach == nil || codehost.Name(gitHub) != "GitHub" || codehost.Name("nothing") != "" {
		t.Error("GitHub is reached through its App", ok)
	}
	if host, err := codehost.Open(gitHub, "https://github.com", ""); err != nil || host.SubjectURL("team/shop", codehost.Issue, 3) != "https://github.com/team/shop/issues/3" {
		t.Error("GitHub does not open at github.com", err)
	}
	if _, err := codehost.Open("nothing", "https://example.test", ""); err != codehost.ErrUnknown {
		t.Error("an unknown kind opens", err)
	}
	gitea, _ := codehost.Lookup(codehost.Gitea)
	gitlab, _ := codehost.Lookup(codehost.GitLab)
	if got := gitea.Names("or"); got != "Gitea" {
		t.Error(got)
	}
	if got := gitlab.Names("and"); got != "GitLab" {
		t.Error(got)
	}
}
