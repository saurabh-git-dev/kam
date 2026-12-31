package database

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	slackapp "kam/deploy/slack"
	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/discussions"
	hostservice "kam/internal/core/host"
	pilotservice "kam/internal/core/pilot"
	projectsq "kam/internal/core/projects/queries"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestSlackSubscriptions subscribes a work item to Slack channels, with the command in a channel and from the web
// app, and follows its card and the replies under it.
func TestSlackSubscriptions(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_SUBSCRIPTIONS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_SUBSCRIPTIONS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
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
	text := func(sql string, args ...any) string {
		t.Helper()
		var value string
		if err := db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	// The owner and the colleague may edit the item, the viewer may read it, and the stranger is in no project. All but
	// the colleague have a Slack account.
	owner, colleague, viewer, stranger := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec("WITH x(id,email,name) AS (VALUES ($1::uuid,'owner@example.test','Casey'),($2,'colleague@example.test','Robin'),($3,'viewer@example.test','Jordan'),($4,'stranger@example.test','Sam')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x", owner, colleague, viewer, stranger)
	secret := []byte("slack-signing-fixture")
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token,sealed_signing_secret) VALUES ('T123','Test','B123',$1,$2)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)), cipher.Seal(nil, nil, secret, slackprovider.SigningScope(app.SealScope)))
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','UOWNER'),($2,'T123','UVIEWER'),($3,'T123','USTRANGER')", owner, viewer, stranger)
	q := newTestQueries(db)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'viewer')", project.ID, colleague, viewer)
	for name, id := range map[string]uuid.UUID{"owner": owner, "colleague": colleague, "viewer": viewer} {
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
	}
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value) VALUES ($1,$2,'created','Fix login')", item, owner)

	slack := &fakes.Slack{Channels: []fakes.SlackChannel{
		{ID: "CDESIGN", Name: "design", BotIn: true},
		{ID: "CFINANCE", Name: "finance", Private: true, BotIn: true, Members: []string{"UOWNER"}},
		{ID: "CRANDOM", Name: "random"},
	}}
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = slack.Client()
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.HostServices = hostservice.NewService(&s).Services
	s.Cores = map[string]func(string) any{pilotpoint.Surfaces.Name: pilotservice.NewService(&s).Core}
	defer allOpen(t, &s)
	handler := core.Handler(s)
	// call asks for an address of the item as a person signed in to the web app.
	call := func(session, method, path, body string, status int, fragment string) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/projects/TST/items/"+item.String()+path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: session})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status || !strings.Contains(res.Body.String(), fragment) {
			t.Fatalf("%s %s: want %d and %q, got %d %s", method, path, status, fragment, res.Code, res.Body)
		}
		return res.Body.String()
	}
	// fromSlack sends what Slack sends: the slash command typed in a channel, or the press of a button.
	fromSlack := func(path string, form url.Values, fragment string) string {
		t.Helper()
		body := form.Encode()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/"+path, strings.NewReader(body))
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte("v0:" + timestamp + ":" + body))
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 200 || !strings.Contains(res.Body.String(), fragment) {
			t.Fatalf("%s %v: want %q, got %d %s", path, form, fragment, res.Code, res.Body)
		}
		return res.Body.String()
	}
	command := func(member, channel, words, fragment string) string {
		t.Helper()
		return fromSlack("commands", url.Values{"command": {slackapp.DefaultCommand}, "team_id": {"T123"}, "user_id": {member}, "channel_id": {channel}, "text": {words}}, fragment)
	}
	// run sends what waits, and gives the messages Slack got for it.
	run := func(want int) []fakes.SlackPost {
		t.Helper()
		exec("UPDATE discussion_posts SET due_at=now() WHERE sent_at IS NULL")
		before := len(slack.Posts)
		for {
			sent, err := discussions.NewService(&s).SendPosts(ctx)
			if err != nil && slack.Fail == "" {
				t.Fatal(err)
			}
			if !sent {
				break
			}
		}
		if got := slack.Posts[before:]; len(got) != want {
			t.Fatalf("want %d messages, got %+v", want, got)
		}
		return slack.Posts[before:]
	}
	subscriptions := func() int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM item_subscriptions").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// The command subscribes the channel it was typed in, for someone with an account who may edit the item, and only
	// where kam's app is.
	command("UOWNER", "CRANDOM", "subscribe TST-1", "/invite")
	command("UVIEWER", "CDESIGN", "subscribe TST-1", "only for a work item you can edit")
	command("USTRANGER", "CDESIGN", "subscribe TST-1", "only for a work item you can edit")
	command("UNOBODY", "CDESIGN", "subscribe TST-1", "Connect your kam account")
	command("UOWNER", "CDESIGN", "subscribe", "subscribe ATL-42")
	if subscriptions() != 0 {
		t.Fatal("a refused command subscribes nothing")
	}
	command("UOWNER", "CDESIGN", "subscribe tst-1", "posted here from now on")
	command("UOWNER", "CDESIGN", "subscribe TST-1", "already posted here")
	command("UOWNER", "CDESIGN", "help", "subscribe ATL-42")

	// The card is posted once. It says who turned the updates on, and has Details and the link to kam.
	card := run(1)[0]
	if card.Method != "chat.postMessage" || card.Channel != "CDESIGN" || card.Thread != "" {
		t.Fatalf("the card is a message of the channel: %+v", card)
	}
	for _, expected := range []string{"TST-1 · Fix login", "Updates turned on by Casey", `"action_id":"pilot_details"`, "Open in kam", "*Casey* created this work item"} {
		if !strings.Contains(card.Body, expected) {
			t.Fatalf("the card misses %q: %s", expected, card.Body)
		}
	}
	if got := text("SELECT p.kind||' '||p.key||' '||p.workspace FROM discussion_messages m JOIN discussion_people p ON p.id=m.author_id WHERE m.key=$1 AND m.item_id=$2", card.TS, item); got != "self B123 T123" {
		t.Fatalf("the card is kept as written by kam's app: %q", got)
	}

	// A status change and a comment change the card in place, and are a reply under it.
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value) SELECT $1,$2,'state',id::text FROM project_states WHERE project_id=$3 AND state_group='started'", item, owner, project.ID)
	exec(addComment, item, owner, "Tested on Friday")
	posts := run(2)
	if posts[0].Method != "chat.update" || posts[0].TS != card.TS || !strings.Contains(posts[0].Body, "*Casey* commented") || strings.Contains(posts[0].Body, "Tested on Friday") {
		t.Fatalf("the card is changed in place, without the comment's text: %+v", posts[0])
	}
	if posts[1].Method != "chat.postMessage" || posts[1].Thread != card.TS || !strings.Contains(posts[1].Body, "changed the status") || !strings.Contains(posts[1].Body, "Tested on Friday") {
		t.Fatalf("the changes are a reply under the card: %+v", posts[1])
	}

	// The channel's items are listed for who may read them.
	command("UOWNER", "CDESIGN", "subscriptions", "1 work item posts its changes here")
	command("UVIEWER", "CDESIGN", "subscriptions", "TST-1 · Fix login")
	command("USTRANGER", "CDESIGN", "subscriptions", "No work item you can open")

	// Details opens for the person who presses it, with their own rights; anyone else is told why not, alone.
	press := func(member string) string {
		t.Helper()
		before := len(slack.Views)
		payload := `{"type":"block_actions","trigger_id":"trigger","team":{"id":"T123"},"user":{"id":"` + member + `"},"channel":{"id":"CDESIGN"},"container":{"type":"message"},"actions":[{"action_id":"pilot_details","value":"TST-1"}]}`
		fromSlack("interactions", url.Values{"payload": {payload}}, "")
		if len(slack.Views) != before+1 {
			t.Fatalf("pressing Details as %s opens one view, got %d", member, len(slack.Views)-before)
		}
		return slack.Views[before]
	}
	for member, expected := range map[string]string{"UVIEWER": "Work item details", "USTRANGER": "unavailable or you don't have", "UNOBODY": "Link your Slack account"} {
		if got := press(member); !strings.Contains(got, expected) {
			t.Fatalf("Details for %s misses %q: %s", member, expected, got)
		}
	}

	// The web app offers the channels kam's app is in: every public one, and a private one to its members.
	call("viewer", "GET", "/subscription-places", "", 404, "")
	if got := call("owner", "GET", "/subscription-places", "", 200, `{"source":"slack","key":"CFINANCE","name":"finance","private":true}`); strings.Contains(got, "CDESIGN") || strings.Contains(got, "CRANDOM") {
		t.Fatalf("the place the item has, and a channel without kam's app, are not offered: %s", got)
	}
	exec("DELETE FROM item_subscriptions")
	if got := call("colleague", "GET", "/subscription-places", "", 200, `{"source":"slack","key":"CDESIGN","name":"design","private":false}`); strings.Contains(got, "CFINANCE") {
		t.Fatalf("a private channel is offered to its members only: %s", got)
	}
	call("viewer", "POST", "/subscriptions", `{"source":"slack","channel":"CDESIGN","comments":true}`, 404, "")
	call("colleague", "POST", "/subscriptions", `{"source":"slack","channel":"CFINANCE","comments":true}`, 409, "can no longer be chosen")
	call("owner", "POST", "/subscriptions", `{"source":"slack","channel":"CRANDOM","comments":true}`, 409, "can no longer be chosen")
	call("owner", "POST", "/subscriptions", `{"source":"slack","channel":"CFINANCE","comments":true}`, 204, "")
	if got := text("SELECT workspace||' '||name||' '||sync FROM discussion_channels WHERE key='CFINANCE'"); got != "T123 finance off" {
		t.Fatalf("the channel is kept by its name, with nothing read from it: %q", got)
	}
	card = run(1)[0]
	id := text("SELECT id::text FROM item_subscriptions")

	// Who is not in the channel reads no name. The comments are turned off without a new card.
	call("viewer", "GET", "/subscriptions", "", 200, `"channel":"","member":false,"channelId":null,"url":"","thread":false,"linkId":null,"comments":true,"subscribedBy":"Casey"`)
	exec("INSERT INTO discussion_members(channel_id,person_id) SELECT id,$1 FROM discussion_channels WHERE key='CFINANCE'", owner)
	call("owner", "GET", "/subscriptions", "", 200, `"connected":true,"items":[{"id":`+id+`,"source":"slack","channel":"finance","member":true`)
	call("owner", "GET", "/subscriptions", "", 200, `"url":"https://app.slack.com/archives/CFINANCE/p`)
	call("viewer", "POST", "/subscriptions/"+id, `{"comments":false}`, 404, "")
	call("owner", "POST", "/subscriptions/"+id, `{}`, 422, "")
	call("owner", "POST", "/subscriptions/"+id, `{"comments":false}`, 204, "")
	exec(addComment, item, owner, "Only in kam")
	run(0)

	// Paused: nothing is posted for who may no longer edit the item, until a colleague posts as themself.
	exec("UPDATE project_members SET role='viewer' WHERE person_id=$1", owner)
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value) VALUES ($1,$2,'priority','high')", item, colleague)
	run(0)
	call("colleague", "GET", "/subscriptions", "", 200, `"paused":true`)
	call("viewer", "POST", "/subscriptions/"+id+"/take-over", "", 404, "")
	call("colleague", "POST", "/subscriptions/"+id+"/take-over", "", 204, "")
	if posts = run(1); posts[0].Method != "chat.update" || posts[0].TS != card.TS || !strings.Contains(posts[0].Body, "Updates turned on by Robin") {
		t.Fatalf("taking over keeps the card: %+v", posts)
	}
	call("colleague", "GET", "/subscriptions", "", 200, `"paused":false`)
	exec("UPDATE project_members SET role='admin' WHERE person_id=$1", owner)

	// Stopped: Slack takes no more posts there.
	slack.Fail = "not_in_channel"
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value) VALUES ($1,$2,'priority','low')", item, owner)
	run(0)
	slack.Fail = ""
	call("owner", "GET", "/subscriptions", "", 200, `"stoppedAt":"20`)
	exec("UPDATE item_subscriptions SET stopped_at=NULL")

	// Removing it in the web app says so under the card; the command says so in the channel.
	call("viewer", "POST", "/subscriptions/"+id+"/remove", "", 404, "")
	call("owner", "POST", "/subscriptions/"+id+"/remove", "", 204, "")
	if notice := slack.Posts[len(slack.Posts)-1]; notice.Thread != card.TS || !strings.Contains(notice.Body, "Casey turned off the updates of TST-1") {
		t.Fatalf("the notice goes under the card: %+v", notice)
	}
	call("owner", "GET", "/subscriptions", "", 200, `"items":[]`)
	command("UOWNER", "CDESIGN", "subscribe TST-1", "posted here from now on")
	if got := command("UOWNER", "CDESIGN", "unsubscribe TST-1", "turned off the updates of TST-1 here"); !strings.Contains(got, "in_channel") {
		t.Fatalf("the channel is told that the updates stopped: %s", got)
	}
	command("UOWNER", "CDESIGN", "unsubscribe TST-1", "are not posted here")
	if subscriptions() != 0 {
		t.Fatal("the item is subscribed nowhere now")
	}
}
