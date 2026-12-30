package database

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	projectsq "kam/internal/core/projects/queries"

	"kam/internal/integrations/github"

	"kam/internal/contracts/points/codehost"
	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/internal/database/migration"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGitHubDevelopment(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_GITHUB_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_GITHUB_DATABASE_URL to an empty test database")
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
	secret := []byte("github-webhook-fixture")
	exec("INSERT INTO github_settings(installation_id,encrypted_secret) VALUES (12,$1)",
		cipher.Seal(nil, nil, secret, github.SecretScope(app.SealScope, 12)))
	exec("INSERT INTO github_registered_apps(app_id,slug,owner_id,owner_login,owner_type,encrypted_credentials,active_installation_id) VALUES (5,'fixture',6,'example','Organization','x',12)")
	q := newTestQueries(db)
	people := map[string]uuid.UUID{}
	// Owner can read the private repository on GitHub. Colleague has the project but not the repository.
	for _, name := range []string{"owner", "colleague", "unlinked", "viewer", "outsider"} {
		id := uuid.New()
		people[name] = id
		exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,$2,$3,'member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,role FROM x", id, name+"@example.test", name)
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
		if name != "unlinked" {
			exec("INSERT INTO github_accounts(person_id,github_user_id,login,encrypted_token) VALUES ($1,$2,$3,$4)",
				id, len(people), name, cipher.Seal(nil, nil, []byte(`{"access_token":"`+name+`"}`), github.UserTokenScope(app.SealScope, id.String())))
		}
	}
	addGitHubCodeHostRows(ctx, t, db)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: people["owner"]})
	if err != nil {
		t.Fatal(err)
	}
	// TST lists repository 30, so mentions in it may link TST's items.
	exec("INSERT INTO project_repositories(project_id,host,repository_id,installation_id) VALUES ($1,(SELECT id::text FROM code_hosts WHERE app AND kind='github'),30,12)", project.ID)
	for name, role := range map[string]string{"colleague": "member", "unlinked": "member", "viewer": "viewer"} {
		exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,$3)", project.ID, people[name], role)
	}
	items := make([]uuid.UUID, 3)
	for i := range items {
		items[i] = uuid.New()
		exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,$3,'Item',id,$4 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1",
			items[i], project.ID, i+1, people["owner"])
	}

	githubDown := false
	t.Cleanup(func() { github.UserTransport = nil })
	github.UserTransport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		respond := func(status int, body string) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
		}
		token := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
		if githubDown {
			return respond(503, "")
		}
		if token != "owner" && token != "viewer" {
			return respond(404, "{}")
		}
		switch req.URL.Path {
		case "/repositories/30", "/repos/example/app":
			return respond(200, `{"id":30,"full_name":"example/app"}`)
		case "/repositories/30/issues/8":
			return respond(200, `{"id":8,"number":8,"title":"Served as an issue","state":"open","updated_at":"2026-12-01T00:00:00Z","pull_request":{}}`)
		// What reviewers said and how the checks went, read for an open pull request with the account of the viewer.
		case "/repositories/30/pulls/7":
			return respond(200, `{"number":7,"head":{"sha":"abc7"}}`)
		case "/repositories/30/pulls/7/reviews":
			return respond(200, `[{"user":{"login":"lee"},"state":"APPROVED"}]`)
		case "/repositories/30/commits/abc7/check-runs":
			return respond(200, `{"check_runs":[{"status":"in_progress"},{"status":"completed","conclusion":"success"}]}`)
		case "/repositories/30/pulls/8":
			return respond(200, `{"id":8,"number":8,"title":"Manual pull request","state":"open","draft":true,"updated_at":"2026-12-01T00:00:00Z"}`)
		case "/repos/example/app/pulls/8":
			return respond(200, `{"title":"Manual pull request","state":"open","draft":true,"user":{"login":"lee"}}`)
		// Branches and commits linked by hand. Repository 31 is not linked to the project.
		case "/repositories/30/commits/0123abc", "/repositories/30/commits/" + refCommit:
			return respond(200, `{"sha":"`+refCommit+`","commit":{"message":"Add the panel\n\nWith more"}}`)
		case "/repositories/30/branches/feature/panel":
			return respond(200, `{"name":"feature/panel"}`)
		case "/repos/example/other":
			return respond(200, `{"id":31,"full_name":"example/other"}`)
		case "/repositories/31/branches/main":
			return respond(200, `{"name":"main"}`)
		}
		return respond(404, "{}")
	})

	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	defer allOpen(t, &s)
	handler := core.Handler(s)
	deliver := func(want int, id uuid.UUID, event, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/github", strings.NewReader(body))
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte(body))
		req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
		req.Header.Set("X-GitHub-Event", event)
		req.Header.Set("X-GitHub-Delivery", id.String())
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("delivery: got %d, want %d", res.Code, want)
		}
	}
	pull := func(action, title, branch, updated, extra string) string {
		return `{"action":"` + action + `","installation":{"id":12},"repository":{"id":30},"pull_request":{"id":7,"number":7,"title":"` + title +
			`","body":null,"state":"open","updated_at":"` + updated + `","head":{"ref":"` + branch + `"}` + extra + `}}`
	}
	call := func(name, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/projects/TST/items/"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", s.Origin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	view := func(name string, item int) development {
		t.Helper()
		res := call(name, http.MethodGet, items[item].String()+"/development", "")
		if res.Code != 200 {
			t.Fatalf("development: HTTP %d %s", res.Code, res.Body)
		}
		return developmentAt(t, res.Body.Bytes(), "github")
	}
	want := func(result development, titles ...string) {
		t.Helper()
		got := []string{}
		for _, link := range result.Links {
			got = append(got, link.State+" "+link.Title)
		}
		if !slices.Equal(got, titles) {
			t.Fatalf("got links %q, want %q", got, titles)
		}
	}
	post := func(status int, name, path, body string) {
		t.Helper()
		if res := call(name, http.MethodPost, path, body); res.Code != status {
			t.Fatalf("%s POST %s: got %d, want %d", name, path, res.Code, status)
		}
	}

	// Mentions link nothing until a project manager turns that on for the repository.
	deliver(202, uuid.New(), "pull_request", pull("opened", "Add panel TST-1", "tst-2-panel", "2026-12-01T09:00:00Z", ""))
	want(view("owner", 0))
	linking := func(name string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/TST/repositories/linking",
			strings.NewReader(`{"host":"github","repositoryId":30,"linkPullRequests":true,"linkIssues":true}`))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", s.Origin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res.Code
	}
	if code := linking("colleague"); code != http.StatusNotFound {
		t.Fatalf("a member switched linking: HTTP %d", code)
	}
	if code := linking("owner"); code != http.StatusNoContent {
		t.Fatalf("the owner could not switch linking: HTTP %d", code)
	}

	first := uuid.New()
	deliver(202, first, "pull_request", pull("opened", "Add panel TST-1", "tst-2-panel", "2026-12-01T10:00:00Z", ""))
	deliver(204, first, "pull_request", pull("opened", "Changed TST-3", "tst-2-panel", "2026-12-01T11:00:00Z", ""))
	want(view("owner", 0), "open Add panel TST-1")
	want(view("owner", 1), "open Add panel TST-1")
	want(view("owner", 2))
	if link := view("owner", 0).Links[0]; link.URL != "https://github.com/example/app/pull/7" || link.Repository != "example/app" ||
		link.Progress == nil || *link.Progress != (codehost.Progress{Review: codehost.Approved, Checks: codehost.ChecksRunning}) {
		t.Fatalf("unexpected link %+v", link)
	}

	// GitHub is a code host with a row of its own at github.com, reached through the App, and what it sent is kept under
	// that row's ID. Its links keep the addresses they had.
	var hostID, address string
	if err := db.QueryRow(ctx, "SELECT id::text,address FROM code_hosts WHERE app AND kind='github'").Scan(&hostID, &address); err != nil || address != "https://github.com" {
		t.Fatalf("the GitHub host is at %q: %v", address, err)
	}
	var kept int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM code_host_objects WHERE host=$1 AND repository_id=30 AND number=7", hostID).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("the pull request is not kept under the GitHub host: %d %v", kept, err)
	}
	// The code-host job forgets what no item links to and no history names.
	exec("INSERT INTO code_host_objects(host,repository_id,kind,ref,title) VALUES ($1,30,'branch','unused','unused')", hostID)
	if _, err := codehosts.SweepCodeObjects(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM code_host_objects WHERE host=$1 AND repository_id=30 AND (number=7 OR ref='unused')", hostID).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("after the sweep %d are left: %v", kept, err)
	}
	// A pasted github.com link still previews, with the person's own account, and not for someone GitHub refuses.
	preview := func(name, typed string) codehosts.CodePreviewAnswer {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/code-preview", strings.NewReader(`{"url":"`+typed+`"}`))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", s.Origin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		var answer codehosts.CodePreviewAnswer
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &answer) != nil {
			t.Fatalf("preview: %d %s", res.Code, res.Body.String())
		}
		return answer
	}
	if got := preview("owner", "https://github.com/example/app/pull/8"); !got.Shown || got.HostKind != "github" || got.Host != "GitHub" ||
		got.Repository != "example/app" || got.Subject == nil || got.Subject.Title != "Manual pull request" || got.Subject.State != "draft" {
		t.Fatalf("a github.com link does not preview: %+v", got)
	}
	if got := preview("colleague", "https://github.com/example/app/pull/8"); got.Shown {
		t.Fatalf("someone GitHub refuses sees a preview: %+v", got)
	}

	boardLinks := func(name string) map[string][]codehosts.DevelopmentLink {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/TST/development", nil)
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		var result map[string][]codehosts.DevelopmentLink
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &result) != nil {
			t.Fatalf("board links: %d %s", res.Code, res.Body)
		}
		return result
	}
	if links := boardLinks("owner"); len(links) != 2 || len(links[items[0].String()]) != 1 {
		t.Fatalf("wrong board links: %+v", links)
	}
	for _, name := range []string{"unlinked", "colleague", "outsider"} {
		if len(boardLinks(name)) != 0 {
			t.Fatalf("leaked board links to %s", name)
		}
	}
	// Project access without repository access reveals nothing.
	for _, name := range []string{"colleague", "unlinked"} {
		res := call(name, http.MethodGet, items[0].String()+"/development", "")
		if res.Code != 200 || strings.Contains(res.Body.String(), "panel") || strings.Contains(res.Body.String(), `"number"`) {
			t.Fatalf("%s must not see private GitHub details: %d %s", name, res.Code, res.Body)
		}
	}
	if got := view("unlinked", 0); got.Status != "unlinked" || len(got.Hidden) != 1 || got.Hidden[0] != (codehosts.HiddenLink{Kind: "pull_request", Why: "unlinked"}) {
		t.Fatalf("got %+v", got)
	}
	if got := view("colleague", 0).Hidden; len(got) != 1 || got[0].Why != "denied" {
		t.Fatalf("colleague hidden %+v", got)
	}
	if got := view("owner", 0).Hidden; len(got) != 0 {
		t.Fatalf("owner hidden %+v", got)
	}
	want(view("outsider", 0))
	githubDown = true
	if len(boardLinks("owner")) != 0 {
		t.Fatal("unverified links on board")
	}
	if down := view("owner", 0); len(down.Links) != 0 || len(down.Activity) != 0 || !down.Unverified {
		t.Fatalf("links must stay hidden when access cannot be checked: %+v", down)
	}
	githubDown = false

	// A newer edit moves the link. An older event arriving late changes nothing.
	deliver(202, uuid.New(), "pull_request", pull("edited", "Panel TST-3 ghp_abcdefghijklmnopqrstuvwxyz0123", "tst-2-panel", "2026-12-01T12:00:00Z", `,"merged_at":"2026-12-01T12:00:00Z"`))
	deliver(202, uuid.New(), "pull_request", pull("edited", "Stale TST-1", "x", "2026-12-01T09:00:00Z", ""))
	want(view("owner", 0))
	want(view("owner", 1), "merged Panel TST-3 [secret removed]")
	want(view("owner", 2), "merged Panel TST-3 [secret removed]")

	if events := view("owner", 0).Activity; len(events) != 2 || events[0].Linked || !events[1].Linked || !events[0].Automatic || events[0].URL != "https://github.com/example/app/pull/7" {
		t.Fatalf("automatic activity: %+v", events)
	}
	if events := view("colleague", 0).Activity; len(events) != 0 {
		t.Fatalf("hidden repository activity: %+v", events)
	}
	remove := items[1].String() + "/development/remove"
	host := view("owner", 1).Links[0].Host
	post(422, "owner", remove, `{"repositoryId":30,"number":7}`)
	post(404, "viewer", remove, `{"host":"`+host+`","repositoryId":30,"number":7}`)
	post(204, "owner", remove, `{"host":"`+host+`","repositoryId":30,"number":7}`)
	deliver(202, uuid.New(), "pull_request", pull("edited", "Again TST-2", "x", "2026-12-01T13:00:00Z", ""))
	want(view("owner", 1))
	if len(boardLinks("owner")) != 0 {
		t.Fatal("removed links still on board")
	}

	manual := items[0].String() + "/development"
	post(422, "owner", manual, `{"url":"https://example.test/a/b/pull/8"}`)
	post(404, "viewer", manual, `{"url":"https://github.com/example/app/pull/8"}`)
	post(404, "outsider", manual, `{"url":"https://github.com/example/app/pull/8"}`)
	post(409, "unlinked", manual, `{"url":"https://github.com/example/app/pull/8"}`)
	post(422, "colleague", manual, `{"url":"https://github.com/example/app/pull/8"}`)
	post(422, "owner", manual, `{"url":"https://github.com/example/app/pull/99"}`)
	post(204, "owner", manual, `{"url":"https://github.com/example/app/issues/8"}`)
	want(view("owner", 0), "draft Manual pull request")
	if kind := view("owner", 0).Links[0].Kind; kind != "pull_request" {
		t.Fatalf("got kind %s", kind)
	}

	// Repeating either command should not add a second event.
	post(204, "owner", manual, `{"url":"https://github.com/example/app/issues/8"}`)
	for range 2 {
		post(204, "owner", manual+"/remove", `{"host":"`+host+`","repositoryId":30,"number":8}`)
	}
	if events := view("owner", 0).Activity; len(events) != 4 || events[0].Linked || !events[1].Linked || events[0].Automatic || events[0].Name == "" || events[1].Number != 8 {
		t.Fatalf("manual activity: %+v", events)
	}
	post(204, "owner", manual, `{"url":"https://github.com/example/app/issues/8"}`)
	if events := view("owner", 0).Activity; len(events) != 5 || !events[0].Linked {
		t.Fatalf("relink activity: %+v", events)
	}
	issue := func(action, updated string) string {
		return `{"action":"` + action + `","installation":{"id":12},"repository":{"id":30},"issue":{"id":9,"number":9,"title":"Bug TST-3","state":"closed","updated_at":"` + updated + `"}}`
	}
	deliver(202, uuid.New(), "issues", issue("closed", "2026-12-02T10:00:00Z"))
	want(view("owner", 2), "closed Bug TST-3")
	if events := view("owner", 2).Activity; len(events) == 0 || events[0].Kind != "issue" || events[0].URL != "https://github.com/example/app/issues/9" {
		t.Fatalf("issue activity: %+v", events)
	}
	deliver(202, uuid.New(), "issues", issue("deleted", "2026-12-02T11:00:00Z"))
	want(view("owner", 2))
	view2 := func(name string) development { return view(name, 2) }

	t.Run("refs by hand", func(t *testing.T) { testRefsByHand(t, items[2].String(), call, view2) })
	t.Run("done when merged", func(t *testing.T) { testDoneWhenMerged(t, db, handler, people, deliver) })
	t.Run("other hosts", func(t *testing.T) { testCodeHosts(t, s, handler, people, items) })
	t.Run("token refresh", func(t *testing.T) { testGitHubTokenRefresh(t, s) })
	t.Run("host bots", func(t *testing.T) { testHostBots(t, db, handler, people) })
	// Last, because the installation changes.
	t.Run("reinstall", func(t *testing.T) { testGitHubReinstall(t, s, people, string(secret), deliver) })
}
