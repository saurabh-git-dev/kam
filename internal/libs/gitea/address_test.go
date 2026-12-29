package gitea

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"kam/internal/contracts/points/codehost"
	"kam/internal/platform/outside"
)

func TestGiteaAddresses(t *testing.T) {
	const start, sha = "https://git.example.com/gitea", "0123456789abcdef0123456789abcdef01234567"
	g := gitea{outside.Service{URL: start}}
	for typed, want := range map[string]string{
		start + "/team/app/pulls/7/files":                   "team/app pull_request 7  true",
		start + "/team/app.js/issues/9?x=1":                 "team/app.js issue 9  true",
		start + "/team/app/commit/" + sha:                   "team/app commit 0 " + sha + " true",
		start + "/team/app/commit/0123ABC/":                 "team/app commit 0 0123abc true",
		start + "/team/app/pulls/7/commits/" + sha:          "team/app commit 0 " + sha + " true",
		start + "/team/app/src/branch/main":                 "team/app branch 0 main true",
		start + "/team/app/src/branch/feature/panel/src/":   "team/app branch 0 feature/panel/src true",
		start + "/team/app/src/branch/fix%23a":              "team/app branch 0 fix#a true",
		start + "/team/app/src/branch/":                     "  0  false",
		start + "/team/app/src/branch/a/../b":               "  0  false",
		start + "/team/app/src/commit/" + sha + "/main.go":  "  0  false",
		start + "/team/app/commit/xyz1234":                  "  0  false",
		start + "/team/app/commits/branch/main":             "  0  false",
		start + "/team/../pulls/7":                          "  0  false",
		"http://git.example.com/gitea/team/app/pulls/7":     "  0  false",
		"https://git.example.org/gitea/team/app/pulls/7":    "  0  false",
		"https://me@git.example.com/gitea/team/app/pulls/7": "  0  false",
	} {
		path, kind, number, ref, ok := g.ParseURL(typed)
		if got := fmt.Sprint(path, " ", kind, " ", number, " ", ref, " ", ok); got != want {
			t.Errorf("%s: got %q, want %q", typed, got, want)
		}
	}
	// A host whose address is http has its addresses read over http.
	plain := gitea{outside.Service{URL: "http://git.example.com"}}
	if path, kind, _, ref, ok := plain.ParseURL("http://git.example.com/team/app/src/branch/main"); !ok || path != "team/app" || kind != codehost.Branch || ref != "main" {
		t.Errorf("over http: %q %q %q %t", path, kind, ref, ok)
	}
}

func TestGiteaFindRef(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.EscapedPath())
		switch r.URL.EscapedPath() {
		case "/api/v1/repos/team/app":
			fmt.Fprint(w, `{"id":70,"full_name":"team/app"}`)
		case "/api/v1/repos/team/app/branches/feature/panel":
			fmt.Fprint(w, `{"name":"feature/panel"}`)
		case "/api/v1/repos/team/app/git/commits/0123abc":
			fmt.Fprint(w, `{"sha":"`+sha+`","commit":{"message":"Add the panel"}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	g := gitea{outside.Service{URL: server.URL}}
	repo, found, err := g.FindRef(t.Context(), "team/app", codehost.Branch, "feature/panel/src")
	if err != nil || repo.ID != 70 || found != (codehost.Ref{Kind: codehost.Branch, Name: "feature/panel"}) ||
		asked[1] != "/api/v1/repos/team/app/branches/feature/panel/src" {
		t.Fatalf("branch: %+v %+v %v after %q", repo, found, err, asked)
	}
	if _, found, err := g.FindRef(t.Context(), "team/app", codehost.Commit, "0123abc"); err != nil ||
		found != (codehost.Ref{Kind: codehost.Commit, Name: sha, Message: "Add the panel"}) {
		t.Fatalf("commit: %+v %v", found, err)
	}
	for _, missing := range []struct{ path, kind, ref string }{
		{"team/app", codehost.Commit, "fff0000"},
		{"team/app", codehost.Branch, "gone/x"},
		{"team/other", codehost.Branch, "main"},
	} {
		if _, _, err := g.FindRef(t.Context(), missing.path, missing.kind, missing.ref); !errors.Is(err, codehost.ErrHidden) {
			t.Errorf("%+v: %v", missing, err)
		}
	}
}
