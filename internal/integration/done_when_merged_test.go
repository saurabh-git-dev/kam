package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testDoneWhenMerged works in a project of its own, so the links of the other tests stay as they are.
func testDoneWhenMerged(t *testing.T, db *pgxpool.Pool, handler http.Handler, people map[string]uuid.UUID, deliver func(want int, id uuid.UUID, event, body string)) {
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string, args ...any) (found string) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT coalesce(("+sql+")::text,'')", args...).Scan(&found); err != nil {
			t.Fatal(err)
		}
		return found
	}
	send := func(name, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", "https://kam.example.test")
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	if res := send("owner", "POST", "/projects", `{"key":"MRG","name":"Merged"}`); res.Code/100 != 2 {
		t.Fatalf("project: %d %s", res.Code, res.Body)
	}
	project := text("SELECT id FROM projects WHERE key='MRG'")
	exec("INSERT INTO project_repositories(project_id,host,repository_id,installation_id,link_pull_requests) VALUES ($1,(SELECT id::text FROM code_hosts WHERE app AND kind='github'),30,12,true)", project)
	for name, role := range map[string]string{"colleague": "member", "viewer": "viewer"} {
		exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,$3)", project, people[name], role)
	}
	number := 0
	item := func() (id, key string) {
		t.Helper()
		number++
		id = uuid.NewString()
		exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,$3,'Item',id,$4 FROM project_states WHERE project_id=$2 AND state_group='started' ORDER BY position LIMIT 1", id, project, number, people["colleague"])
		return id, fmt.Sprintf("MRG-%d", number)
	}
	path := func(id string) string { return "/projects/MRG/items/" + id + "/development" }
	turn := func(status int, name, id, body string) {
		t.Helper()
		if res := send(name, "POST", path(id)+"/done-when-merged", body); res.Code != status {
			t.Fatalf("%s %s: got %d, want %d", name, body, res.Code, status)
		}
	}
	clock := 0
	pull := func(pr int, title, state string) {
		t.Helper()
		clock++
		merged := ""
		if state == "merged" {
			state, merged = "closed", `,"merged_at":"2026-12-10T10:00:00Z"`
		}
		deliver(202, uuid.New(), "pull_request", fmt.Sprintf(`{"action":"edited","installation":{"id":12},"repository":{"id":30},"pull_request":{"id":%d,"number":%d,"title":"%s","state":"%s","updated_at":"2026-12-10T10:%02d:00Z","head":{"ref":"x"}%s}}`, pr, pr, title, state, clock, merged))
	}
	group := func(id string) string {
		t.Helper()
		return text("SELECT s.state_group FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE w.id=$1", id)
	}
	want := func(id, state, why string) {
		t.Helper()
		if got := group(id); got != state {
			t.Fatalf("%s: got %s, want %s", why, got, state)
		}
	}

	off, offKey := item()
	pull(101, "Off "+offKey, "open")
	pull(101, "Off "+offKey, "merged")
	want(off, "started", "nobody switched it on")

	// Only someone who may change the item, and only with a clear answer.
	one, oneKey := item()
	turn(404, "viewer", one, `{"on":true}`)
	turn(404, "outsider", one, `{"on":true}`)
	turn(422, "owner", one, `{}`)
	turn(204, "owner", one, `{"on":true}`)
	turn(404, "viewer", one, `{"on":false}`)
	shown := func(name, id string) string {
		var found struct{ DoneWhenMerged any }
		if err := json.Unmarshal(send(name, "GET", path(id), "").Body.Bytes(), &found); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(found.DoneWhenMerged)
	}
	if got := shown("colleague", one) + shown("outsider", one); got != "map[name:owner works:true]<nil>" {
		t.Fatalf("shown %s", got)
	}

	// It waits for the last open one. Closing without merging does nothing.
	pull(102, "First "+oneKey, "open")
	pull(103, "Second "+oneKey, "open")
	pull(104, "Dropped "+oneKey, "open")
	pull(104, "Dropped "+oneKey, "closed")
	pull(102, "First "+oneKey, "merged")
	want(one, "started", "another one is open")
	pull(103, "Second "+oneKey, "merged")
	want(one, "completed", "both are merged")
	// GitHub's bot did it. The person who switched the rule on is only named beside it.
	if got := text("SELECT string_agg(p.name||' '||p.kind||' '||a.via||' for '||coalesce(o.name,'-'),',') FROM item_activity a JOIN people p ON p.id=a.actor LEFT JOIN people o ON o.id=a.on_behalf_of WHERE a.item_id=$1 AND a.field='state'", one); got != "GitHub bot merge for owner" {
		t.Fatalf("history %s", got)
	}
	if got := send("colleague", "GET", "/projects/MRG/items/"+one+"/activities", "").Body.String(); !strings.Contains(got, `"onBehalfOf":{"id":`) || !strings.Contains(got, `"name":"owner"}`) {
		t.Fatalf("history shown %s", got)
	}
	bot := text("SELECT person_id FROM code_host_bots WHERE host=(SELECT id::text FROM code_hosts WHERE app AND kind='github')")
	if got := send("owner", "GET", path(one), "").Body.String(); !strings.Contains(got, `"name":"GitHub","person":"`+bot+`"`) {
		t.Fatalf("the merge is not GitHub's: %s", got)
	}

	// The bot in Settings: only for those who manage integrations. It can be mentioned only when it may comment.
	if res := send("colleague", "GET", "/integrations/host-bots", ""); res.Code != 403 {
		t.Fatalf("colleague sees bots: %d", res.Code)
	}
	exec("UPDATE members SET role='admin' WHERE person_id=$1", people["owner"])
	if got := send("owner", "GET", "/integrations/host-bots", "").Body.String(); !strings.Contains(got, `"host":"`+text("SELECT id::text FROM code_hosts WHERE app AND kind='github'")+`","kind":"github","personId":"`+bot+`","name":"GitHub","mayComment":false,"mentionable":false`) {
		t.Fatalf("bots %s", got)
	}
	mentionable := func() bool {
		return strings.Contains(send("colleague", "GET", "/projects/MRG/board", "").Body.String(), `"id":"`+bot+`"`)
	}
	for body, status := range map[string]int{`{"mentionable":true}`: 422, `{"mayComment":true,"mentionable":true}`: 204} {
		if res := send("owner", "POST", "/integrations/host-bots/github", body); res.Code != status {
			t.Fatalf("%s: %d %s", body, res.Code, res.Body)
		}
	}
	if res := send("owner", "POST", "/integrations/host-bots/nope", `{}`); res.Code != 404 {
		t.Fatalf("unknown host: %d", res.Code)
	}
	if !mentionable() {
		t.Fatal("the bot can't be mentioned")
	}
	// Now it says so in a comment, without naming the repository.
	said, saidKey := item()
	turn(204, "colleague", said, `{"on":true}`)
	pull(110, saidKey, "merged")
	want(said, "completed", "merged with a comment")
	if got := text("SELECT string_agg(p.name||': '||a.body,',') FROM item_comments a JOIN people p ON p.id=a.author WHERE a.item_id=$1", said); got != "GitHub: Done: PR merged." {
		t.Fatalf("comment %s", got)
	}
	send("owner", "POST", "/integrations/host-bots/github", `{}`)
	exec("UPDATE members SET role='member' WHERE person_id=$1", people["owner"])
	if mentionable() {
		t.Fatal("the bot can still be mentioned")
	}
	// Who did it is told to people who can open the repository, and to nobody else.
	for name, sees := range map[string]bool{"owner": true, "colleague": false} {
		if got := send(name, "GET", path(one), "").Body.String(); strings.Contains(got, `"completed":true`) != sees || strings.Contains(got, "Second") != sees {
			t.Fatalf("%s sees %s", name, got)
		}
	}

	// Opened again by hand, it stays open when something else about the old pull request changes.
	exec("UPDATE work_items w SET state_id=s.id,completed_at=NULL FROM project_states s WHERE w.id=$1 AND s.project_id=w.project_id AND s.state_group='started'", one)
	pull(103, "Renamed "+oneKey, "merged")
	want(one, "started", "old news")
	turn(204, "colleague", one, `{"on":false}`)
	pull(105, "Third "+oneKey, "merged")
	want(one, "started", "it was switched off")

	// A pull request that was never seen open counts as well, and two items of it may block each other.
	last, lastKey := item()
	first, firstKey := item()
	exec("INSERT INTO work_item_relations(project_id,source_id,target_id,kind) VALUES ($3,$1,$2,'blocks')", first, last, project)
	turn(204, "owner", last, `{"on":true}`)
	turn(204, "owner", first, `{"on":true}`)
	pull(106, lastKey+" and "+firstKey, "merged")
	want(first, "completed", "the blocker")
	want(last, "completed", "the one after it")

	// Other work blocks it: it stays, and everyone is told, also the person who switched it on.
	held, heldKey := item()
	exec("INSERT INTO item_assignees(item_id,person_id) VALUES ($1,$2)", held, people["colleague"])
	blocker, _ := item()
	exec("INSERT INTO work_item_relations(project_id,source_id,target_id,kind) VALUES ($3,$1,$2,'blocks')", blocker, held, project)
	turn(204, "owner", held, `{"on":true}`)
	pull(107, heldKey, "merged")
	want(held, "started", "blocked")
	if got := text("SELECT string_agg(p.name,',' ORDER BY p.name) FROM inbox_queue i JOIN item_activity a ON a.id=i.activity_id JOIN people p ON p.id=i.recipient WHERE a.item_id=$1 AND a.field='merge'", held); got != "colleague,owner" {
		t.Fatalf("told %s", got)
	}

	// It never does more than the person who switched it on can do now.
	lost, lostKey := item()
	turn(204, "colleague", lost, `{"on":true}`)
	exec("UPDATE project_members SET role='viewer' WHERE project_id=$1 AND person_id=$2", project, people["colleague"])
	if got := shown("owner", lost); got != "map[name:colleague works:false]" {
		t.Fatalf("shown %s", got)
	}
	pull(108, lostKey, "merged")
	want(lost, "started", "no rights any more")

	gone, goneKey := item()
	turn(204, "owner", gone, `{"on":true}`)
	exec("UPDATE projects SET archived_at=now() WHERE id=$1", project)
	pull(109, goneKey, "merged")
	want(gone, "started", "archived project")
	turn(409, "owner", gone, `{"on":false}`)
	exec("DELETE FROM projects WHERE id=$1", project)
}
