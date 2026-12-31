package database

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	hostq "kam/internal/core/host/queries"
	projectsq "kam/internal/core/projects/queries"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/discussions"
	hostservice "kam/internal/core/host"
	pilotservice "kam/internal/core/pilot"
	"kam/internal/integrations/all"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSlackThreadPosts(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_THREADS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_THREADS_DATABASE_URL to an empty test database")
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
	q := newTestQueries(db)
	owner, outsider, viewer := uuid.New(), uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','member'),($2,'outsider@example.test','Robin','member'),($3,'viewer@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, outsider, viewer)
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token) VALUES ('T123','Test','B123',$1)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)))
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','U1'),($2,'T123','U2'),($3,'T123','U3')", owner, outsider, viewer)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'viewer')", project.ID, outsider, viewer)
	for name, id := range map[string]uuid.UUID{"owner": owner, "outsider": outsider, "viewer": viewer} {
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
	}
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix <!channel> login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	var thread int64
	if err := db.QueryRow(ctx, `WITH channel AS (INSERT INTO discussion_channels(kind,source,key) VALUES ('external','slack','C123') RETURNING id)
 INSERT INTO item_discussion_links(item_id,channel_id,thread_key,linked_by) SELECT $1,id,'1234567890.000001',$2 FROM channel RETURNING id`, item, owner).Scan(&thread); err != nil {
		t.Fatal(err)
	}
	state := func(group string) string {
		var id string
		if err := db.QueryRow(ctx, "SELECT id::text FROM project_states WHERE project_id=$1 AND state_group=$2", project.ID, group).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	change := func(field, value string) int64 {
		t.Helper()
		var id int64
		if field == "comment" {
			if err := db.QueryRow(ctx, addComment, item, owner, value).Scan(&id); err != nil {
				t.Fatal(err)
			}
			return id
		}
		if err := db.QueryRow(ctx, "INSERT INTO item_activities(item_id,actor_id,field,new_value,old_value) VALUES ($1,$2,$3,$4,(SELECT new_value FROM item_activities WHERE item_id=$1 AND field=$3 ORDER BY id DESC LIMIT 1)) RETURNING id", item, owner, field, value).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	member, fail := "false", ""
	posted := 0
	var posts []string
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		body := `{"ok":true}`
		switch req.URL.Path {
		case "/api/users.info":
			body = `{"ok":true,"user":{"id":"` + req.URL.Query().Get("user") + `"}}`
		case "/api/users.conversations":
			body = `{"ok":true,"channels":[]}`
			if user := req.URL.Query().Get("user"); user == "U1" || user == "U3" {
				body = `{"ok":true,"channels":[{"id":"C123"}]}`
			}
		case "/api/conversations.info":
			body = `{"ok":true,"channel":{"id":"C123","name":"general","is_private":true,"is_member":` + member + `}}`
		case "/api/chat.postMessage":
			if fail == "invalid_blocks" {
				if payload, _ := io.ReadAll(req.Body); !strings.Contains(string(payload), `"blocks"`) {
					posts = append(posts, string(payload))
					break
				}
			}
			if fail != "" {
				body = `{"ok":false,"error":"` + fail + `"}`
				break
			}
			payload, _ := io.ReadAll(req.Body)
			posts = append(posts, string(payload))
			posted++
			body = fmt.Sprintf(`{"ok":true,"ts":"1234567899.%06d"}`, posted)
		default:
			t.Errorf("unexpected API call %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.HostServices = hostservice.NewService(&s).Services
	s.Cores = map[string]func(string) any{pilotpoint.Surfaces.Name: pilotservice.NewService(&s).Core}
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	defer allOpen(t, &s)
	handler := core.Handler(s)
	send := func(session, method, path, body string, status int, fragment string) {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/projects/TST/items/"+item.String()+strings.Replace("/slack-threads"+path, "/slack-threads/..", "", 1), strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: session})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status || !strings.Contains(res.Body.String(), fragment) {
			t.Fatalf("want %d and %q, got %d %s", status, fragment, res.Code, res.Body)
		}
	}
	run := func(want int) string {
		t.Helper()
		exec("UPDATE discussion_posts SET due_at=now() WHERE sent_at IS NULL")
		posts = nil
		for {
			sent, err := discussions.NewService(&s).SendPosts(ctx)
			if err != nil && fail == "" {
				t.Fatal(err)
			}
			if !sent {
				break
			}
		}
		if len(posts) != want {
			t.Fatalf("want %d posts, got %d: %s", want, len(posts), posts)
		}
		return strings.Join(posts, "\n")
	}
	one := "/" + strconv.FormatInt(thread, 10)
	// The thread's updates are a subscription of the item, which core keeps.
	subscriptions := "/../subscriptions"
	// The item's links are core's to list and remove, for the members of the channel that core knows of.
	links := "/../discussion-links"
	updatesOn := `{"linkId":` + strconv.FormatInt(thread, 10) + `}`
	updatesOff := func() {
		t.Helper()
		var id int64
		if err := db.QueryRow(ctx, "SELECT id FROM item_subscriptions WHERE item_id=$1", item).Scan(&id); err != nil {
			t.Fatal(err)
		}
		send("owner", "POST", subscriptions+"/"+strconv.FormatInt(id, 10)+"/remove", `{}`, 204, "")
	}

	// Nothing is posted until someone who can edit and is in the channel turns it on.
	change("state", state("started"))
	run(0)
	send("viewer", "POST", subscriptions, updatesOn, 404, "")
	send("owner", "POST", subscriptions, `{}`, 422, "")
	send("owner", "POST", subscriptions, `{"linkId":999999}`, 404, "")
	send("owner", "POST", subscriptions, updatesOn, 204, "")
	member = "true"
	exec("UPDATE discussion_channels SET name='general' WHERE key='C123'")
	exec("INSERT INTO discussion_members(channel_id,person_id) SELECT id,$1 FROM discussion_channels WHERE key='C123'", owner)
	send("owner", "GET", links, "", 200, `"updates":true`)
	send("owner", "GET", subscriptions, "", 200, `"thread":true,"linkId":`+strconv.FormatInt(thread, 10)+`,"comments":false,"subscribedBy":"Casey"`)
	send("owner", "GET", "/..", "", 200, `"subscriptions":1`)
	send("owner", "GET", links, "", 200, `"member":true,"channelId":"`)
	send("owner", "GET", links, "", 200, `"channelName":"general","thread":"1234567890.000001","url":"https://app.slack.com/archives/C123/p1234567890000001`)
	send("owner", "GET", links, "", 200, `"linkedBy":"Casey"`)
	// Who is not in the channel sees that something is linked, and nothing of it, though they may read the item.
	send("outsider", "GET", links, "", 200, `"member":false,"channelId":null,"channelName":"","thread":"","url":""`)

	private := change("comment", "Internal note")
	change("priority", "urgent")
	run(0)
	change("state", state("started"))
	change("state", state("completed"))
	change("assignee", viewer.String())
	post := run(1)
	for _, expected := range []string{`"thread_ts":"1234567890.000001"`, "Casey changed the status from In Progress to Completed; Casey assigned this to Jordan", `"style":{"bold":true},"text":"Casey"`, `"color":"blue","text":"🚧 In Progress"`, `"color":"green","text":"✅ Completed"`, "&lt;!channel"} {
		if !strings.Contains(strings.ReplaceAll(post, "\\u0026", "&"), expected) {
			t.Fatalf("post missing %q: %s", expected, post)
		}
	}
	for _, hidden := range []string{"Internal note", "urgent"} {
		if strings.Contains(post, hidden) {
			t.Fatalf("post must not include %q: %s", hidden, post)
		}
	}

	// Comments stay in kam until someone shares one, and only once per thread.
	share := `{"commentId":` + strconv.FormatInt(private, 10) + `}`
	send("viewer", "POST", one+"/share", share, 404, "")
	send("owner", "POST", one+"/share", share, 204, "")
	if !strings.Contains(run(1), "Internal note") {
		t.Fatal("shared comment missing")
	}
	send("owner", "POST", one+"/share", share, 409, "already shared")
	// The copy can be opened in Slack, but only by people who are in the channel.
	var shared string
	if err := db.QueryRow(ctx, "SELECT message_ts FROM slack_comment_messages WHERE comment_id=$1", private).Scan(&shared); err != nil {
		t.Fatal(err)
	}
	messages := "/../slack-messages"
	send("owner", "GET", messages, "", 200, `"url":"https://app.slack.com/archives/C123/p`+strings.ReplaceAll(shared, ".", "")+`?cid=C123\u0026thread_ts=1234567890.000001"`)
	send("outsider", "GET", messages, "", 200, `[]`)
	send("owner", "GET", links, "", 200, `"shared":[`+strconv.FormatInt(private, 10)+`]`)
	run(0)

	// Updates stop when the person who turned them on loses access, or Pilot is removed from the channel.
	exec("UPDATE project_members SET role='viewer' WHERE person_id=$1", owner)
	change("state", state("started"))
	run(0)
	exec("UPDATE project_members SET role='admin' WHERE person_id=$1", owner)
	change("state", state("completed"))
	fail = "not_in_channel"
	run(0)
	fail = ""
	send("owner", "GET", links, "", 200, `"updates":false`)
	change("state", state("started"))
	run(0)

	send("owner", "POST", subscriptions, updatesOn, 204, "")
	change("state", state("completed"))
	updatesOff()
	run(0)

	// A layout Slack refuses still arrives as plain text.
	send("owner", "POST", subscriptions, updatesOn, 204, "")
	change("assignee", owner.String())
	fail = "invalid_blocks"
	if !strings.Contains(run(1), "Casey took this on") {
		t.Fatal("plain update missing")
	}
	fail = ""

	change("state", state("started"))
	send("viewer", "POST", links+one+"/remove", `{}`, 404, "")
	send("owner", "POST", links+one+"/remove", `{}`, 204, "")
	send("owner", "POST", links+one+"/remove", `{}`, 404, "")
	send("owner", "GET", links, "", 200, emptyList)
	run(0)

	// A reminder is not work on the item: it moves nothing up the Slack list and is never its latest activity.
	other := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,2,'Other work',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", other, project.ID, owner)
	exec("UPDATE item_activities SET created_at=now()-interval '2 hours' WHERE item_id=$1", item)
	exec(addComments("SELECT $1::uuid AS item_id,$2::uuid AS author,'Latest work' AS body,now()-interval '1 hour' AS at"), item, owner)
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value,created_at) VALUES ($1,$2,'state',$3,now()-interval '30 minutes')", other, owner, state("started"))
	exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value,created_at) VALUES ($1,pilot(),'reminder','due','2026-01-01',now())", item)
	found, err := q.SearchItems(ctx, hostq.SearchItemsParams{Actor: owner, Search: "TST-1"})
	if err != nil || len(found) != 1 || found[0].ActivityField != "comment" || found[0].ActivityAuthor != "Casey" {
		t.Fatalf("the latest activity is the comment before the reminder: %v %+v", err, found)
	}
	listed, err := q.ListWorkItems(ctx, hostq.ListWorkItemsParams{Actor: owner})
	if err != nil || len(listed) < 2 || listed[0].Number != 2 {
		t.Fatalf("a reminder does not move an item up: %v %+v", err, listed)
	}
}
