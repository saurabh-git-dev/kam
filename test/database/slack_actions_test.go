package database

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core"
	"kam/internal/core/app"
	slackprovider "kam/internal/integrations/slack"
	slackstore "kam/internal/integrations/slack/queries"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSlackCollaboration(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_DATABASE_URL to an empty test database")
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
	owner, viewer := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'viewer@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, viewer)
	secret := []byte("slack-signing-fixture")
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token,sealed_signing_secret) VALUES ('T123','Test','B123',$1,$2)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)), cipher.Seal(nil, nil, secret, slackprovider.SigningScope(app.SealScope)))
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','U123'),($2,'T123','U456')", owner, viewer)
	q := newTestQueries(db)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	handler := core.Handler(s)
	request := func(path, body string, signed bool) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/"+path, strings.NewReader(body))
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte("v0:" + timestamp + ":" + body))
		if signed {
			req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	form := func(payload string) string { return url.Values{"payload": {payload}}.Encode() }
	check := func(res *httptest.ResponseRecorder, status int, fragment string) {
		t.Helper()
		if res.Code != status || !strings.Contains(res.Body.String(), fragment) {
			t.Fatalf("want status %d and %q, got %d %s", status, fragment, res.Code, res.Body.String())
		}
	}
	// closes checks that Slack closes the form: an empty answer.
	closes := func(res *httptest.ResponseRecorder) {
		t.Helper()
		if res.Code != 200 || res.Body.Len() != 0 {
			t.Fatalf("the form should close, got %d %s", res.Code, res.Body.String())
		}
	}
	lookup := func(user, text string) *httptest.ResponseRecorder {
		return request("commands", url.Values{"command": {"/pilot"}, "team_id": {"T123"}, "user_id": {user}, "text": {text}}.Encode(), true)
	}
	var modalCalls, mentions, directReplies, syncNotices, refreshed, cardRefreshes, statusChanges, listPages int
	var blockedCard string
	redrawn := make(chan string, 1)
	var opened []byte // The form that Slack was asked to show last.
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/api/conversations.info" && req.URL.Query().Get("channel") == "C123" {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"channel":{"id":"C123","is_channel":true}}`))}, nil
		}
		if req.URL.Path == "/api/users.info" {
			profile := `{"ok":false,"error":"user_not_found"}`
			if req.URL.Query().Get("user") == "U777" {
				profile = `{"ok":true,"user":{"real_name":"Alex Guest"}}`
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(profile))}, nil
		}
		payload, _ := io.ReadAll(req.Body)
		switch req.URL.Path {
		case "/api/views.open":
			modalCalls++
			var view struct {
				Trigger string          `json:"trigger_id"`
				View    json.RawMessage `json:"view"`
			}
			if err := json.Unmarshal(payload, &view); err != nil {
				t.Fatal(err)
			}
			opened = view.View
			for _, expected := range map[string][]string{
				"fixture":      {"pilot_create", "initial_option", "TST", "Description", "status_TST", "assignee_TST"},
				"small-picker": {"pilot_comment", "🗂️ Backlog", "TST-1", "Private fixture", "Comment visible in kam", `\"item\":\"TST-1\"`, "rich_text_input", "Write a comment. Type @ to mention someone. Write #TST-12 to link a work item."},
				"large-picker": {"pilot_comment", "external_select", "Comment visible in kam"},
				"link-picker":  {"pilot_link", "Post status and assignee changes in this thread", "static_select", "TST-1", "Private fixture"},
				"view-details": {"Work item details", "Ready to review", "Module: Platform", "Description", "Release notes", "https://example.test/release", "test.txt", `"type":"rich_text_list"`, `"type":"rich_text_quote"`},
				"edit-item":    {"pilot_update", "status_TST", "priority", "assignee_TST", "module_TST", "cycle_TST", "🗂️ Backlog", "Module: Platform", "*Assignee*  Casey", "Open in kam"},
				"list-edit":    {"pilot_update", "TST-3", "Other fixture 3"},
				"card-edit":    {"pilot_update", `\"card\":{\"url\":\"https://hooks.slack.com/actions/T123/123/redraw\"}`},
				"card-comment": {"pilot_comment", `\"card\":{\"url\":\"https://hooks.slack.com/actions/T123/123/redraw\"}`},
				"dm-card":      {"pilot_update", `\"card\":{\"channel\":\"D123\",\"ts\":\"1700000000.000100\"}`},
			}[view.Trigger] {
				if !strings.Contains(string(view.View), expected) {
					t.Fatalf("modal missing %q: %s", expected, view.View)
				}
			}
			if view.Trigger == "not-a-card" && strings.Contains(string(view.View), "hooks.slack.com") {
				t.Fatalf("a message that is not a card must not be replaced: %s", view.View)
			}
			if view.Trigger == "view-details" {
				content := string(view.View)
				for _, unused := range []string{"No parent", "No priority", "No module", `"fields"`} {
					if strings.Contains(content, unused) {
						t.Fatalf("unused details placeholder %q appears", unused)
					}
				}
				linksAt := strings.Index(content, `Links \u0026 files`)
				if linksAt < 0 || strings.Index(content, "Recent activity") > linksAt {
					t.Fatal("recent activity should precede the reference lists")
				}
			}
		case "/api/views.update":
			refreshed++
			if !strings.Contains(string(payload), `"hash":"fixture-hash"`) || !strings.Contains(string(payload), "status_ALT") || !strings.Contains(string(payload), `"block_id":"title"`) {
				t.Fatalf("project change did not refresh project-scoped fields: %s", payload)
			}
		case "/actions/T123/123/fixture":
			cardRefreshes++
			if req.URL.Host != "hooks.slack.com" || req.Header.Get("Authorization") != "" || !strings.Contains(string(payload), `"replace_original":true`) || !strings.Contains(string(payload), "Todo") || !strings.Contains(string(payload), "High priority") || !strings.Contains(string(payload), "Refreshed") {
				t.Fatalf("refresh did not replace the private Slack message with fresh kam fields: %s", payload)
			}
		case "/actions/T123/123/status-fixture":
			if strings.Contains(string(payload), "is blocked by") {
				blockedCard = string(payload)
				break
			}
			statusChanges++
			if req.URL.Host != "hooks.slack.com" || !strings.Contains(string(payload), `"replace_original":true`) || !strings.Contains(string(payload), "✅ Completed") || !strings.Contains(string(payload), "Status saved") {
				t.Fatalf("status change did not replace the card with the new status: %s", payload)
			}
		case "/api/chat.update":
			redrawn <- string(payload)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
		case "/actions/T123/123/redraw":
			redrawn <- string(payload)
		case "/actions/T123/123/expired":
			redrawn <- "expired"
			return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("expired_url"))}, nil
		case "/actions/T123/123/list-fixture":
			listPages++
			if !strings.Contains(string(payload), `"replace_original":true`) || !strings.Contains(string(payload), "Work items 6–10") ||
				!strings.Contains(string(payload), "Previous") || strings.Contains(string(payload), "pilot_details:TST-3") {
				t.Fatalf("paging did not retain the filters and advance to another five rows: %s", payload)
			}
		case "/api/chat.postEphemeral":
			mentions++
			var message struct{ User, Channel string }
			if err := json.Unmarshal(payload, &message); err != nil || message.User != "U123" || message.Channel != "C123" || !strings.Contains(string(payload), "TST-1") {
				t.Fatalf("wrong ephemeral recipient or card: %s", payload)
			}
		case "/api/chat.postMessage":
			// The thread is told that it is synced, with the button that turns that off.
			if strings.Contains(string(payload), `"thread_ts":"1234567890.000001"`) {
				syncNotices++
				if !strings.Contains(string(payload), "Synced to TST-1 by Casey.") || !strings.Contains(string(payload), `"action_id":"sync:off"`) {
					t.Fatalf("wrong notice that the thread is synced: %s", payload)
				}
				break
			}
			directReplies++
			if !strings.Contains(string(payload), `"channel":"D123"`) || !strings.Contains(string(payload), "Connect account") {
				t.Fatalf("wrong DM recipient or connect card: %s", payload)
			}
		default:
			t.Fatalf("unexpected Slack call: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})}
	// The cards and forms are the Slack provider's; both answer through the same fake Slack.
	check(request("commands", "command=%2Fpilot&team_id=T123&user_id=U123&text=create&trigger_id=fixture", true), 200, "")
	if modalCalls != 1 {
		t.Fatalf("expected one Slack modal, got %d", modalCalls)
	}
	create := `{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V123","callback_id":"pilot_create","private_metadata":"{}","state":{"values":{"project":{"project":{"selected_option":{"value":"TST"}}},"title":{"title":{"value":"Private fixture"}},"type":{"type":{"selected_option":{"value":"task"}}}}}}}`
	check(request("interactions", form(create), false), 401, "")
	check(request("interactions", form(strings.ReplaceAll(create, "U123", "U456")), true), 200, "errors")
	check(request("interactions", form(create), true), 200, "Created TST-1")
	check(request("interactions", form(create), true), 200, "")
	var count int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM work_items").Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected one created item: count=%d err=%v", count, err)
	}
	unassigned := lookup("U123", "TST-1")
	check(unassigned, 200, "🗂️ Backlog")
	for _, missing := range []string{"Unassigned", "Assignee", "No priority", "Module:", "Cycle:"} {
		if strings.Contains(unassigned.Body.String(), missing) {
			t.Fatalf("unset value %q appeared on the card", missing)
		}
	}
	exec("INSERT INTO modules(project_id,name) VALUES ($1,'Platform')", project.ID)
	exec("INSERT INTO cycles(project_id,name,starts_on,ends_on) VALUES ($1,'Cycle one',CURRENT_DATE,CURRENT_DATE)", project.ID)
	exec("INSERT INTO item_assignees SELECT id,$1 FROM work_items", owner)
	exec("UPDATE work_items SET module_id=(SELECT id FROM modules),cycle_id=(SELECT id FROM cycles)")
	check(request("commands", "command=%2Fpilot&team_id=T123&user_id=U123&text=comment+TST-1&trigger_id=small-picker", true), 200, "")
	comment := `{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V124","callback_id":"pilot_comment","private_metadata":"{}","state":{"values":{"item":{"item":{"selected_option":{"value":"TST-1"}}},"comment":{"comment":{"rich_text_value":{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"Ready to review"}]}]}}}}}}}`
	check(request("interactions", form(strings.ReplaceAll(comment, "U123", "U456")), true), 200, "errors")
	closes(request("interactions", form(comment), true))
	shortcut := `{"type":"message_action","callback_id":"pilot_link_thread","trigger_id":"link-picker","team":{"id":"T123"},"user":{"id":"U123"},"channel":{"id":"C123"},"message":{"ts":"1234567890.000002","thread_ts":"1234567890.000001"}}`
	check(request("interactions", form(shortcut), true), 200, "")
	link := `{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V125","callback_id":"pilot_link","private_metadata":"{\"channel\":\"C123\",\"thread\":\"1234567890.000001\"}","state":{"values":{"item":{"item":{"selected_option":{"value":"TST-1"}}},"updates":{"updates":{"selected_options":[{"value":"on"}]}}}}}}`
	check(request("interactions", form(link), true), 200, "Synced the thread to TST-1")
	if syncNotices != 1 {
		t.Fatalf("the thread is told once that it is synced: %d", syncNotices)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM item_discussion_links l JOIN discussion_channels c ON c.id=l.channel_id JOIN item_subscriptions s ON s.item_id=l.item_id AND s.channel_id=l.channel_id AND s.thread_key=l.thread_key WHERE c.source='slack' AND c.key='C123' AND l.thread_key='1234567890.000001' AND s.stopped_at IS NULL").Scan(&count); err != nil || count != 1 {
		t.Fatalf("expected one thread link: count=%d err=%v", count, err)
	}
	card := lookup("U123", "TST-1")
	for _, expected := range []string{"ephemeral", "TST-1", "Backlog", "Casey", "Module: Platform", "Cycle: Cycle one", "Latest activity", "Ready to review"} {
		check(card, 200, expected)
	}
	for _, action := range []string{"pilot_details", "pilot_update", "pilot_comment", "pilot_refresh", "pilot_status:TST-1", "🗂️ Backlog", `"type":"rich_text_quote"`} {
		check(card, 200, action)
	}
	for _, expected := range []string{`"text":"Edit"`, `"text":"Comment"`, `"text":"Refresh"`, "Open in kam"} {
		check(card, 200, expected)
	}
	if strings.Index(card.Body.String(), "Open in kam") < strings.Index(card.Body.String(), "Latest activity") {
		t.Fatal("kam link must follow the activity")
	}
	check(lookup("U456", "TST-1"), 200, "No matching work items")
	exec(`UPDATE work_items SET description='Private description' WHERE number=1`)
	exec(`INSERT INTO item_links(item_id,title,url,added_by) SELECT id,'Release notes','https://example.test/release',created_by FROM work_items WHERE number=1`)
	exec(`WITH f AS (INSERT INTO files(id,file_name,size_bytes,uploaded_by) VALUES (gen_random_uuid(),'test.txt',1024,$1) RETURNING id,uploaded_by)
 INSERT INTO item_attachments(id,item_id,uploaded_by) SELECT f.id,w.id,f.uploaded_by FROM f, work_items w WHERE w.number=1`, owner)
	details := `{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"trigger_id":"view-details","actions":[{"action_id":"pilot_details","value":"TST-1"}]}`
	check(request("interactions", form(details), true), 200, "")
	check(request("commands", "command=%2Fpilot&team_id=T123&user_id=U123&text=update+TST-1&trigger_id=edit-item", true), 200, "")
	var stateID, moduleID, cycleID, parentID, labelID uuid.UUID
	if err := db.QueryRow(ctx, `SELECT s.id,w.module_id,w.cycle_id,w.id FROM work_items w JOIN project_states s ON s.project_id=w.project_id AND s.name='Todo' WHERE w.number=1`).Scan(&stateID, &moduleID, &cycleID, &parentID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO labels(project_id,name,color) VALUES ($1,'Next','#123456') RETURNING id`, project.ID).Scan(&labelID); err != nil {
		t.Fatal(err)
	}
	createExtra := strings.NewReplacer("STATE_ID", stateID.String(), "OWNER_ID", owner.String(), "MODULE_ID", moduleID.String(), "CYCLE_ID", cycleID.String(), "PARENT_ID", parentID.String(), "LABEL_ID", labelID.String()).Replace(`{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V126","callback_id":"pilot_create","private_metadata":"{\"project\":\"TST\"}","state":{"values":{
	"project":{"project":{"selected_option":{"value":"TST"}}},"title":{"title":{"value":"Child fixture"}},"type":{"type":{"selected_option":{"value":"bug"}}},
	"description":{"description":{"rich_text_value":{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"Extra details"}]}]}}},"priority":{"priority":{"selected_option":{"value":"medium"}}},
	"status_TST":{"status_TST":{"selected_option":{"value":"STATE_ID"}}},"assignee_TST":{"assignee_TST":{"selected_option":{"value":"OWNER_ID"}}},
	"module_TST":{"module_TST":{"selected_option":{"value":"MODULE_ID"}}},"cycle_TST":{"cycle_TST":{"selected_option":{"value":"CYCLE_ID"}}},
	"parent_TST":{"parent_TST":{"selected_option":{"value":"PARENT_ID"}}},"labels_TST":{"labels_TST":{"selected_options":[{"value":"LABEL_ID"}]}}}}}}`)
	check(request("interactions", form(createExtra), true), 200, "Created TST-2")
	var childSaved bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM work_items w JOIN item_labels l ON l.item_id=w.id WHERE w.number=2 AND w.state_id=$1 AND w.module_id=$2 AND w.cycle_id=$3 AND EXISTS (SELECT 1 FROM item_relations r WHERE r.source_id=w.id AND r.kind='parent' AND r.target_id=$4) AND l.label_id=$5 AND EXISTS (SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=$6) AND w.title='Child fixture' AND w.description='Extra details' AND w.priority='medium' AND (SELECT b.default_key FROM item_labels x JOIN labels b ON b.id=x.label_id WHERE x.item_id=w.id AND b.default_key='bug')='bug')`, stateID, moduleID, cycleID, parentID, labelID, owner).Scan(&childSaved); err != nil || !childSaved {
		t.Fatalf("extra fields were not saved: %v", err)
	}
	update := strings.ReplaceAll(`{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V127","callback_id":"pilot_update","private_metadata":"{\"project\":\"TST\",\"number\":1}","state":{"values":{
	"status_TST":{"status_TST":{"selected_option":{"value":"STATE_ID"}}},"priority":{"priority":{"selected_option":{"value":"high"}}},"module_TST":{"module_TST":{"selected_option":{"value":"clear"}}}}}}}`, "STATE_ID", stateID.String())
	check(request("interactions", form(strings.ReplaceAll(update, "U123", "U456")), true), 200, `"errors":{"due":`)
	closes(request("interactions", form(update), true))
	check(request("interactions", form(update), true), 200, "")
	var updated bool
	if err := db.QueryRow(ctx, `SELECT state_id=$1 AND priority='high' AND module_id IS NULL AND cycle_id=$2 AND EXISTS(SELECT 1 FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=$3) FROM work_items w WHERE id=$4`, stateID, cycleID, owner, parentID).Scan(&updated); err != nil || !updated {
		t.Fatalf("multi-field update failed or cleared untouched values: %v", err)
	}
	check(lookup("U123", "notifications"), 200, "notifications on")
	check(lookup("U123", "notifications off"), 200, "Notifications are off")
	var notify bool
	if err := db.QueryRow(ctx, "SELECT notify FROM slack_account_links WHERE slack_user_id='U123'").Scan(&notify); err != nil || notify {
		t.Fatalf("the command did not turn notifications off: %v", err)
	}
	check(lookup("U123", "notifications on"), 200, "Notifications are on")
	noPicker := `{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V129","callback_id":"pilot_comment","private_metadata":"{\"channel\":\"\",\"thread\":\"\",\"item\":\"TST-2\"}","state":{"values":{"comment":{"comment":{"rich_text_value":{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"From the card"}]}]}}}}}}}`
	check(request("interactions", form(strings.ReplaceAll(noPicker, "U123", "U456")), true), 200, "errors")
	closes(request("interactions", form(noPicker), true))
	refresh := `{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"channel":{"id":"C123"},"container":{"type":"message","is_ephemeral":true},"response_url":"https://hooks.slack.com/actions/T123/123/fixture","actions":[{"action_id":"pilot_refresh","value":"TST-1"}]}`
	check(request("interactions", form(refresh), false), 401, "")
	check(request("interactions", form(refresh), true), 200, "")
	if cardRefreshes != 1 {
		t.Fatalf("expected one refresh of the private card, got %d", cardRefreshes)
	}
	var completedID uuid.UUID
	if err := db.QueryRow(ctx, `SELECT id FROM project_states WHERE project_id=$1 AND state_group='completed'`, project.ID).Scan(&completedID); err != nil {
		t.Fatal(err)
	}
	statusAction := strings.ReplaceAll(`{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"channel":{"id":"C123"},"container":{"type":"message","is_ephemeral":true},"response_url":"https://hooks.slack.com/actions/T123/123/status-fixture","actions":[{"action_id":"pilot_status:TST-1","action_ts":"1234567890.000001","selected_option":{"value":"DONE_ID"}}]}`, "DONE_ID", completedID.String())
	check(request("interactions", form(strings.ReplaceAll(statusAction, "U123", "U456")), true), 403, "")
	exec("INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT project_id,900,'Open work',state_id,created_by FROM work_items WHERE id=$1", parentID)
	exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT b.project_id,b.id,$1::uuid,'blocks' FROM work_items b WHERE b.number=900", parentID)
	check(request("interactions", form(strings.ReplaceAll(statusAction, "1234567890.000001", "1234567889.000001")), true), 200, "")
	if statusChanges != 0 || !strings.Contains(blockedCard, "TST-900 Open work") || !strings.Contains(blockedCard, "TST-1 "+completedID.String()) {
		t.Fatalf("wrong warning for blocked work: %d %s", statusChanges, blockedCard)
	}
	anyway := fmt.Sprintf(`{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"channel":{"id":"C123"},"container":{"type":"message","is_ephemeral":true},"response_url":"https://hooks.slack.com/actions/T123/123/status-fixture","actions":[{"action_id":"pilot_anyway","action_ts":"1234567889.000002","value":"TST-1 %s"}]}`, completedID)
	exec("UPDATE projects SET blocked_rule='strict' WHERE key='TST'")
	check(request("interactions", form(anyway), true), 200, "")
	if statusChanges != 0 || strings.Contains(blockedCard, "pilot_anyway") {
		t.Fatal("a strict project refuses in Slack too", blockedCard)
	}
	exec("UPDATE projects SET blocked_rule='warn' WHERE key='TST'")
	before := ""
	if err := db.QueryRow(ctx, "SELECT state_id::text FROM work_items WHERE id=$1", parentID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	check(request("interactions", form(anyway), true), 200, "")
	if statusChanges != 1 {
		t.Fatal("it was not completed anyway")
	}
	exec("DELETE FROM work_items WHERE number=900")
	exec("DELETE FROM item_activities WHERE item_id=$1 AND field='state' AND new_value=$2", parentID, completedID.String())
	exec("UPDATE work_items SET state_id=$2 WHERE id=$1", parentID, before)
	statusChanges = 0
	check(request("interactions", form(statusAction), true), 200, "")
	check(request("interactions", form(statusAction), true), 200, "")
	if statusChanges != 2 {
		t.Fatalf("expected a status card reply and a retry reply, got %d", statusChanges)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM item_activities WHERE item_id=$1 AND field='state' AND new_value=$2`, parentID, completedID.String()).Scan(&count); err != nil || count != 1 {
		t.Fatalf("status retries must log one change: count=%d err=%v", count, err)
	}
	if _, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "ALT", Name: "Other project", CreatorID: owner}); err != nil {
		t.Fatal(err)
	}
	projectChange := `{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":"V128","hash":"fixture-hash","callback_id":"pilot_create","private_metadata":"{\"project\":\"TST\"}"},"actions":[{"action_id":"project","selected_option":{"value":"ALT"}}]}`
	check(request("interactions", form(projectChange), true), 200, "")
	if refreshed != 1 {
		t.Fatal("changing project must refresh the creation dialog")
	}
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT w.project_id,n,'Other fixture '||n,w.state_id,w.created_by FROM work_items w CROSS JOIN generate_series(3,103) n WHERE w.number=1`)
	check(request("commands", "command=%2Fpilot&team_id=T123&user_id=U123&text=comment&trigger_id=large-picker", true), 200, "")
	if modalCalls != 6 {
		t.Fatalf("expected six dialogs, got %d modals", modalCalls)
	}
	exec("UPDATE work_items SET module_id=$1,cycle_id=$2 WHERE project_id=$3 AND number=3", moduleID, cycleID, project.ID)
	exec(addComments(`SELECT id AS item_id,$1::uuid AS author,'Newer update' AS body,now() AS at FROM work_items WHERE project_id=$2 AND number=102`), owner, project.ID)
	list := lookup("U123", "list Cycle one Completed Platform")
	check(list, 200, `"color":"green","text":"✅ Completed"`)
	for _, fragment := range []string{`"response_type":"ephemeral"`, `"type":"data_table"`, `"page_size":5`, "Load more", "pilot_details:TST-3", "pilot_update:TST-3", "pilot_details:TST-102", "pilot_details:TST-103"} {
		check(list, 200, fragment)
	}
	if strings.Index(list.Body.String(), "pilot_details:TST-3") > strings.Index(list.Body.String(), "pilot_details:TST-103") ||
		strings.Index(list.Body.String(), "pilot_details:TST-102") > strings.Index(list.Body.String(), "pilot_details:TST-103") ||
		strings.Contains(list.Body.String(), `"pilot_details:TST-2"`) || strings.Count(list.Body.String(), `"action_id":"pilot_details:`) != 5 {
		t.Fatal("list must rank matches first and show five rows of the selected status")
	}
	check(lookup("U123", `list status:Completed module:"Unavailable team" cycle:"Cycle one"`), 200, "Work items 1–5")
	check(lookup("U123", `list status:"Made up"`), 200, "That status isn't available")
	exec(`UPDATE project_states SET name='Reviewing' WHERE name='In Progress' AND project_id=(SELECT id FROM projects WHERE key='ALT')`)
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT project_id,1,'Work under review',id,$1 FROM project_states WHERE name='Reviewing' AND project_id=(SELECT id FROM projects WHERE key='ALT')`, owner)
	for _, alias := range []string{"open", "inprogress", "in-progress", "progress", "In Progress", `module:"Unavailable team" status:open`} {
		started := lookup("U123", "list "+alias)
		check(started, 200, "Status: ")
		check(started, 200, "Reviewing")
		check(started, 200, "Work items 1–1")
		if strings.Contains(started.Body.String(), "pilot_details:TST-") {
			t.Fatalf("in-progress alias included work outside the started group: %s", alias)
		}
	}
	const session = "kam-status-alias-test-session"
	if err := startTestSession(ctx, q, session, owner); err != nil {
		t.Fatal(err)
	}
	workflow := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/projects/ALT"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: session})
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	var reviewingID uuid.UUID
	if err := db.QueryRow(ctx, `SELECT id FROM project_states WHERE name='Reviewing'`).Scan(&reviewingID); err != nil {
		t.Fatal(err)
	}
	check(workflow("POST", "/states/"+reviewingID.String(), `{"name":"Reviewing","position":2,"aliases":[" Under   Review ","under review","WIP"]}`), 204, "")
	check(workflow("GET", "/board", ""), 200, `"aliases":["under review","wip"]`)
	check(lookup("U123", `list status:"under review"`), 200, "Work under review")
	check(lookup("U123", `list status:open`), 200, "No work items match that status")
	check(workflow("POST", "/states", `{"name":"Testing","group":"started","aliases":["QA"]}`), 201, "")
	check(lookup("U123", `list status:qa`), 200, "No work items match that status")
	check(workflow("POST", "/states/"+reviewingID.String(), `{"name":"Reviewing","position":2,"aliases":[]}`), 204, "")
	check(lookup("U123", `list status:"under review"`), 200, "That status isn't available")
	editFromList := `{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"trigger_id":"list-edit","actions":[{"action_id":"pilot_update:TST-3","value":"TST-3"}]}`
	check(request("interactions", form(editFromList), true), 200, "")
	pageAction := `{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"channel":{"id":"C123"},"container":{"type":"message","is_ephemeral":true},"response_url":"https://hooks.slack.com/actions/T123/123/list-fixture","actions":[{"action_id":"pilot_list_page:5","value":"{\"filters\":{\"status\":\"Completed\",\"hints\":[\"Cycle one\",\"Platform\"]},\"offset\":5}"}]}`
	check(request("interactions", form(pageAction), true), 200, "")
	if listPages != 1 {
		t.Fatalf("expected one private list update, got %d", listPages)
	}
	fromCard := `{"type":"block_actions","team":{"id":"T123"},"user":{"id":"U123"},"trigger_id":"card-edit","channel":{"id":"C123"},"container":{"type":"message","is_ephemeral":true},"response_url":"https://hooks.slack.com/actions/T123/123/redraw","actions":[{"action_id":"pilot_update","block_id":"pilot_card_status","value":"TST-1"}]}`
	check(request("interactions", form(fromCard), true), 200, "")
	check(request("interactions", form(strings.NewReplacer("card-edit", "card-comment", "pilot_update", "pilot_comment").Replace(fromCard)), true), 200, "")
	check(request("interactions", form(strings.NewReplacer("card-edit", "not-a-card", "pilot_card_status", "x1Y").Replace(fromCard)), true), 200, "")
	check(request("interactions", form(strings.NewReplacer("card-edit", "not-a-card", `"is_ephemeral":true`, `"is_ephemeral":false`).Replace(fromCard)), true), 200, "")
	fromDM := strings.NewReplacer("card-edit", "dm-card", `"id":"C123"`, `"id":"D123"`, `"is_ephemeral":true}`, `"is_ephemeral":false},"message":{"ts":"1700000000.000100"}`).Replace(fromCard)
	check(request("interactions", form(fromDM), true), 200, "")
	submit := func(view, callback, metadata, values string) *httptest.ResponseRecorder {
		t.Helper()
		encoded, _ := json.Marshal(metadata)
		return request("interactions", form(fmt.Sprintf(`{"type":"view_submission","team":{"id":"T123"},"user":{"id":"U123"},"view":{"id":%q,"callback_id":%q,"private_metadata":%s,"state":{"values":%s}}}`, view, callback, encoded, values)), true)
	}
	redraws := func(want ...string) {
		t.Helper()
		select {
		case card := <-redrawn:
			for _, one := range want {
				if !strings.Contains(card, one) {
					t.Fatalf("the redrawn card has no %q: %s", one, card)
				}
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the card was not redrawn")
		}
	}
	const editCard, commentCard = `{"project":"TST","number":1,"card":{"url":"https://hooks.slack.com/actions/T123/123/%s"}}`, `{"item":"TST-1","card":{"url":"https://hooks.slack.com/actions/T123/123/%s"}}`
	lowPriority := `{"priority":{"priority":{"selected_option":{"value":"low"}}}}`
	closes(submit("V201", "pilot_update", fmt.Sprintf(editCard, "redraw"), lowPriority))
	redraws(`"replace_original":true`, "TST-1", "Low priority", "Changes saved")
	closes(submit("V202", "pilot_comment", fmt.Sprintf(commentCard, "redraw"), `{"comment":{"comment":{"rich_text_value":{"type":"rich_text","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"Said on the card"}]}]}}}}`))
	redraws(`"replace_original":true`, "Said on the card", "Comment added")
	// A card in direct messages is a message of the bot, which it edits for as long as the message exists.
	closes(submit("V206", "pilot_update", `{"project":"TST","number":1,"card":{"channel":"D123","ts":"1700000000.000100"}}`, strings.Replace(lowPriority, "low", "medium", 1)))
	redraws(`"channel":"D123"`, `"ts":"1700000000.000100"`, "Medium priority", "Changes saved")
	// Slack no longer takes the card's address, and the change is saved all the same.
	closes(submit("V203", "pilot_update", fmt.Sprintf(editCard, "expired"), strings.Replace(lowPriority, "low", "urgent", 1)))
	redraws("expired")
	if err := db.QueryRow(ctx, "SELECT count(*) FROM work_items WHERE id=$1 AND priority='urgent'", parentID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("an expired card address lost the change: %v", err)
	}
	check(submit("V204", "pilot_update", fmt.Sprintf(editCard, "redraw"), `{}`), 200, `"errors":{"due":"Choose at least one field`)
	check(submit("V205", "pilot_update", fmt.Sprintf(editCard, "redraw"), `{"priority":{"priority":{"selected_option":{"value":"made-up"}}}}`), 200, `"errors":{"priority":`)
	suggestion := `{"type":"block_suggestion","team":{"id":"T123"},"user":{"id":"U123"},"block_id":"item","action_id":"item","value":"Private","view":{"callback_id":"pilot_comment"}}`
	matches := request("interactions", form(suggestion), true)
	check(matches, 200, "TST-1")
	if strings.Contains(matches.Body.String(), "Other fixture") {
		t.Fatal("suggestions did not filter by title")
	}
	check(request("interactions", form(strings.ReplaceAll(suggestion, "U123", "U456")), true), 200, `"options":[]`)
	check(request("interactions", form(suggestion), false), 401, "")
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'viewer')", project.ID, viewer)
	outsider := uuid.New()
	exec("WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'outsider@example.test','Robin')) INSERT INTO person_roles(person_id,role) VALUES ($1,'member')", outsider)
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','U555')", outsider)
	text := func(sql string, args ...any) string {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	itemID := func(number int) string {
		return text("SELECT id::text FROM work_items WHERE project_id=$1 AND number=$2", project.ID, number)
	}
	wrote := func(field, elements string) string {
		return fmt.Sprintf(`{%q:{%q:{"type":"rich_text_input","rich_text_value":{"type":"rich_text","elements":[%s]}}}}`, field, field, elements)
	}
	const people = `{"type":"rich_text_section","elements":[{"type":"user","user_id":"U456"},{"type":"text","text":", "},{"type":"user","user_id":"U777"},{"type":"text","text":", "},{"type":"user","user_id":"U555"},{"type":"text","text":" and "},{"type":"user","user_id":"U888"},{"type":"text","text":": see "},{"type":"text","text":"this","style":{"bold":true}},{"type":"text","text":" in #TST-2, not #TST-999"}]},{"type":"rich_text_list","style":"bullet","indent":0,"elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"one"}]}]}`
	mention := "[@Jordan](person:" + viewer.String() + ")"
	kept := mention + ", @Alex Guest, @Robin and @someone: see **this** in [#TST-2](item:" + itemID(2) + "), not #TST-999\n\n- one"
	notifyNow(t, db)
	exec("UPDATE inbox_entries SET read_at=now()")
	closes(submit("V301", "pilot_comment", `{"item":"TST-1"}`, wrote("comment", people)))
	if got := text("SELECT body FROM item_comments ORDER BY id DESC LIMIT 1"); got != kept {
		t.Fatalf("comment from rich text:\n got  %q\n want %q", got, kept)
	}
	notifyNow(t, db)
	if told, untold := unreadKinds(t, db, viewer), unreadKinds(t, db, outsider); told != "mention" || untold != "" {
		t.Fatalf("a mention from Slack told the viewer %q and the outsider %q", told, untold)
	}
	check(submit("V302", "pilot_comment", `{"item":"TST-1"}`, wrote("comment", "")), 200, `"errors":{"comment":`)
	check(submit("V303", "pilot_comment", `{"item":"TST-1"}`, wrote("comment", `{"type":"rich_text_section","elements":[{"type":"text","text":"`+strings.Repeat("x", 2001)+`"}]}`)), 200, `"errors":{"comment":`)

	exec("UPDATE project_counters SET last_number=(SELECT max(number) FROM work_items WHERE project_id=$1) WHERE project_id=$1", project.ID)
	newWork := `{"project":{"project":{"selected_option":{"value":"TST"}}},"title":{"title":{"value":"Rich work"}},` + wrote("description", people)[1:]
	check(submit("V304", "pilot_create", `{"project":"TST"}`, newWork), 200, "Created TST-")
	if got := text("SELECT description FROM work_items WHERE title='Rich work'"); got != kept {
		t.Fatalf("description from rich text: %q", got)
	}
	number := text("SELECT number::text FROM work_items WHERE title='Rich work'")

	// The edit form shows a description that comes back the same, and saves it only when it was changed.
	edit := func(description string) (initial, metadata string) {
		t.Helper()
		exec("UPDATE work_items SET description=$1 WHERE title='Rich work'", description)
		check(request("commands", "command=%2Fpilot&team_id=T123&user_id=U123&text=update+TST-"+number+"&trigger_id=rich-edit", true), 200, "")
		var view struct {
			Metadata string `json:"private_metadata"`
			Blocks   []struct {
				ID      string `json:"block_id"`
				Element struct {
					Initial json.RawMessage `json:"initial_value"`
				} `json:"element"`
			} `json:"blocks"`
		}
		if err := json.Unmarshal(opened, &view); err != nil {
			t.Fatal(err)
		}
		for _, block := range view.Blocks {
			if block.ID == "description" {
				initial = string(block.Element.Initial)
			}
		}
		return initial, view.Metadata
	}
	saved := func() string { return text("SELECT description FROM work_items WHERE title='Rich work'") }
	was := "Ask " + mention + " about [#TST-2](item:" + itemID(2) + ")\n\n* *one*\n* two"
	initial, metadata := edit(was)
	if !strings.Contains(initial, `"user_id":"U456"`) {
		t.Fatalf("the edit form misses the description: %s", initial)
	}
	unchanged := `{"description":{"description":{"rich_text_value":` + initial + `}}`
	check(submit("V305", "pilot_update", metadata, unchanged+"}"), 200, "Choose at least one field")
	closes(submit("V306", "pilot_update", metadata, unchanged+`,"priority":{"priority":{"selected_option":{"value":"low"}}}}`))
	if saved() != was {
		t.Fatalf("saving another field changed the description to %q", saved())
	}
	closes(submit("V307", "pilot_update", metadata, wrote("description", people)))
	if saved() != kept {
		t.Fatalf("the description was not changed: %q", saved())
	}
	check(submit("V308", "pilot_update", metadata, wrote("description", people+","+people)), 200, "Someone changed the description")
	if initial, _ := edit("## Heading\n\nText"); initial != "" || !strings.Contains(string(opened), "Edit it in kam.") {
		t.Fatalf("a description that Slack can't keep must not be offered: %s", opened)
	}
	_, metadata = edit("Old text")
	closes(submit("V309", "pilot_update", metadata, `{"description":{"description":{"rich_text_value":null}}}`))
	if saved() != "" {
		t.Fatalf("the description was not emptied: %q", saved())
	}
	readOnly := lookup("U456", "TST-1")
	check(readOnly, 200, "pilot_details")
	if strings.Contains(readOnly.Body.String(), "pilot_update") || strings.Contains(readOnly.Body.String(), "pilot_comment") || strings.Contains(readOnly.Body.String(), "pilot_status:TST-1") {
		t.Fatal("read-only task card exposed write buttons")
	}
	readList := lookup("U456", "list Completed")
	check(readList, 200, "pilot_details:")
	if strings.Contains(readList.Body.String(), "pilot_update:") {
		t.Fatal("read-only list exposed row editing")
	}
	check(lookup("U789", "TST-1"), 200, "Connect account")
	check(lookup("U123", "connect"), 200, "already connected")
	check(request("events", `{"type":"url_verification","challenge":"fixture"}`, true), 200, "fixture")
	event := `{"type":"event_callback","team_id":"T123","event_id":"Ev123","event":{"type":"app_mention","user":"U123","channel":"C123","text":"<@U999> TST-1"}}`
	check(request("events", event, true), 200, "")
	check(request("events", event, true), 200, "")
	if mentions != 1 {
		t.Fatalf("expected one private mention response, got %d", mentions)
	}
	dm := `{"type":"event_callback","team_id":"T123","event_id":"Ev124","event":{"type":"message","user":"U789","channel":"D123","channel_type":"im","text":"connect"}}`
	check(request("events", dm, true), 200, "")
	check(request("events", strings.Replace(dm, `"connect"`, `"unsolicited conversation"`, 1), true), 200, "")
	if directReplies != 1 {
		t.Fatalf("expected only the direct connect reply, got %d", directReplies)
	}
	own := slackstore.New(db)
	if _, err := own.SaveSlackSignInConfig(ctx, slackstore.SaveSlackSignInConfigParams{ClientID: "1.2", SealedClientSecret: []byte("fixture")}); err != nil {
		t.Fatal(err)
	}
	config, err := own.GetSlackSignInConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stateHash := []byte("fixture-state-hash")
	if _, err := own.StartSlackSignIn(ctx, slackstore.StartSlackSignInParams{PersonID: viewer, ConfigID: config.ConfigID, StateHash: stateHash, Nonce: "fixture", ExpectedSlackUserID: "U456"}); err != nil {
		t.Fatal(err)
	}
	finish := slackstore.FinishSlackSignInParams{PersonID: viewer, ConfigID: config.ConfigID, StateHash: stateHash, SlackUserID: "U789"}
	if _, err := own.FinishSlackSignIn(ctx, finish); err == nil {
		t.Fatal("different Slack member linked from a connect session")
	}
	finish.SlackUserID = "U456"
	if _, err := own.FinishSlackSignIn(ctx, finish); err != nil {
		t.Fatalf("requesting Slack account did not link: %v", err)
	}
}
