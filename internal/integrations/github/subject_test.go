package github

import (
	"fmt"
	"testing"
	"time"

	"kam/internal/contracts/codehost"
)

func TestParseSubjectURL(t *testing.T) {
	for value, want := range map[string]string{
		"https://github.com/example/app/pull/7":                "example/app pull_request 7 true",
		"https://github.com/example/app.js/pull/7/files#r1":    "example/app.js pull_request 7 true",
		"https://www.github.com/example/app/issues/9?x=1":      "example/app issue 9 true",
		"http://github.com/example/app/pull/7":                 "  0 false",
		"https://github.com.evil.test/example/app/pull/7":      "  0 false",
		"https://user@github.com/example/app/pull/7":           "  0 false",
		"https://github.com/example/../pull/7":                 "  0 false",
		"https://github.com/example/app/pull/7extra":           "  0 false",
		"https://github.com/example/app/commit/0123456789abcd": "  0 false",
	} {
		repo, kind, number, ok := dotCom.parseSubjectURL(value)
		if got := fmt.Sprint(repo, " ", kind, " ", number, " ", ok); got != want {
			t.Errorf("%s: got %q, want %q", value, got, want)
		}
	}
	// A GitHub Enterprise server reads its own addresses only.
	server := placeOf("github.example.test/")
	for value, want := range map[string]string{
		"https://github.example.test/example/app/pull/7": "example/app pull_request 7 true",
		"https://github.com/example/app/pull/7":          "  0 false",
		"https://www.github.example.test/example/app/7":  "  0 false",
	} {
		repo, kind, number, ok := server.parseSubjectURL(value)
		if got := fmt.Sprint(repo, " ", kind, " ", number, " ", ok); got != want {
			t.Errorf("%s: got %q, want %q", value, got, want)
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

// What GitHub sends becomes the subject that kam keeps for any host: the branch of a pull request, and its state.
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
