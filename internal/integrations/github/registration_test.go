package github

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestVerifyAppOwner(t *testing.T) {
	appOwner := appOwner{ID: 42, Login: "ExampleAccount", Type: "User"}
	for _, tt := range []struct {
		name      string
		body      string
		wantURL   string
		wantError bool
	}{
		{name: "personal account", body: `{"id":42,"login":"exampleaccount","type":"User"}`, wantURL: "https://github.com/settings"},
		{name: "organization mislabeled by conversion", body: `{"id":42,"login":"exampleaccount","type":"Organization"}`, wantURL: "https://github.com/organizations/exampleaccount/settings"},
		{name: "account ID differs", body: `{"id":41,"login":"exampleaccount","type":"User"}`, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodGet || req.URL.String() != "https://api.github.com/users/exampleaccount" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
			})}
			owner, err := verifyAppOwner(t.Context(), dotCom, client, "exampleaccount", appOwner)
			if (err != nil) != tt.wantError {
				t.Fatalf("verifyAppOwner returned %v, want error = %v", err, tt.wantError)
			}
			if err == nil && ownerSettingsURL(dotCom, owner.Login, owner.Type) != tt.wantURL {
				t.Fatalf("unexpected settings URL for account type %s", owner.Type)
			}
		})
	}
}

// transport answers GitHub's requests in a test.
type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
