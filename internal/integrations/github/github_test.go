package github

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/internal/contracts/codehost"
)

func reader(way http.RoundTripper, token string) github { return github{way, token, dotCom} }

type answers func(*http.Request) *http.Response

func (a answers) RoundTrip(r *http.Request) (*http.Response, error) { return a(r), nil }

// The token of a person goes to the API of GitHub and nowhere else.
func TestGitHubArchive(t *testing.T) {
	to := "https://codeload.github.com/team/shop/legacy.tar.gz/abc?token=short"
	var told []string
	code := reader(answers(func(r *http.Request) *http.Response {
		told = append(told, r.URL.Host+" "+r.Header.Get("Authorization"))
		res := &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("code")), Request: r}
		if r.URL.Host == "api.github.com" {
			res.StatusCode = 302
			res.Header.Set("Location", to)
		}
		return res
	}), "secret")
	body, err := code.Archive(t.Context(), codehost.Source{Path: "team/shop", Commit: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	body.Close()
	if got := strings.Join(told, "|"); got != "api.github.com Bearer secret|codeload.github.com " {
		t.Fatal(got)
	}
	to = "https://example.org/code"
	if _, err := code.Archive(t.Context(), codehost.Source{Path: "team/shop", Commit: "abc"}); err == nil || len(told) != 3 {
		t.Fatal("another server was asked", told)
	}
}

const someCommit = "0123456789abcdef0123456789abcdef01234567"

// On GitHub an issue address can lead to a pull request, and the file comes raw.
func TestGitHubPreviewReads(t *testing.T) {
	code := reader(answers(func(r *http.Request) *http.Response {
		body, status := "", 404
		switch {
		case r.Header.Get("Authorization") != "Bearer token" || r.URL.Host != "api.github.com":
			status = 401
		case r.URL.Path == "/repos/team/shop/contents/src/pay.go" && r.Header.Get("Accept") == "application/vnd.github.raw" && r.URL.Query().Get("ref") == someCommit:
			body, status = "package pay\n", 200
		case r.URL.Path == "/repos/team/shop/issues/8":
			body, status = `{"title":"Pay faster","state":"open","user":{"login":"lee"},"pull_request":{}}`, 200
		case r.URL.Path == "/repos/team/shop/pulls/8":
			body, status = `{"title":"Pay faster","state":"open","draft":true,"user":{"login":"lee"}}`, 200
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
	}), "token")
	if got, err := code.File(t.Context(), "team/shop", someCommit, "src/pay.go"); err != nil || got != "package pay\n" {
		t.Errorf("%q %v", got, err)
	}
	if _, err := code.File(t.Context(), "team/secret", someCommit, "src/pay.go"); !errors.Is(err, codehost.ErrHidden) {
		t.Error(err)
	}
	if got, err := code.Summary(t.Context(), "team/shop", codehost.Issue, 8); err != nil || got != (codehost.Summary{Kind: codehost.PullRequest, Title: "Pay faster", Author: "lee", State: "draft"}) {
		t.Errorf("%+v %v", got, err)
	}
}

func TestGitHubProgress(t *testing.T) {
	for _, test := range []struct {
		reviews, runs, status string
		want                  codehost.Progress
	}{
		{`[{"user":{"login":"lee"},"state":"CHANGES_REQUESTED"},{"user":{"login":"lee"},"state":"APPROVED"}]`,
			`{"check_runs":[{"status":"completed","conclusion":"success"},{"status":"completed","conclusion":"skipped"}]}`,
			`{"state":"pending","total_count":0}`, codehost.Progress{Review: codehost.Approved, Checks: codehost.ChecksPassed}},
		{`[{"user":{"login":"lee"},"state":"APPROVED"},{"user":{"login":"sam"},"state":"CHANGES_REQUESTED"}]`,
			`{"check_runs":[{"status":"in_progress"},{"status":"completed","conclusion":"failure"}]}`,
			`{"state":"success","total_count":1}`, codehost.Progress{Review: codehost.ChangesRequested, Checks: codehost.ChecksFailed}},
		// A dismissed approval does not count. Commit statuses count with the checks.
		{`[{"user":{"login":"lee"},"state":"APPROVED"},{"user":{"login":"lee"},"state":"DISMISSED"}]`,
			`{"check_runs":[{"status":"completed","conclusion":"success"}]}`,
			`{"state":"pending","total_count":1}`, codehost.Progress{Review: codehost.ReviewPending, Checks: codehost.ChecksRunning}},
		// Before an admin accepted Checks: read, GitHub refuses the checks. The rest is still shown.
		{`[{"user":{"login":"lee"},"state":"COMMENTED"}]`, ``, `{"state":"failure","total_count":1}`, codehost.Progress{Review: codehost.ReviewPending, Checks: codehost.ChecksFailed}},
		{`[]`, ``, ``, codehost.Progress{Review: codehost.ReviewPending, Checks: ""}},
	} {
		recorded := map[string]string{
			"/repositories/7/pulls/4":                `{"number":4,"head":{"sha":"abc"}}`,
			"/repositories/7/pulls/4/reviews":        test.reviews,
			"/repositories/7/commits/abc/check-runs": test.runs,
			"/repositories/7/commits/abc/status":     test.status,
		}
		var hosts []string
		reader := reader(answers(func(r *http.Request) *http.Response {
			hosts = append(hosts, r.URL.Host+" "+r.Header.Get("Authorization"))
			res := &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(recorded[r.URL.Path])), Request: r}
			if recorded[r.URL.Path] == "" {
				res.StatusCode = 403
			}
			return res
		}), "secret")
		got, err := reader.Progress(t.Context(), codehost.Repository{ID: 7, Path: "team/shop"}, 4)
		if err != nil || got != test.want {
			t.Errorf("%s: %+v %v", test.reviews, got, err)
		}
		for _, one := range hosts {
			if one != "api.github.com Bearer secret" {
				t.Error("asked", one)
			}
		}
	}
}
