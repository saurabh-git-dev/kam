//go:build e2e

package integrations

import (
	"io"
	"net/http"
	"strings"
	"testing"

	provider "kam/internal/integrations/github"
	"kam/test/harness"
)

type githubAPI func(*http.Request) (*http.Response, error)

func (f githubAPI) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGitHubRegistrationForm(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	before := provider.RegistrationClient.Transport
	t.Cleanup(func() { provider.RegistrationClient.Transport = before })
	provider.RegistrationClient.Transport = githubAPI(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Request: r, Body: io.NopCloser(strings.NewReader(`{"id":1,"login":"acme","type":"Organization"}`))}, nil
	})
	for address, origin := range map[string]string{"github.com": "https://github.com", "https://git.example.test:8443": "https://git.example.test:8443"} {
		t.Run(origin, func(t *testing.T) {
			got := people.Admin.Post(t, github+"/registration", map[string]any{"address": address, "account": "acme", "appName": "kam test",
				"webhookUrl": "https://hooks.example.test/api/webhooks/github"}).Want(200)
			if action := got.Map()["action"].(string); !strings.HasPrefix(action, origin+"/organizations/acme/settings/apps/new?state=") {
				t.Errorf("the form goes to %s", action)
			}
			policy := people.Admin.Get(t, "/settings/integrations/github").Want(200).Header.Get("Content-Security-Policy")
			if policy == "" || strings.Contains(policy, "form-action") {
				t.Errorf("the page has the policy %q, which must not stop the form", policy)
			}
		})
	}
}
