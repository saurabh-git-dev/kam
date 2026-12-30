package database

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/database/migration"
	"kam/internal/integrations/github"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Core keeps GitHub's site and people's logins there as GitHub's app and accounts change: registering the app,
// installing and uninstalling it, linking, relinking and unlinking an account, deleting a person and replacing the app.
func TestGitHubCodeHostInCore(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_GITHUB_CODE_HOST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_GITHUB_CODE_HOST_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var initialized bool
	if err := db.QueryRow(ctx, "SELECT to_regclass('people') IS NOT NULL").Scan(&initialized); err != nil || initialized {
		t.Fatalf("need an empty test database: %v", err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	cipher := newSecretKey(t, fakeSecretKey)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string, args ...any) string {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, "SELECT coalesce(("+sql+")::text,'none')", args...).Scan(&got); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return got
	}
	want := func(sql, expected string, args ...any) {
		t.Helper()
		if got := text(sql, args...); got != expected {
			t.Fatalf("%s: want %s, got %s", sql, expected, got)
		}
	}
	q := newTestQueries(db)
	admin, member, harper := uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name,role) AS (VALUES ($1::uuid,'admin@example.test','Casey','admin'),($2,'member@example.test','Jordan','member'),
 ($3,'harper@example.test','Harper','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x)
 INSERT INTO person_roles(person_id,role) SELECT id,role FROM x`, admin, member, harper)
	for token, person := range map[string]uuid.UUID{"admin": admin, "member": member, "harper": harper} {
		if err := startTestSession(ctx, q, token, person); err != nil {
			t.Fatal(err)
		}
	}

	// GitHub: the owner of the app, the app made from each manifest code, and the person each user token belongs to.
	const webhookSecret = "github-webhook-secret-for-the-app-0123"
	apps := map[string]int64{"first": 5, "second": 7}
	login := "jordan"
	respond := func(status int, body string) (*http.Response, error) {
		header := http.Header{"Content-Type": {"application/json"}}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	registration := github.RegistrationClient.Transport
	t.Cleanup(func() { github.RegistrationClient.Transport = registration })
	github.RegistrationClient.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		switch path := req.URL.Path; {
		case path == "/users/acme":
			return respond(200, `{"id":6,"login":"acme","type":"Organization"}`)
		case strings.HasPrefix(path, "/app-manifests/") && strings.HasSuffix(path, "/conversions"):
			id := apps[strings.Split(path, "/")[2]]
			body, _ := json.Marshal(map[string]any{"id": id, "slug": "kam-app", "owner": map[string]any{"id": 6, "login": "acme", "type": "Organization"},
				"webhook_secret": webhookSecret, "pem": "pem", "client_id": "Iv1.client", "client_secret": "client-secret"})
			return respond(201, string(body))
		}
		return respond(404, "{}")
	})
	user := github.UserTransport
	t.Cleanup(func() { github.UserTransport = user })
	github.UserTransport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/login/oauth/access_token":
			return respond(200, `{"access_token":"token-`+login+`","token_type":"bearer"}`)
		case "/user":
			return respond(200, `{"id":40,"login":"`+login+`"}`)
		}
		return respond(404, "{}")
	})

	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	defer allOpen(t, &s)
	handler := core.Handler(s)
	call := func(who, method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: who})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, status, res.Code, res.Body)
		}
		return res
	}
	// stateOf reads the state from an address that kam sends the browser to.
	stateOf := func(res *httptest.ResponseRecorder, field string) string {
		t.Helper()
		var answer map[string]any
		if err := json.Unmarshal(res.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		address, err := url.Parse(answer[field].(string))
		if err != nil {
			t.Fatal(err)
		}
		return address.Query().Get("state")
	}
	const integration = "/api/v1/integrations/github"
	register := func(code string, replace bool) {
		t.Helper()
		body := `{"organization":"acme","appName":"kam"}`
		if replace {
			body = `{"organization":"acme","appName":"kam","replace":true}`
		}
		state := stateOf(call("admin", "POST", integration+"/registration", body, 200), "action")
		res := call("admin", "GET", integration+"/registration/callback?code="+code+"&state="+url.QueryEscape(state), "", 303)
		if location := res.Header().Get("Location"); strings.Contains(location, "githubSetup=") {
			t.Fatalf("registering the app failed: %s", location)
		}
	}
	deliver := func(action string, installation int) {
		t.Helper()
		body := `{"action":"` + action + `","installation":{"id":` + strconv.Itoa(installation) + `,"app_id":5,"account":{"id":6},"permissions":{"issues":"read"}},"repositories":[]}`
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", strings.NewReader(body))
		mac := hmac.New(sha256.New, []byte(webhookSecret))
		mac.Write([]byte(body))
		req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		req.Header.Set("X-GitHub-Event", "installation")
		req.Header.Set("X-GitHub-Delivery", uuid.NewString())
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 204 {
			t.Fatalf("installation %s: want 204, got %d %s", action, res.Code, res.Body)
		}
	}
	link := func(who, as string) {
		t.Helper()
		login = as
		state := stateOf(call(who, "POST", integration+"/account/authorize", `{}`, 200), "authorizeURL")
		res := call(who, "GET", integration+"/account/callback?code=code-1&state="+url.QueryEscape(state), "", 303)
		if location := res.Header().Get("Location"); strings.Contains(location, "githubAccount=failed") {
			t.Fatalf("linking %s failed: %s", who, location)
		}
	}
	const site = "SELECT name||' '||coalesce(installation_id::text,'-')||' '||(address=(SELECT address FROM github_registered_apps)) FROM code_host_apps WHERE kind='github'"
	loginOf := func(person uuid.UUID) string {
		return "SELECT login FROM code_host_logins WHERE site='github' AND person_id='" + person.String() + "'"
	}

	// Registering the app makes the site, with no installation yet; installing and uninstalling it follow.
	want(site, "none")
	register("first", false)
	want(site, "GitHub - true")
	deliver("created", 12)
	want(site, "GitHub 12 true")
	deliver("deleted", 12)
	want(site, "GitHub - true")
	deliver("created", 13)
	want(site, "GitHub 13 true")

	// Linking an account records the login; linking again with another login changes it; unlinking removes it.
	link("member", "jordan")
	want(loginOf(member), "jordan")
	link("member", "jordan-new")
	want(loginOf(member), "jordan-new")
	call("member", "POST", integration+"/account/unlink", "", 204)
	want(loginOf(member), "none")

	// Deleting a person removes their login.
	link("harper", "harper")
	want(loginOf(harper), "harper")
	exec("UPDATE people SET active=false WHERE id=$1", harper)
	exec("INSERT INTO role_permissions(kind,role,permission) VALUES ('instance','admin','people.delete') ON CONFLICT DO NOTHING")
	call("admin", "POST", "/api/settings/people/"+harper.String()+"/delete", "", 204)
	want(loginOf(harper), "none")

	// Replacing the app removes every account linked through the old one, and the new app has no installation yet.
	link("member", "jordan")
	want(loginOf(member), "jordan")
	register("second", true)
	want("SELECT count(*) FROM github_accounts", "0")
	want("SELECT count(*) FROM code_host_logins WHERE site='github'", "0")
	want(site, "GitHub - true")
}
