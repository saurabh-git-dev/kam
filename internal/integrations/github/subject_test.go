package github

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"kam/internal/contracts/points/codehost"
)

func TestParseURL(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	for value, want := range map[string]string{
		"https://github.com/example/app/pull/7":                  "example/app pull_request 7  true",
		"https://github.com/example/app.js/pull/7/files#r1":      "example/app.js pull_request 7  true",
		"https://www.github.com/example/app/issues/9?x=1":        "example/app issue 9  true",
		"http://github.com/example/app/pull/7":                   "example/app pull_request 7  true",
		"http://www.github.com/example/app/commit/0123ABC":       "example/app commit 0 0123abc true",
		"https://github.com/example/app/commit/" + sha:           "example/app commit 0 " + sha + " true",
		"https://github.com/example/app/pull/7/commits/" + sha:   "example/app commit 0 " + sha + " true",
		"https://github.com/example/app/tree/main":               "example/app branch 0 main true",
		"https://github.com/example/app/tree/feature/panel/src/": "example/app branch 0 feature/panel/src true",
		"https://github.com/example/app/tree/fix%23a?x=1":        "example/app branch 0 fix#a true",
		"https://github.com/example/app/tree/":                   "  0  false",
		"https://github.com/example/app/tree/a//b":               "  0  false",
		"https://github.com/example/app/tree/a/../b":             "  0  false",
		"https://github.com/example/app/commit/xyz1234":          "  0  false",
		"https://github.com/example/app/commit/012345":           "  0  false",
		"ftp://github.com/example/app/pull/7":                    "  0  false",
		"https://github.com.evil.test/example/app/pull/7":        "  0  false",
		"https://user@github.com/example/app/pull/7":             "  0  false",
		"https://github.com/example/../pull/7":                   "  0  false",
		"https://github.com/exa_mple/app/pull/7":                 "  0  false",
		"https://github.com/example/app/pull/7extra":             "  0  false",
		"https://github.com/example/app/blob/main/README.md":     "  0  false",
		"https://github.com/example/app/commits/main":            "  0  false",
	} {
		repo, kind, number, ref, ok := dotCom.parseURL(value)
		if got := fmt.Sprint(repo, " ", kind, " ", number, " ", ref, " ", ok); got != want {
			t.Errorf("%s: got %q, want %q", value, got, want)
		}
	}
	// A GitHub Enterprise server reads its own addresses only, over https.
	server := placeOf("github.example.test/")
	for value, want := range map[string]string{
		"https://github.example.test/example/app/pull/7":    "example/app pull_request 7  true",
		"https://github.example.test/example/app/tree/main": "example/app branch 0 main true",
		"http://github.example.test/example/app/pull/7":     "  0  false",
		"https://github.com/example/app/pull/7":             "  0  false",
		"https://www.github.example.test/example/app/7":     "  0  false",
	} {
		repo, kind, number, ref, ok := server.parseURL(value)
		if got := fmt.Sprint(repo, " ", kind, " ", number, " ", ref, " ", ok); got != want {
			t.Errorf("%s: got %q, want %q", value, got, want)
		}
	}
}

func TestFindRef(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path)
		switch r.URL.Path {
		case "/repos/example/app":
			fmt.Fprint(w, `{"id":30,"full_name":"example/app"}`)
		case "/repositories/30/branches/feature/panel":
			fmt.Fprint(w, `{"name":"feature/panel"}`)
		case "/repositories/30/commits/0123abc":
			fmt.Fprint(w, `{"sha":"`+sha+`","commit":{"message":"Add the panel\n\nLonger"}}`)
		case "/repositories/30/commits/fff0000":
			w.WriteHeader(http.StatusUnprocessableEntity)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	g := github{http.DefaultTransport, "token", place{web: "https://github.example.test", api: server.URL}}
	repo, found, err := g.FindRef(t.Context(), "example/app", codehost.Branch, "feature/panel/src")
	if err != nil || repo.ID != 30 || found != (codehost.Ref{Kind: codehost.Branch, Name: "feature/panel"}) ||
		asked[1] != "/repositories/30/branches/feature/panel/src" {
		t.Fatalf("branch: %+v %+v %v after %q", repo, found, err, asked)
	}
	if _, found, err := g.FindRef(t.Context(), "example/app", codehost.Commit, "0123abc"); err != nil ||
		found != (codehost.Ref{Kind: codehost.Commit, Name: sha, Message: "Add the panel\n\nLonger"}) {
		t.Fatalf("commit: %+v %v", found, err)
	}
	for _, missing := range []struct{ path, kind, ref string }{
		{"example/app", codehost.Commit, "fff0000"},
		{"example/app", codehost.Branch, "gone/x"},
		{"example/other", codehost.Branch, "main"},
	} {
		if _, _, err := g.FindRef(t.Context(), missing.path, missing.kind, missing.ref); !errors.Is(err, codehost.ErrHidden) {
			t.Errorf("%+v: %v", missing, err)
		}
	}
}

func TestAddress(t *testing.T) {
	for typed, want := range map[string]string{
		"":                                 "https://github.com",
		"github.com":                       "https://github.com",
		"https://www.github.com/":          "https://github.com",
		"github.example.test":              "https://github.example.test",
		"https://GitHub.Example.test/git/": "https://github.example.test/git",
		"http://github.example.test":       "",
		"https://github.example.test/?a=1": "",
	} {
		if got, _ := Address(typed); got != want {
			t.Errorf("%q: got %q, want %q", typed, got, want)
		}
	}
	if at := placeOf("https://github.example.test"); at.api != "https://github.example.test/api/v3" || at.host() != "github.example.test" {
		t.Errorf("%+v", at)
	}
	if placeOf("https://github.com") != dotCom {
		t.Error("github.com is not its own place")
	}
}

func TestSubject(t *testing.T) {
	at, merged := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC), time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	sent := subject{ID: 5, Number: 7, Title: "ATL-1: fix", Body: "Closes ATL-2", State: "closed", Draft: true, UpdatedAt: at, Head: struct{ Ref string }{"feature_atl-42"}}
	want := codehost.Subject{Kind: codehost.PullRequest, Number: 7, Title: "ATL-1: fix", Body: "Closes ATL-2", State: "closed", Branch: "feature_atl-42", UpdatedAt: at}
	if got := sent.subject(codehost.PullRequest); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for state, one := range map[string]subject{
		"merged": {State: "closed", MergedAt: &merged},
		"closed": {State: "closed"},
		"draft":  {State: "open", Draft: true},
		"open":   {State: "open"},
	} {
		if got := one.status(); got != state {
			t.Errorf("%+v: %s, want %s", one, got, state)
		}
	}
}
