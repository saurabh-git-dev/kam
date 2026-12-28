package database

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
	"kam/internal/core/mcp"
	"kam/internal/core/pilot/assistant"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testMCP(t *testing.T, handler http.Handler, db *pgxpool.Pool, s app.App, origin string, web *browser, robin uuid.UUID, exec func(string, ...any), text func(string, ...any) string) {
	ctx := t.Context()
	other := uuid.MustParse(text("INSERT INTO people(email,name) VALUES('sam-mcp@example.test','Sam') RETURNING id::text"))
	exec("INSERT INTO members(person_id,role) VALUES($1,'member')", other)
	for _, key := range []string{"AGT", "OFF"} {
		project, err := newTestQueries(s.DB).CreateProject(ctx, projectsq.CreateProjectParams{Key: key, Name: "Agents " + key, CreatorID: robin})
		if err != nil {
			t.Fatal(err)
		}
		exec("INSERT INTO work_items(id,project_id,number,title,description,state_id,created_by) SELECT gen_random_uuid(),$1,1,$2,'Raise the limit',id,$3 FROM project_states WHERE project_id=$1 ORDER BY position LIMIT 1", project.ID, "Export in "+key, robin)
	}
	exec("INSERT INTO pilot_project_settings(project_id,mode) SELECT id,'off' FROM projects WHERE key='OFF' ON CONFLICT(project_id) DO UPDATE SET mode='off'")
	exec("INSERT INTO oauth_apps(id,kind,name,redirects,rights) VALUES('mcp-test','registered','Agent','{http://127.0.0.1/back}',$1)", oauth.MCPRights)
	connect := func(person uuid.UUID) string {
		t.Helper()
		grant, err := newTestQueries(s.DB).StartGrant(ctx, accountsq.StartGrantParams{AppID: "mcp-test", PersonID: person, Rights: []string{oauth.ReadProject, oauth.ReadWiki}})
		if err != nil {
			t.Fatal(err)
		}
		access, _, err := oauth.NewTokens(ctx, s.DB, grant)
		if err != nil {
			t.Fatal(err)
		}
		return access
	}
	send := func(want int, method, token, body string, headers ...string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, oauth.MCPPath, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		for i := 0; i < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, body, res.Code, want, res.Body)
		}
		return res
	}
	robins, sams := connect(robin), connect(other)
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

	// Without a token, the answer says where to get one. The web app's cookie is not enough.
	for _, headers := range [][]string{nil, {"Cookie", "kam_access=" + web.cookies[0].Value}, {"Origin", "https://evil.example"}} {
		challenge := send(401, "POST", "", list, headers...).Header().Get("WWW-Authenticate")
		if !strings.Contains(challenge, origin+"/.well-known/oauth-protected-resource/mcp") || !strings.Contains(challenge, `scope="read write"`) {
			t.Fatal(challenge)
		}
	}
	send(401, "GET", "", "")
	send(405, "GET", robins, "")
	send(405, "DELETE", robins, "")

	if got := send(200, "POST", robins, `{"jsonrpc":"2.0","id":"a","method":"initialize","params":{"protocolVersion":"2025-06-18"}}`).Body.String(); !strings.Contains(got, `"id":"a"`) || !strings.Contains(got, `"protocolVersion":"2025-06-18"`) {
		t.Fatal(got)
	}
	if got := send(200, "POST", robins, `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`).Body.String(); !strings.Contains(got, mcp.MCPVersions[0]) {
		t.Fatal(got)
	}
	if res := send(202, "POST", robins, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); res.Body.Len() != 0 {
		t.Fatal(res.Body)
	}
	send(400, "POST", robins, list, "MCP-Protocol-Version", "1999-01-01")
	send(400, "POST", robins, "["+list+"]")
	send(400, "POST", robins, "{")
	send(400, "POST", robins, `{"jsonrpc":"2.0","id":null,"method":"ping"}`)
	send(413, "POST", robins, strings.Repeat(" ", 70<<10))
	if got := send(200, "POST", robins, `{"jsonrpc":"2.0","id":3,"method":"resources/list"}`).Body.String(); !strings.Contains(got, "-32601") {
		t.Fatal(got)
	}

	var tools struct {
		Result struct {
			Tools []struct {
				Name        string
				Annotations struct{ ReadOnlyHint bool }
				InputSchema struct {
					Type     string
					Required []string
				}
			}
		}
	}
	// Robin's token reads projects and the wiki, not reminders or memories.
	readable := 0
	for _, one := range assistant.Lookups {
		if right := assistant.LookupRight(one); right != "reminders.read" && right != "memories.read" {
			readable++
		}
	}
	if err := json.Unmarshal(send(200, "POST", robins, list, "MCP-Protocol-Version", "2025-06-18").Body.Bytes(), &tools); err != nil || len(tools.Result.Tools) != readable {
		t.Fatal(err, tools)
	}
	for _, tool := range tools.Result.Tools {
		if strings.HasPrefix(tool.Name, "suggest") || !tool.Annotations.ReadOnlyHint || tool.InputSchema.Type != "object" || tool.InputSchema.Required == nil {
			t.Fatal(tool)
		}
	}

	use := func(token, name, input string) string {
		t.Helper()
		return send(200, "POST", token, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"`+name+`","arguments":`+input+`}}`).Body.String()
	}
	check := func(got string, want bool, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if strings.Contains(got, part) != want {
				t.Fatalf("%q should be present: %v, in %s", part, want, got)
			}
		}
	}
	check(use(robins, "list_projects", "null"), true, "AGT · Agents AGT", `"isError":false`)
	check(use(robins, "list_projects", "{}"), false, "OFF")
	check(use(robins, "get_item", `{"key":"AGT-1"}`), true, "Export in AGT", "Raise the limit", origin+"/projects/AGT?item=")
	check(use(robins, "search_items", `{"query":"Export in"}`), true, "AGT-1")
	check(use(robins, "search_items", `{"query":"Export in"}`), false, "OFF-1")
	// A project where AI is off, a project of others, and one that does not exist look the same.
	for _, got := range []string{use(robins, "get_item", `{"key":"OFF-1"}`), use(robins, "get_item", `{"key":"NOPE-1"}`), use(sams, "get_item", `{"key":"AGT-1"}`)} {
		check(got, true, "Not found, or not available", `"isError":true`)
	}
	check(use(sams, "search_items", `{"query":"Export in"}`), false, "AGT-1")
	check(use(robins, "get_item", `{"wrong":1}`), true, "does not match", `"isError":true`)
	check(use(robins, "suggest_new_items", `{"project":"AGT","items":[{"title":"x"}]}`), true, "-32602")

	// Ending the connection works at once.
	exec("DELETE FROM oauth_grants WHERE app_id='mcp-test' AND person_id=$1", robin)
	send(401, "POST", robins, list)
	exec("DELETE FROM oauth_apps WHERE id='mcp-test'")
	exec("DELETE FROM projects WHERE key IN ('AGT','OFF')")
}
