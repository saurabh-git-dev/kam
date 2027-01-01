package database

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/discussions"
	hostservice "kam/internal/core/host"
	projectsq "kam/internal/core/projects/queries"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Disconnecting Slack keeps the workspace and what was linked to it; connecting another one removes that only on a yes.
func TestSlackKeepWorkspace(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_KEEP_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_KEEP_DATABASE_URL to an empty test database")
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
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	cipher := newSecretKey(t, fakeSecretKey)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(sql string, want int, args ...any) {
		t.Helper()
		var got int
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: want %d, got %d %v", sql, want, got, err)
		}
	}
	seal := func(token string) []byte {
		return cipher.Seal(nil, nil, []byte(token), slackprovider.TokenScope(app.SealScope))
	}
	q := newTestQueries(db)
	admin, member := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'admin@example.test','Casey','admin'),($2,'member@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", admin, member)
	if err := startTestSession(ctx, q, "admin", admin); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token,sealed_signing_secret) VALUES ('T123','Acme','B123',$1,$1)", seal("xoxb-acme"))
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','U1'),($2,'T123','U2')", admin, member)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: admin})
	if err != nil {
		t.Fatal(err)
	}
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, admin)
	var channel uuid.UUID
	link := func(key string) {
		t.Helper()
		if err := db.QueryRow(ctx, "INSERT INTO discussion_channels(kind,source,key) VALUES ('external','slack',$1) ON CONFLICT (source,workspace,key) WHERE source<>'' DO UPDATE SET key=excluded.key RETURNING id", key).Scan(&channel); err != nil {
			t.Fatal(err)
		}
		exec("INSERT INTO item_discussion_links(item_id,channel_id,thread_key,linked_by) VALUES ($1,$2,'1234567890.000001',$3)", item, channel, admin)
	}
	link("C123")
	exec("INSERT INTO item_subscriptions(item_id,channel_id,thread_key,comments,subscribed_by) VALUES ($1,$2,'1234567890.000001',false,$3)", item, channel, admin)

	posted := 0
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		body := `{"ok":true}`
		switch req.URL.Path {
		case "/api/auth.test":
			body = `{"ok":true,"team_id":"T123","team":"Acme","bot_id":"B123"}`
			if strings.HasSuffix(req.Header.Get("Authorization"), "xoxb-beta") {
				body = `{"ok":true,"team_id":"T999","team":"Beta","bot_id":"B999"}`
			}
		case "/api/chat.postMessage":
			posted++
			body = `{"ok":true,"ts":"1234567899.000001"}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.HostServices = hostservice.NewService(&s).Services
	defer allOpen(t, &s)
	handler := core.Handler(s)
	send := func(path, body string, status int, fragments ...string) {
		t.Helper()
		method := "POST"
		if path == "" && body == "" {
			method = "GET"
		}
		req := httptest.NewRequest(method, "/api/v1/integrations/slack"+path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "admin"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s: want %d, got %d %s", path, status, res.Code, res.Body)
		}
		for _, fragment := range fragments {
			if !strings.Contains(res.Body.String(), fragment) {
				t.Fatalf("%s: want %q in %s", path, fragment, res.Body)
			}
		}
	}
	posts := discussions.NewService(&s)
	change := func() {
		t.Helper()
		var activity int64
		if err := db.QueryRow(ctx, "INSERT INTO item_activities(item_id,actor_id,field,new_value) VALUES ($1,$2,'priority','high') RETURNING id", item, admin).Scan(&activity); err != nil {
			t.Fatal(err)
		}
		exec("INSERT INTO discussion_posts(item_id,channel_id,thread_key,activity_id,subscription_id,due_at) SELECT s.item_id,s.channel_id,s.thread_key,$3,s.id,now() FROM item_subscriptions s WHERE s.item_id=$1 AND s.channel_id=$2 ON CONFLICT (item_id,channel_id,thread_key,activity_id) DO UPDATE SET due_at=now()", item, channel, activity)
	}
	round := func() {
		t.Helper()
		if err := posts.DropUnconnected(ctx); err != nil {
			t.Fatal(err)
		}
		for {
			sent, err := posts.SendPosts(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !sent {
				return
			}
		}
	}

	// Disconnecting keeps the workspace, people's accounts and the linked threads, without its secrets.
	send("/disconnect", "{}", 204)
	count("SELECT count(*) FROM slack_workspace_connections WHERE team_id='T123' AND disconnected_at IS NOT NULL AND sealed_token IS NULL AND sealed_signing_secret IS NULL", 1)
	count("SELECT count(*) FROM slack_account_links", 2)
	count("SELECT count(*) FROM item_subscriptions WHERE stopped_at IS NULL", 1)
	send("", "", 200, `"connected":false`, `"kept":{"teamName":"Acme","threads":1,"accounts":2}`)
	send("/verify", "{}", 404)

	// What is due while it is disconnected is dropped; updates stay on and nothing of it is posted later.
	change()
	round()
	count("SELECT count(*) FROM discussion_posts", 0)
	count("SELECT count(*) FROM item_subscriptions WHERE stopped_at IS NULL", 1)

	// The same workspace comes back with everything that was linked to it.
	send("", `{"botToken":"xoxb-acme"}`, 204)
	send("", "", 200, `"connected":true`, `"teamName":"Acme"`)
	count("SELECT count(*) FROM slack_account_links", 2)
	round()
	if posted != 0 {
		t.Fatalf("nothing of the time it was disconnected is posted, got %d", posted)
	}
	change()
	round()
	if posted != 1 {
		t.Fatalf("a new change is posted after connecting again, got %d", posted)
	}

	// Another workspace is refused with what replacing would remove, and replaces it only on a yes.
	send("/disconnect", "{}", 204)
	send("", `{"botToken":"xoxb-beta"}`, 409, `"workspaceChange":{"keptTeam":"Acme","newTeam":"Beta","threads":1,"accounts":2}`)
	count("SELECT count(*) FROM slack_workspace_connections WHERE team_id='T123'", 1)
	send("", `{"botToken":"xoxb-beta","replace":true}`, 204)
	count("SELECT count(*) FROM slack_workspace_connections WHERE team_id='T999' AND disconnected_at IS NULL", 1)
	count("SELECT count(*) FROM slack_account_links", 0)
	// The channel holds what kam posted in it, so it is archived with its link to the work item, and nothing more is
	// posted there.
	count("SELECT count(*) FROM discussion_channels WHERE archived_at IS NOT NULL AND unreachable_at IS NOT NULL AND sync='off'", 1)
	count("SELECT count(*) FROM item_discussion_links", 1)
	count("SELECT count(*) FROM item_subscriptions WHERE stopped_at IS NULL", 1)
	count("SELECT count(*) FROM discussion_posts WHERE sent_at IS NULL", 0)

	// An app installed in another workspace waits, and connects only when the admin says to replace the one kept.
	send("/disconnect", "{}", 204)
	hold := func() {
		exec(`INSERT INTO slack_pending_apps(app_id,client_id,sealed_client_secret,sealed_signing_secret,team_id,team_name,bot_id,sealed_token)
 VALUES ('A1','1.2',$1,$1,'T777','Gamma','B777',$1) ON CONFLICT(one) DO UPDATE SET team_id='T777',team_name='Gamma',bot_id='B777',sealed_token=$1`, seal("xoxb-gamma"))
	}
	hold()
	send("", "", 200, `"held":{"keptTeam":"Beta","newTeam":"Gamma","threads":0,"accounts":0}`)
	send("/replace", `{"replace":false}`, 204)
	count("SELECT count(*) FROM slack_pending_apps WHERE sealed_token IS NULL", 1)
	send("/replace", `{"replace":true}`, 409)
	hold()
	send("/replace", `{"replace":true}`, 204)
	count("SELECT count(*) FROM slack_workspace_connections WHERE team_id='T777' AND disconnected_at IS NULL AND sealed_signing_secret IS NOT NULL", 1)
	count("SELECT count(*) FROM slack_sign_in_configs", 1)
	count("SELECT count(*) FROM slack_pending_apps", 0)

	// Removing Slack data removes the workspace with what was linked to it.
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T777','U1')", admin)
	link("C777")
	send("/disconnect", "{}", 204)
	send("/remove", "{}", 204)
	count("SELECT count(*) FROM slack_workspace_connections", 0)
	count("SELECT count(*) FROM slack_account_links", 0)
	// A channel without stored messages went with it; the archived one stays, and nothing is posted there.
	count("SELECT count(*) FROM discussion_channels c WHERE NOT EXISTS(SELECT 1 FROM discussion_messages m WHERE m.channel_id=c.id)", 0)
	count("SELECT count(*) FROM discussion_channels WHERE archived_at IS NULL", 0)
	count("SELECT count(*) FROM item_subscriptions WHERE stopped_at IS NULL", 1)
	count("SELECT count(*) FROM discussion_posts WHERE sent_at IS NULL", 0)
	send("", "", 200, `"connected":false`)
}
