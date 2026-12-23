//go:build e2e

package integrations

import (
	"html"
	"io"
	"net/http"
	"strings"
	"testing"

	provider "kam/internal/integrations/github"
	"kam/test/harness"
)

type githubAPI func(*http.Request) (*http.Response, error)

func (f githubAPI) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGitHubRegistrationPage(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	before := provider.RegistrationClient.Transport
	t.Cleanup(func() { provider.RegistrationClient.Transport = before })
	provider.RegistrationClient.Transport = githubAPI(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Request: r, Body: io.NopCloser(strings.NewReader(`{"id":1,"login":"acme","type":"Organization"}`))}, nil
	})
	const path = github + "/registration"
	start := func(t *testing.T, address string) string {
		t.Helper()
		return people.Admin.Post(t, path, map[string]any{"address": address, "account": "acme", "appName": "kam <test>",
			"webhookUrl": "https://hooks.example.test/api/webhooks/github"}).Want(200).Map()["page"].(string)
	}

	for address, host := range map[string]string{"github.com": "github.com", "https://git.example.test:8443": "git.example.test:8443"} {
		t.Run("the form goes only to "+host, func(t *testing.T) {
			got := people.Admin.Get(t, start(t, address)).Want(200)
			policy := got.Header.Get("Content-Security-Policy")
			if !strings.Contains(policy, "default-src 'none'; script-src 'sha256-") || !strings.Contains(policy, "; form-action https://"+host+"; ") {
				t.Errorf("the page has the policy %q", policy)
			}
			body := html.UnescapeString(string(got.Body))
			for _, part := range []string{`action="https://` + host + `/organizations/acme/settings/apps/new?state=`, `"name":"kam \u003ctest\u003e"`, `/registration/callback"`} {
				if !strings.Contains(body, part) {
					t.Errorf("the page lacks %s: %s", part, body)
				}
			}
		})
	}

	t.Run("a form that kam did not make for this person is refused", func(t *testing.T) {
		page := start(t, "")
		for _, one := range []struct {
			who  *harness.Client
			page string
		}{{people.Owner, page}, {people.Admin, page + "AA"}, {people.Admin, path + "/form"}} {
			got := one.who.Get(t, one.page).Want(303)
			if to := got.Header.Get("Location"); to != "/settings/integrations/github?githubSetup=invalid_callback" {
				t.Errorf("it went to %s", to)
			}
		}
		people.Member.Get(t, page).Want(403)
	})
}
