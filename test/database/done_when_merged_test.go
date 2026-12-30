package database

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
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
	exec("INSERT INTO project_repositories(project_id,host,repository_id,name,installation_id,link_pull_requests) VALUES ($1,(SELECT id::text FROM code_hosts WHERE app AND kind='github'),30,'acme/shop',12,true)", project)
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
	// said checks the bot's comments on the item, one per merged pull request, each linked to it on GitHub.
	said := func(id, why string, prs ...int) {
		t.Helper()
		got := text("SELECT string_agg(p.name||': '||c.body,E'\\n' ORDER BY c.id) FROM item_comments c JOIN people p ON p.id=c.author_id WHERE c.item_id=$1 AND p.machine", id)
		var lines []string
		for _, pr := range prs {
			lines = append(lines, fmt.Sprintf(`GitHub: PR merged: \[#%d\]\(https?://[^)]+/acme/shop/pull/%d\)`, pr, pr))
		}
		if !regexp.MustCompile("^" + strings.Join(lines, "\n") + "$").MatchString(got) {
			t.Fatalf("%s: comments %q, want one for each of %v", why, got, prs)
		}
	}
	// commentFirst checks that the item's history has the bot's comment before it was completed.
	commentFirst := func(id string) {
		t.Helper()
		if got := text("SELECT string_agg(field,',' ORDER BY id) FROM item_activities WHERE item_id=$1 AND via='merge' AND field IN ('comment','state')", id); !strings.HasSuffix(got, "comment,state") {
			t.Fatalf("history %s: the comment comes first", got)
		}
	}

	off, offKey := item()
	pull(101, "Off "+offKey, "open")
	pull(101, "Off "+offKey, "merged")
	want(off, "started", "nobody switched it on")
	said(off, "the bot is not in the project yet")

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
	// GitHub's bot completes it, so it works only once the project adds the bot.
	bot := text("SELECT person_id FROM bots WHERE connection=(SELECT id::text FROM code_hosts WHERE app AND kind='github')")
	email := text("SELECT email FROM people WHERE id=$1", bot)
	pull(102, "First "+oneKey, "open")
	// Its address only to those who may add it.
	if got := shown("colleague", one) + shown("outsider", one); got != "map[bot:GitHub botEmail: name:owner works:false]<nil>" {
		t.Fatalf("shown %s", got)
	}
	if got := shown("owner", one); got != "map[bot:GitHub botEmail:"+email+" name:owner works:false]" {
		t.Fatalf("shown to the owner %s", got)
	}
	if res := send("colleague", "POST", "/projects/MRG/members", `{"email":"`+email+`","role":"bot"}`); res.Code != 404 {
		t.Fatalf("a member adds the bot: %d", res.Code)
	}
	if got := send("owner", "GET", "/projects/MRG/members", "").Body.String(); !strings.Contains(got, `"email":"`+email+`","machine":true,"bot":true`) || !strings.Contains(got, `"bots":[{"name":"Pilot"`) {
		t.Fatalf("members %s", got)
	}
	if res := send("owner", "POST", "/projects/MRG/members", `{"email":"pilot@bot.invalid","role":"bot"}`); res.Code != 404 {
		t.Fatalf("Pilot added like a person: %d", res.Code)
	}
	if res := send("owner", "POST", "/projects/MRG/members", `{"email":"`+email+`","role":"bot"}`); res.Code != 204 {
		t.Fatalf("add the bot: %d %s", res.Code, res.Body)
	}
	if got := shown("colleague", one); got != "map[bot: botEmail: name:owner works:true]" {
		t.Fatalf("shown %s", got)
	}

	// It waits for the last open one. Closing without merging does nothing.
	pull(103, "Second "+oneKey, "open")
	pull(104, "Dropped "+oneKey, "open")
	pull(104, "Dropped "+oneKey, "closed")
	// Case 2: another pull request is still open, so only the comment.
	pull(102, "First "+oneKey, "merged")
	want(one, "started", "another one is open")
	said(one, "another one is open", 102)
	// Case 3: the last of several, the comment and then Done.
	pull(103, "Second "+oneKey, "merged")
	want(one, "completed", "both are merged")
	said(one, "both are merged", 102, 103)
	commentFirst(one)
	// GitHub's bot did it, with its own role, for nobody else.
	if got := text("SELECT string_agg(p.name||' '||p.kind||' '||a.via||' for '||coalesce(o.name,'-'),',') FROM item_activities a JOIN people p ON p.id=a.actor_id LEFT JOIN people o ON o.id=a.on_behalf_of WHERE a.item_id=$1 AND a.field='state'", one); got != "GitHub bot merge for -" {
		t.Fatalf("history %s", got)
	}
	if got := send("owner", "GET", path(one), "").Body.String(); !strings.Contains(got, `"name":"GitHub","person":"`+bot+`"`) {
		t.Fatalf("the merge is not GitHub's: %s", got)
	}

	// It can't be mentioned: its description says so.
	mentionable := func() bool {
		return strings.Contains(send("colleague", "GET", "/projects/MRG/board", "").Body.String(), `"id":"`+bot+`"`)
	}
	if mentionable() {
		t.Fatal("the bot can be mentioned")
	}
	// Case 1: the only pull request, the comment and then Done.
	only, onlyKey := item()
	turn(204, "colleague", only, `{"on":true}`)
	pull(110, onlyKey, "merged")
	want(only, "completed", "the only one")
	said(only, "the only one", 110)
	commentFirst(only)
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
	said(one, "old news", 102, 103)
	// Case 5: switched off, only the comment.
	turn(204, "colleague", one, `{"on":false}`)
	pull(105, "Third "+oneKey, "merged")
	want(one, "started", "it was switched off")
	said(one, "it was switched off", 102, 103, 105)

	// A pull request that was never seen open counts as well, and two items of it may block each other.
	last, lastKey := item()
	first, firstKey := item()
	exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) VALUES ($3,$1,$2,'blocks')", first, last, project)
	turn(204, "owner", last, `{"on":true}`)
	turn(204, "owner", first, `{"on":true}`)
	pull(106, lastKey+" and "+firstKey, "merged")
	want(first, "completed", "the blocker")
	want(last, "completed", "the one after it")

	// Case 4: other work blocks it, so only the comment, and no other note of it.
	held, heldKey := item()
	exec("INSERT INTO item_assignees(item_id,person_id) VALUES ($1,$2)", held, people["colleague"])
	blocker, _ := item()
	exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) VALUES ($3,$1,$2,'blocks')", blocker, held, project)
	turn(204, "owner", held, `{"on":true}`)
	pull(107, heldKey, "merged")
	want(held, "started", "blocked")
	said(held, "blocked", 107)
	if got := text("SELECT count(*) FROM item_activities WHERE item_id=$1 AND field='merge'", held); got != "0" {
		t.Fatalf("%s notes of a held merge", got)
	}

	// Case 6: already Done, only the comment.
	done, doneKey := item()
	turn(204, "owner", done, `{"on":true}`)
	exec("UPDATE work_items w SET state_id=s.id FROM project_states s WHERE w.id=$1 AND s.project_id=w.project_id AND s.state_group='completed'", done)
	pull(111, doneKey, "merged")
	want(done, "completed", "already done")
	said(done, "already done", 111)
	if got := text("SELECT count(*) FROM item_activities WHERE item_id=$1 AND field='state' AND via='merge'", done); got != "0" {
		t.Fatalf("moved again %s times", got)
	}

	// Case 7: the bot may not comment, but may still complete the item.
	quiet, quietKey := item()
	turn(204, "owner", quiet, `{"on":true}`)
	exec("DELETE FROM role_permissions WHERE kind='project' AND role='bot' AND permission='comments.write'")
	pull(112, quietKey, "merged")
	exec("INSERT INTO role_permissions(kind,role,permission) VALUES('project','bot','comments.write')")
	want(quiet, "completed", "no comment")
	said(quiet, "no comment")

	// It never does more than the bot's own role lets it.
	lost, lostKey := item()
	turn(204, "colleague", lost, `{"on":true}`)
	pull(108, lostKey, "open")
	exec("UPDATE project_members SET role='viewer' WHERE project_id=$1 AND person_id=$2", project, bot)
	if got := shown("owner", lost); got != "map[bot:GitHub botEmail:"+email+" name:colleague works:false]" {
		t.Fatalf("shown %s", got)
	}
	pull(108, lostKey, "merged")
	want(lost, "started", "no rights any more")
	said(lost, "no rights any more")

	gone, goneKey := item()
	turn(204, "owner", gone, `{"on":true}`)
	exec("UPDATE projects SET archived_at=now() WHERE id=$1", project)
	pull(109, goneKey, "merged")
	want(gone, "started", "archived project")
	turn(409, "owner", gone, `{"on":false}`)
	exec("DELETE FROM projects WHERE id=$1", project)
}
