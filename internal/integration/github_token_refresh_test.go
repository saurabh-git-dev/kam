package integration

import (
	"kam/internal/integrations/github"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/test/fakes"
	"github.com/google/uuid"
)

// testGitHubTokenRefresh checks that two requests at once with an expired GitHub token both get a token. GitHub takes
// each refresh token once, so the second must not spend it again (ATL-208).
func testGitHubTokenRefresh(t *testing.T, s app.App) {
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	credentials, _ := json.Marshal(github.AppCredentials{ClientID: "client", ClientSecret: "client-secret"})
	exec("UPDATE github_registered_apps SET encrypted_credentials=$1", s.IntegrationCipher.Seal(nil, nil, credentials, github.AppScope(app.SealScope)))
	person := uuid.New()
	exec("INSERT INTO people(id,email,name) VALUES ($1,'refresher@example.test','Refresher')", person)
	expired, _ := json.Marshal(map[string]any{"access_token": "old", "token_type": "bearer", "refresh_token": "first", "expiry": time.Now().Add(-time.Hour)})
	exec("INSERT INTO github_accounts(person_id,github_user_id,login,encrypted_token) VALUES ($1,99,'refresher',$2)",
		person, s.IntegrationCipher.Seal(nil, nil, expired, github.UserTokenScope(app.SealScope, person.String())))

	var mu sync.Mutex
	spent, refreshes := map[string]bool{}, 0
	before := github.UserTransport
	t.Cleanup(func() { github.UserTransport = before })
	github.UserTransport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		respond := func(body string) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
		}
		if req.URL.Host != "github.com" || req.URL.Path != "/login/oauth/access_token" || req.ParseForm() != nil {
			return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("{}"))}, nil
		}
		time.Sleep(100 * time.Millisecond) // Long enough for the other request to start.
		mu.Lock()
		defer mu.Unlock()
		token := req.PostForm.Get("refresh_token")
		if spent[token] || token != "first" {
			return respond(`{"error":"bad_refresh_token","error_description":"The refresh token passed is incorrect or expired."}`)
		}
		spent[token] = true
		refreshes++
		return respond(`{"access_token":"new","token_type":"bearer","refresh_token":"second","expires_in":28800}`)
	})

	hub := github.Bind(codehosts.NewService(&s).Plug(github.New().Kind()))
	tokens, failures := make([]string, 2), make([]error, 2)
	var wait sync.WaitGroup
	for i := range tokens {
		wait.Go(func() {
			token, err := hub.UserToken(ctx, person)
			if token != nil {
				tokens[i] = token.AccessToken
			}
			failures[i] = err
		})
	}
	wait.Wait()
	for i := range tokens {
		if failures[i] != nil || tokens[i] != "new" {
			t.Fatalf("request %d: token %q, %v", i, tokens[i], failures[i])
		}
	}
	if refreshes != 1 {
		t.Fatalf("%d refreshes", refreshes)
	}
}
