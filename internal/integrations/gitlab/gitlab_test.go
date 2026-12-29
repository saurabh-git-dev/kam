package gitlab

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"kam/internal/contracts/points/codehost"
	"kam/internal/platform/outside"
)

func TestGitLabAddresses(t *testing.T) {
	const start = "https://example.com/gitlab"
	g := gitlab{outside.Service{URL: start}}
	const sha = "0123456789abcdef0123456789abcdef01234567"
	for typed, want := range map[string]struct {
		path, kind string
		number     int64
		ref        string
	}{
		start + "/group/sub/project/-/merge_requests/12/diffs?x=1#n":      {"group/sub/project", codehost.PullRequest, -12, ""},
		start + "/group/project/-/issues/3":                               {"group/project", codehost.Issue, 3, ""},
		start + "/group/project/-/work_items/3":                           {"group/project", codehost.Issue, 3, ""},
		start + "/group/sub/project/-/commit/" + sha + "?view=inline":     {"group/sub/project", codehost.Commit, 0, sha},
		start + "/group/project/-/commit/0123ABC/":                        {"group/project", codehost.Commit, 0, "0123abc"},
		start + "/group/project/-/tree/main":                              {"group/project", codehost.Branch, 0, "main"},
		start + "/group/project/-/tree/feature/panel/src/?ref_type=heads": {"group/project", codehost.Branch, 0, "feature/panel/src"},
		start + "/group/project/-/tree/fix%23a":                           {"group/project", codehost.Branch, 0, "fix#a"},
		start + "/group/project/-/tree/a/../b":                            {},
		start + "/group/project/-/tree/":                                  {},
		start + "/group/project/-/commit/xyz1234":                         {},
		start + "/group/project/-/commits/main":                           {},
		"https://example.com/group/project/-/issues/3":                    {},
		"https://example.org/gitlab/group/project/-/issues/3":             {},
		"https://me@example.com/gitlab/group/project/-/issues/3":          {},
		start + "/group/../project/-/issues/3":                            {},
		start + "/group/../project/-/tree/main":                           {},
		start + "/group%2Fproject%3F/-/issues/3":                          {},
		start + "/project/-/issues/3":                                     {},
		start + "/group/project/-/pipelines/3":                            {},
	} {
		path, kind, number, ref, ok := g.ParseURL(typed)
		if path != want.path || kind != want.kind || number != want.number || ref != want.ref || ok != (want.path != "") {
			t.Errorf("%s: %q %q %d %q %t", typed, path, kind, number, ref, ok)
		}
	}
	for got, want := range map[string]string{
		g.SubjectURL("a/b/c", codehost.PullRequest, -4): start + "/a/b/c/-/merge_requests/4",
		g.SubjectURL("a/b/c", codehost.Issue, 4):        start + "/a/b/c/-/issues/4",
		g.RefURL("a/b/c", codehost.Branch, "fix/a#1"):   start + "/a/b/c/-/tree/fix/a%231",
		g.RefURL("a/b/c", codehost.Commit, "ab12"):      start + "/a/b/c/-/commit/ab12",
	} {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestGitLabFindRef(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.EscapedPath())
		switch r.URL.EscapedPath() {
		case "/api/v4/projects/group%2Fapp":
			fmt.Fprint(w, `{"id":80,"path_with_namespace":"group/app"}`)
		case "/api/v4/projects/80/repository/branches/feature%2Fpanel":
			fmt.Fprint(w, `{"name":"feature/panel"}`)
		case "/api/v4/projects/80/repository/commits/0123abc":
			fmt.Fprint(w, `{"id":"`+sha+`","message":"Add the panel"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	g := gitlab{outside.Service{URL: server.URL}}
	repo, found, err := g.FindRef(t.Context(), "group/app", codehost.Branch, "feature/panel/src")
	if err != nil || repo.ID != 80 || found != (codehost.Ref{Kind: codehost.Branch, Name: "feature/panel"}) ||
		asked[1] != "/api/v4/projects/80/repository/branches/feature%2Fpanel%2Fsrc" {
		t.Fatalf("branch: %+v %+v %v after %q", repo, found, err, asked)
	}
	if _, found, err := g.FindRef(t.Context(), "group/app", codehost.Commit, "0123abc"); err != nil ||
		found != (codehost.Ref{Kind: codehost.Commit, Name: sha, Message: "Add the panel"}) {
		t.Fatalf("commit: %+v %v", found, err)
	}
	for _, missing := range []struct{ path, kind, ref string }{
		{"group/app", codehost.Commit, "fff0000"},
		{"group/app", codehost.Branch, "gone/x"},
		{"group/other", codehost.Branch, "main"},
	} {
		if _, _, err := g.FindRef(t.Context(), missing.path, missing.kind, missing.ref); !errors.Is(err, codehost.ErrHidden) {
			t.Errorf("%+v: %v", missing, err)
		}
	}
}

func TestGitLabSignature(t *testing.T) {
	body := []byte(`{"object_kind":"push"}`)
	sign := func(secret string, at time.Time) http.Header {
		header := http.Header{}
		stamp := strconv.FormatInt(at.Unix(), 10)
		mac := hmac.New(sha256.New, gitlabKey(secret))
		mac.Write([]byte("id-1." + stamp + "." + string(body)))
		header.Set("webhook-id", "id-1")
		header.Set("webhook-timestamp", stamp)
		header.Set("webhook-signature", "v1,AAAA v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		return header
	}
	other := sign("other", time.Now())
	other.Set("X-Gitlab-Token", "secret") // A wrong signature is not saved by the right secret.
	moved := sign("secret", time.Now())
	moved.Set("webhook-id", "id-2")
	for name, test := range map[string]struct {
		header http.Header
		secret string
		good   bool
	}{
		"signed":       {sign("secret", time.Now()), "secret", true},
		"other key":    {other, "secret", false},
		"other id":     {moved, "secret", false},
		"old":          {sign("secret", time.Now().Add(-time.Hour)), "secret", false},
		"no secret":    {sign("", time.Now()), "", false},
		"token":        {http.Header{"X-Gitlab-Token": {"secret"}}, "secret", true},
		"wrong token":  {http.Header{"X-Gitlab-Token": {"secreT"}}, "secret", false},
		"nothing":      {http.Header{}, "secret", false},
		"empty secret": {http.Header{}, "", false},
	} {
		_, err := gitlab{}.Event(test.header, body, test.secret)
		if good := !errors.Is(err, codehost.ErrSignature); good != test.good {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestGitLabStates(t *testing.T) {
	for want, one := range map[string][]gitlabSubject{
		"open":   {{State: "opened"}, {State: "locked"}},
		"draft":  {{State: "opened", Draft: true}, {State: "opened", Unfinished: true}},
		"closed": {{State: "closed", Draft: true}},
		"merged": {{State: "merged"}},
	} {
		for _, from := range one {
			if got := from.shape(codehost.PullRequest).State; got != want {
				t.Errorf("%+v: %s, want %s", from, got, want)
			}
		}
	}
	for _, typed := range []string{`"2026-12-01T10:00:00.000Z"`, `"2026-12-01 10:00:00 UTC"`, `"2026-12-01 12:00:00 +0200"`} {
		var at gitlabTime
		if err := at.UnmarshalJSON([]byte(typed)); err != nil || !at.Equal(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)) {
			t.Errorf("%s: %v %v", typed, at, err)
		}
	}
}
