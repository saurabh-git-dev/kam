package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	accountsq "kam/internal/core/accounts/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core/accounts/oauth"
	"kam/internal/core/app"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testAgentChanges checks each limit on its own: what the person ticked, their role, the switch of the workspace and the project.
func testAgentChanges(t *testing.T, handler http.Handler, db *pgxpool.Pool, s app.App, origin string, owner, web *browser, robin uuid.UUID, exec func(string, ...any), text func(string, ...any) string) {
	ctx := t.Context()
	viewer := uuid.MustParse(text("INSERT INTO people(email,name) VALUES('vic-mcp@example.test','Vic') RETURNING id::text"))
	exec("INSERT INTO members(person_id,role) VALUES($1,'member')", viewer)
	for _, key := range []string{"CHG", "RDO"} {
		if _, err := newTestQueries(s.DB).CreateProject(ctx, projectsq.CreateProjectParams{Key: key, Name: "Changes " + key, CreatorID: robin}); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'viewer' FROM projects WHERE key='CHG'", viewer)
	exec("INSERT INTO ai_project_settings(project_id,mode) SELECT id,'read' FROM projects WHERE key='RDO' ON CONFLICT(project_id) DO UPDATE SET mode='read'")
	exec("INSERT INTO work_items(id,project_id,number,title,description,state_id,created_by) SELECT gen_random_uuid(),p.id,1,'Start','Old text',(SELECT id FROM project_states WHERE project_id=p.id ORDER BY position LIMIT 1),$1 FROM projects p WHERE key IN ('CHG','RDO')", robin)
	exec("INSERT INTO project_counters(project_id,last_number) SELECT id,1 FROM projects WHERE key IN ('CHG','RDO') ON CONFLICT(project_id) DO UPDATE SET last_number=1")
	exec("INSERT INTO oauth_apps(id,kind,name,redirects,rights) VALUES('mcp-changes','registered','Helper','{http://127.0.0.1/back}',$1)", oauth.MCPRights)
	connect := func(person uuid.UUID, onlyMCP bool, rights ...string) string {
		t.Helper()
		grant, err := newTestQueries(s.DB).StartGrant(ctx, accountsq.StartGrantParams{AppID: "mcp-changes", PersonID: person, Rights: rights, OnlyMcp: onlyMCP})
		if err != nil {
			t.Fatal(err)
		}
		access, _, err := oauth.NewTokens(ctx, s.DB, grant)
		if err != nil {
			t.Fatal(err)
		}
		return access
	}
	send := func(want int, method, path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s %s: got %d, want %d: %s", method, path, body, res.Code, want, res.Body)
		}
		return res
	}
	ask := func(token, method, params string) string {
		t.Helper()
		return send(200, "POST", oauth.MCPPath, token, `{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`).Body.String()
	}
	use := func(token, name, input string, parts ...string) string {
		t.Helper()
		got := ask(token, "tools/call", `{"name":"`+name+`","arguments":`+input+`}`)
		for _, part := range parts {
			if !strings.Contains(got, part) {
				t.Fatalf("%s %s: %q is missing in %s", name, input, part, got)
			}
		}
		return got
	}
	// Robin has one connection that the test changes.
	allow := func(rights ...string) {
		t.Helper()
		exec("UPDATE oauth_grants SET rights=$1 WHERE app_id='mcp-changes' AND person_id=$2", rights, robin)
	}
	tools := func(token string) string {
		t.Helper()
		var got struct {
			Result struct {
				Tools []struct {
					Name        string
					Annotations struct{ ReadOnlyHint, DestructiveHint bool }
				}
			}
		}
		if err := json.Unmarshal([]byte(ask(token, "tools/list", "{}")), &got); err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, tool := range got.Result.Tools {
			if !tool.Annotations.ReadOnlyHint {
				names = append(names, tool.Name)
			}
		}
		return strings.Join(names, " ")
	}
	create, change, comment := `{"project":"CHG","items":[{"title":"By an agent","priority":"high","assignees":["me"]}]}`, `{"changes":[{"key":"CHG-1","title":"Changed","add_to_description":"More"}]}`, `{"key":"CHG-1","comment":"Done, **all** of it"}`
	writer, guest := connect(robin, true, oauth.ReadItems), connect(viewer, true, oauth.MCPRights...)
	for name, input := range map[string]string{"create_items": create, "update_items": change, "comment_on_item": comment, "search_wiki": `{"query":"x"}`} {
		use(writer, name, input, "-32602", "may not do that")
	}
	web.call(403, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "mcp": false})

	// Each permission allows one thing only, and works without signing in again.
	for _, one := range [][2]string{{oauth.CreateItems, "create_items"}, {oauth.ChangeItems, "update_items move_item"}, {oauth.WriteComments, "comment_on_item"}} {
		allow(one[0])
		if got := tools(writer); got != one[1] {
			t.Fatal(one, got)
		}
		use(writer, "list_projects", "{}", "may not do that")
	}
	use(writer, "update_items", change, "may not do that")
	allow(oauth.CreateItems, oauth.ChangeItems)
	// A comment does not get in by another way.
	use(writer, "update_items", `{"changes":[{"key":"CHG-1","title":"Sneaky","comment":"Hi"}]}`, "cannot comment", `"isError":true`)
	allow(oauth.MCPRights...)

	// The person may only read the project, or does not see it, or the project lets AI only read.
	use(guest, "create_items", create, "cannot change work in CHG", `"isError":true`)
	use(guest, "comment_on_item", comment, "cannot change work in CHG")
	use(guest, "move_item", `{"key":"CHG-1","project":"RDO"}`, "cannot change work in CHG")
	use(writer, "move_item", `{"key":"CHG-1","project":"RDO"}`, "cannot change work in RDO")
	use(guest, "create_items", strings.ReplaceAll(create, "CHG", "RDO"), "Not found")
	use(writer, "create_items", strings.ReplaceAll(create, "CHG", "RDO"), "cannot change work in RDO")
	use(writer, "update_items", strings.ReplaceAll(change, "CHG", "RDO"), "cannot change work in RDO")
	if got := text("SELECT count(*)::text||' '||string_agg(DISTINCT title,',') FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key IN ('CHG','RDO')"); got != "2 Start" {
		t.Fatal(got)
	}

	// Allowed changes are saved, as the person, with the name of the app.
	use(writer, "create_items", create, "Saved.", "CHG-2", origin+"/projects/CHG?item=CHG-2", `"isError":false`)
	if got := text("SELECT w.title||' '||w.priority||' '||(w.created_by=$1)::text||' '||(SELECT count(*) FROM item_assignees a WHERE a.item_id=w.id AND a.person_id=$1)::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='CHG' AND w.number=2", robin); got != "By an agent high true 1" {
		t.Fatal(got)
	}
	use(writer, "update_items", change, "Saved.", "CHG-1")
	use(writer, "update_items", `{"changes":[{"key":"CHG-1","title":"Changed"}]}`, "Nothing would change")
	use(writer, "comment_on_item", comment, "Saved.")
	use(writer, "comment_on_item", `{"key":"CHG-1","comment":" "}`, "Write a comment")
	if got := text("SELECT w.title||'|'||w.description FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='CHG' AND w.number=1"); got != "Changed|Old text\n\nMore" {
		t.Fatal(got)
	}
	if got := text("SELECT string_agg(DISTINCT h.field||' '||h.via,', ') FROM item_activity h JOIN work_items w ON w.id=h.item_id JOIN projects p ON p.id=w.project_id WHERE p.key='CHG' AND h.actor=$1", robin); !strings.Contains(got, "comment app:Helper") || !strings.Contains(got, "title app:Helper") {
		t.Fatal(got)
	}
	use(writer, "update_items", `{"changes":[{"key":"CHG-2","start_date":"2026-05-02","due_date":"2026-05-01"}]}`, "due date", `"isError":true`)
	// All of it or nothing. CHG-2 blocks CHG-1, so CHG-1 cannot be finished.
	exec("INSERT INTO work_item_relations(project_id,source_id,target_id,kind) SELECT p.id,b.id,a.id,'blocks' FROM projects p JOIN work_items a ON a.project_id=p.id AND a.number=1 JOIN work_items b ON b.project_id=p.id AND b.number=2 WHERE p.key='CHG'")
	done := text("SELECT s.name FROM project_states s JOIN projects p ON p.id=s.project_id WHERE p.key='CHG' AND s.state_group='completed'")
	use(writer, "update_items", `{"changes":[{"key":"CHG-2","title":"Half"},{"key":"CHG-1","status":"`+done+`"}]}`, "Nothing was saved", `"isError":true`)
	if got := text("SELECT title FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='CHG' AND w.number=2"); got != "By an agent" {
		t.Fatal(got)
	}

	// Access for agents does not open the rest of the API.
	send(403, "GET", "/api/me", writer, "")
	send(403, "POST", "/api/v1/projects/CHG/items", writer, `{"title":"Around"}`)

	// The role and the switch count at once, also for a connection that worked before.
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	exec("UPDATE members SET role='viewer' WHERE person_id=$1", viewer)
	if got := send(403, "POST", oauth.MCPPath, guest, list).Body.String(); !strings.Contains(got, "role does not allow MCP") {
		t.Fatal(got)
	}
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "mcp": false})
	if got := send(403, "POST", oauth.MCPPath, writer, list).Body.String(); !strings.Contains(got, "switched off") {
		t.Fatal(got)
	}
	// Other rules of the server leave it as it is.
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true})
	send(403, "POST", oauth.MCPPath, writer, list)
	owner.call(204, "POST", "/api/settings/rules", map[string]any{"passwordLogin": true, "mcp": true})
	send(200, "POST", oauth.MCPPath, writer, list)

	exec("DELETE FROM oauth_apps WHERE id='mcp-changes'")
	exec("DELETE FROM projects WHERE key IN ('CHG','RDO')")
}
