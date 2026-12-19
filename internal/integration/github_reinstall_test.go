package integration

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	codehostsq "kam/internal/core/codehosts/queries"
	pilotq "kam/internal/core/pilot/queries"
	"kam/internal/integrations/github"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/test/fakes"

	"github.com/google/uuid"
)

// After the GitHub App is uninstalled and installed again, the repositories of projects follow to the new installation
// where it can reach them. One it can't reach is noted as unreachable, never left readable, and comes back once it is
// reachable. Those that could not follow at once, because GitHub could not be asked, follow on the next round of the
// job. Then the project's own page lists, adds and removes them (ATL-229).
func testGitHubReinstall(t *testing.T, s app.App, people map[string]uuid.UUID, secret string,
	deliver func(int, uuid.UUID, string, string)) {
	ctx := t.Context()
	q := newTestQueries(s.DB)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	credentials, _ := json.Marshal(github.AppCredentials{
		WebhookSecret: secret, ClientID: "Iv1.fixture",
		PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})),
	})
	exec("UPDATE github_registered_apps SET encrypted_credentials=$1",
		s.IntegrationCipher.Seal(nil, nil, credentials, github.AppScope(app.SealScope)))
	// TST lists 30 already.
	add := func(repo int64, installation int64) {
		t.Helper()
		exec("INSERT INTO project_repositories(project_id,host,repository_id,installation_id) SELECT id,(SELECT id::text FROM code_hosts WHERE app AND kind='github'),$1,$2 FROM projects WHERE key='TST'", repo, installation)
	}
	add(31, 12)

	// What GitHub says each installation can reach.
	reach := map[string]string{"13": `[{"id":30,"full_name":"example/app"},{"id":32,"full_name":"example/docs"}]`}
	githubDown := false
	installed := github.RegistrationClient.Transport
	t.Cleanup(func() { github.RegistrationClient.Transport = installed })
	github.RegistrationClient.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		respond := func(status int, body string) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
		}
		if githubDown {
			return respond(503, "")
		}
		token := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
		if id, ok := strings.CutPrefix(req.URL.Path, "/app/installations/"); ok && req.Method == http.MethodPost {
			return respond(201, `{"token":"installation-`+strings.TrimSuffix(id, "/access_tokens")+`"}`)
		}
		if req.URL.Path == "/installation/repositories" {
			list := reach[strings.TrimPrefix(token, "installation-")]
			return respond(200, `{"total_count":2,"repositories":`+list+`}`)
		}
		return respond(404, "{}")
	})

	readable := func() []int64 {
		t.Helper()
		rows, err := q.ProjectRepositories(ctx, pilotq.ProjectRepositoriesParams{Keys: []string{"TST"}, Actor: people["owner"]})
		if err != nil {
			t.Fatal(err)
		}
		ids := []int64{}
		for _, row := range rows {
			ids = append(ids, row.RepositoryID)
		}
		return ids
	}
	states := func() string {
		t.Helper()
		rows, err := q.ProjectRepositoryList(ctx, codehostsq.ProjectRepositoryListParams{Key: "TST", Actor: people["owner"]})
		if err != nil {
			t.Fatal(err)
		}
		found := []string{}
		for _, row := range rows {
			found = append(found, strconv.FormatInt(row.RepositoryID, 10)+":"+row.State)
		}
		slices.Sort(found)
		return strings.Join(found, " ")
	}
	if got := readable(); !slices.Equal(got, []int64{30, 31}) {
		t.Fatalf("before: %v", got)
	}
	installation := func(action string, id int, repositories string) string {
		return `{"action":"` + action + `","installation":{"id":` + strconv.Itoa(id) + `,"app_id":5,"account":{"id":6},"permissions":{"issues":"read"}},"repositories":` + repositories + `}`
	}

	// Uninstalled: nothing is readable.
	deliver(204, uuid.New(), "installation", installation("deleted", 12, "[]"))
	if got := readable(); len(got) != 0 {
		t.Fatalf("after uninstall: %v", got)
	}
	if got := states(); got != "30:not_installed 31:not_installed" {
		t.Fatalf("after uninstall: %s", got)
	}

	// Installed again: 30 follows, 31 is out of reach of the new installation and is noted instead.
	deliver(204, uuid.New(), "installation", installation("created", 13, `[{"id":30}]`))
	if got := readable(); !slices.Equal(got, []int64{30}) {
		t.Fatalf("after reinstall: %v", got)
	}
	if got := states(); got != "30:connected 31:unreachable" {
		t.Fatalf("after reinstall: %s", got)
	}

	// A link left under the old installation while GitHub can't be asked stays unreadable, then follows.
	add(32, 12)
	follow := github.Bind(codehosts.NewService(&s).Plug(github.New().Kind()))
	githubDown = true
	if err := follow.FollowInstallations(ctx); err == nil {
		t.Fatal("following without GitHub should fail")
	}
	if got := readable(); !slices.Equal(got, []int64{30}) {
		t.Fatalf("GitHub down: %v", got)
	}
	if got := states(); got != "30:connected 31:unreachable 32:earlier_installation" {
		t.Fatalf("GitHub down: %s", got)
	}
	githubDown = false
	if err := follow.FollowInstallations(ctx); err != nil {
		t.Fatal(err)
	}
	if got := readable(); !slices.Equal(got, []int64{30, 32}) {
		t.Fatalf("followed: %v", got)
	}

	// Once the installation can reach the noted one again, the job links it again by itself.
	reach["13"] = `[{"id":30,"full_name":"example/app"},{"id":31,"full_name":"example/site"},{"id":32,"full_name":"example/docs"}]`
	if err := follow.FollowInstallations(ctx); err != nil {
		t.Fatal(err)
	}
	if got := states(); got != "30:connected 31:connected 32:connected" {
		t.Fatalf("reachable again: %s", got)
	}

	var names string
	if err := s.DB.QueryRow(ctx, "SELECT string_agg(name,',' ORDER BY repository_id) FROM project_repositories").Scan(&names); err != nil || names != "example/app,example/site,example/docs" {
		t.Fatal("names from GitHub", names, err)
	}

	// The project's own page: only who may manage repositories sees it, names only of what their own account opens.
	handler := core.Handler(s)
	call := func(want int, name, method, path, body string) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/projects/TST/repositories"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: HTTP %d, want %d: %s", method, path, res.Code, want, res.Body)
		}
		return res.Body.String()
	}
	user := github.UserTransport
	t.Cleanup(func() { github.UserTransport = user })
	github.UserTransport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/user/installations/13/repositories" {
			return user.RoundTrip(req)
		}
		body := `{"total_count":0,"repositories":[]}`
		if req.Header.Get("Authorization") == "Bearer owner" {
			body = `{"total_count":3,"repositories":[{"id":30,"full_name":"example/app"},{"id":31,"full_name":"example/site"},{"id":33,"full_name":"example/new"}]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	call(404, "colleague", "GET", "", "")
	// GitHub is named by its host's ID, and by its kind as before it had a row of its own.
	var gitHubHost string
	if err := s.DB.QueryRow(ctx, "SELECT id::text FROM code_hosts WHERE app AND kind='github'").Scan(&gitHubHost); err != nil {
		t.Fatal(err)
	}
	call(404, "colleague", "POST", "", `{"host":"github","repositoryId":33}`)
	got := call(200, "owner", "GET", "", "")
	for _, part := range []string{`"repositoryId":30,"name":"example/app","hidden":false,"state":"connected"`, `"repositoryId":32,"name":"","hidden":true`,
		`"key":"` + gitHubHost + `","name":"GitHub","kind":"github","linked":true`} {
		if !strings.Contains(got, part) {
			t.Fatalf("list: %s, missing %s", got, part)
		}
	}
	if got := call(200, "owner", "GET", "/choices?host=github", ""); got != `{"items":[{"id":33,"name":"example/new","addable":true}],"next":""}` {
		t.Fatal("choices", got)
	}
	call(404, "owner", "POST", "", `{"host":"github","repositoryId":99}`)
	call(204, "owner", "POST", "", `{"host":"github","repositoryId":33}`)
	if got := readable(); !slices.Equal(got, []int64{30, 31, 32, 33}) {
		t.Fatalf("added: %v", got)
	}
	call(200, "owner", "POST", "/remove", `{"host":"github","repositoryId":32}`)
	if got := states(); got != "30:connected 31:connected 33:connected" {
		t.Fatalf("removed: %s", got)
	}
}
