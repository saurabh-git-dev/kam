package database

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

// fakeGitHub answers like GitHub for a repository with three issues: #1 is the parent of #2, #3 is closed. A token
// other than the right one is refused.
func fakeGitHub(t *testing.T, title *atomic.Value) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token-123" {
			w.WriteHeader(401)
			w.Write([]byte(`{"message":"Bad credentials"}`))
			return
		}
		repo := "http://" + r.Host + "/repos/acme/web"
		switch r.URL.Path {
		case "/repos/acme/web/issues":
			// Newest first, as GitHub lists them.
			newestFirst(w, []map[string]any{
				{"number": 1, "html_url": "https://github.example.test/acme/web/issues/1", "repository_url": repo, "title": title.Load(), "body": "Plan *it*",
					"state": "open", "labels": []map[string]any{{"name": "Imported label"}}, "assignees": []map[string]any{{"login": "someone-else"}},
					"milestone": map[string]any{"title": "Launch"}, "created_at": "2025-01-02T03:04:05Z", "sub_issues_summary": map[string]any{"total": 1}},
				{"number": 2, "html_url": "https://github.example.test/acme/web/issues/2", "repository_url": repo, "title": "Child", "body": "token=supersecretvalue99",
					"state": "open", "created_at": "2025-01-03T03:04:05Z"},
				{"number": 3, "html_url": "https://github.example.test/acme/web/issues/3", "repository_url": repo, "title": "Old", "body": "",
					"state": "closed", "state_reason": "completed", "created_at": "2025-01-04T03:04:05Z"},
				{"number": 4, "html_url": "https://github.example.test/acme/web/pull/4", "repository_url": repo, "title": "A pull request",
					"state": "open", "pull_request": map[string]any{"url": "x"}},
			})
		case "/repos/acme/web/issues/1/sub_issues":
			json.NewEncoder(w).Encode([]map[string]any{{"number": 2, "repository_url": repo, "title": "Child"}})
		case "/repos/acme/web/issues/comments":
			json.NewEncoder(w).Encode([]map[string]any{
				{"id": 77, "issue_url": repo + "/issues/1", "body": "First!", "created_at": "2025-02-01T10:00:00Z", "user": map[string]any{"login": "outsider"}},
			})
		default:
			w.WriteHeader(404)
			w.Write([]byte(`{"message":"Not Found"}`))
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func newestFirst(w http.ResponseWriter, issues []map[string]any) {
	slices.Reverse(issues)
	json.NewEncoder(w).Encode(issues)
}

func importRun(t *testing.T, who *browser, phase string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		var got struct {
			Runs []map[string]any `json:"runs"`
		}
		if err := json.Unmarshal([]byte(who.call(200, "GET", "/api/v1/projects/IMP/imports", nil)), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Runs) > 0 && got.Runs[0]["phase"] == phase {
			return got.Runs[0]
		}
		if len(got.Runs) > 0 && (got.Runs[0]["phase"] == "failed" || time.Now().After(deadline)) {
			t.Fatalf("want %s: %+v", phase, got.Runs[0])
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// testImports checks that only someone who manages a project imports into it, that the admin confirms the statuses,
// that a second run updates instead of doubling, and that the token and secrets in the text are kept nowhere.
func testImports(t *testing.T, owner, person *browser, robin uuid.UUID, exec func(string, ...any), text func(string, ...any) string) {
	owner.call(201, "POST", "/api/v1/projects", map[string]any{"key": "IMP", "name": "Imported work"})
	var title atomic.Value
	title.Store("Parent")
	server := fakeGitHub(t, &title)
	start := map[string]any{"source": "github", "token": "test-token-123", "repository": "acme/web", "api": server.URL}

	// Someone who only works in the project may not, and nobody signed out may.
	exec(`UPDATE person_roles SET role='member' WHERE person_id=$1`, robin)
	defer exec(`UPDATE person_roles SET role='admin' WHERE person_id=$1`, robin)
	exec(`INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'member' FROM projects WHERE key='IMP'`, robin)
	person.call(404, "POST", "/api/v1/projects/IMP/imports", start)
	person.call(404, "GET", "/api/v1/projects/IMP/imports", nil)
	(&browser{t: t, handler: owner.handler}).call(401, "POST", "/api/v1/projects/IMP/imports", start)

	wrong := map[string]any{"source": "github", "token": "nope", "repository": "acme/web", "api": server.URL}
	owner.call(202, "POST", "/api/v1/projects/IMP/imports", wrong)
	if run := importRun(t, owner, "failed"); !strings.Contains(run["error"].(string), "GitHub") {
		t.Fatal(run)
	}

	owner.call(202, "POST", "/api/v1/projects/IMP/imports", start)
	run := importRun(t, owner, "mapping")
	id := run["id"].(string)
	owner.call(409, "POST", "/api/v1/projects/IMP/imports", start)
	if run["found"].(float64) != 3 || run["preview"].(map[string]any)["new"].(float64) != 3 {
		t.Fatal(run)
	}
	var states []struct{ ID, Name, StateGroup string }
	statesJSON := text(`SELECT json_agg(json_build_object('ID',s.id,'Name',s.name,'StateGroup',s.state_group))::text FROM project_states s JOIN projects p ON p.id=s.project_id WHERE p.key='IMP'`)
	json.Unmarshal([]byte(statesJSON), &states)
	people := run["preview"].(map[string]any)["people"].([]any)
	if first := people[0].(map[string]any); len(people) != 2 || first["name"] != "someone-else" || first["member"] != nil {
		t.Fatal(people)
	}
	mapping := suggestedStatuses(run)
	other := text(`SELECT s.id::text FROM project_states s JOIN projects p ON p.id=s.project_id WHERE p.key<>'IMP' LIMIT 1`)
	owner.call(409, "POST", "/api/v1/projects/IMP/imports/"+id+"/confirm", map[string]any{"statuses": map[string]string{"Open": other}, "people": map[string]any{}})
	person.call(409, "POST", "/api/v1/projects/IMP/imports/"+id+"/confirm", map[string]any{"statuses": mapping, "people": map[string]any{}})
	owner.call(204, "POST", "/api/v1/projects/IMP/imports/"+id+"/confirm", map[string]any{"statuses": mapping, "people": map[string]any{}})
	run = importRun(t, owner, "done")
	if run["created"].(float64) != 3 || run["skipped"] == nil {
		t.Fatal(run)
	}
	check := func(want, sql string) {
		t.Helper()
		if got := text(sql); got != want {
			t.Fatalf("%s: got %s, want %s", sql, got, want)
		}
	}
	items := `FROM work_items w JOIN projects p ON p.id=w.project_id AND p.key='IMP'`
	check("3", `SELECT count(*)::text `+items)
	check("Parent", `SELECT w.title `+items+` WHERE w.id=(SELECT r.target_id FROM item_relations r WHERE r.kind='parent')`)
	check("completed", `SELECT s.state_group `+items+` JOIN project_states s ON s.id=w.state_id AND w.title='Old'`)
	check("Launch|Imported label", `SELECT m.name||'|'||l.name `+items+` JOIN modules m ON m.id=w.module_id JOIN item_labels il ON il.item_id=w.id JOIN labels l ON l.id=il.label_id`)
	check("#1 in GitHub|https://github.example.test/acme/web/issues/1", `SELECT k.title||'|'||k.url `+items+` JOIN item_links k ON k.item_id=w.id AND w.title='Parent'`)
	check("2025-01-02", `SELECT w.created_at::date::text `+items+` WHERE w.title='Parent'`)
	check("Parent,Child,Old", `SELECT string_agg(w.title,',' ORDER BY w.number) `+items)
	check("true", `SELECT (w.description NOT LIKE '%supersecretvalue99%')::text `+items+` WHERE w.title='Child'`)
	check("**outsider** wrote in GitHub:\n\nFirst!|2025-02-01|import", `SELECT (SELECT c.body FROM item_comments c WHERE c.id=a.comment_id)||'|'||a.created_at::date::text||'|'||a.via FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id WHERE p.key='IMP' AND a.field='comment'`)
	// Imported history tells nobody.
	check("0", `SELECT count(*)::text FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id WHERE p.key='IMP'`)
	check("0", `SELECT count(*)::text FROM item_imports WHERE row_to_json(item_imports)::text LIKE '%test-token-123%'`)
	// The next import starts with what was typed, apart from the token.
	if typed := run["inputs"].(map[string]any); typed["repository"] != "acme/web" || typed["api"] != server.URL || len(typed) != 2 {
		t.Fatal(typed)
	}
	// A comment whose author is not in kam is by Imported, so the person who ran the import cannot edit it as theirs.
	comment := `FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id AND p.key='IMP' WHERE a.field='comment'`
	check("Imported", `SELECT u.name `+comment[:strings.Index(comment, " WHERE")]+` JOIN people u ON u.id=a.actor_id WHERE a.field='comment'`)
	commentPath := "/api/v1/projects/IMP/items/" + text(`SELECT w.id::text `+comment) + "/comments/" + text(`SELECT a.id::text `+comment)
	if res := owner.send("POST", commentPath, map[string]any{"body": "Mine now"}); res.Code != 404 {
		t.Fatal("an imported comment was edited", res.Code, res.Body)
	}
	check("**outsider** wrote in GitHub:\n\nFirst!", `SELECT (SELECT c.body FROM item_comments c WHERE c.id=a.comment_id) `+comment)

	// A second run updates what changed and makes nothing twice.
	title.Store("Parent, renamed")
	owner.call(202, "POST", "/api/v1/projects/IMP/imports", start)
	id = importRun(t, owner, "mapping")["id"].(string)
	owner.call(204, "POST", "/api/v1/projects/IMP/imports/"+id+"/confirm", map[string]any{"statuses": mapping, "people": map[string]any{}})
	run = importRun(t, owner, "done")
	if run["created"].(float64) != 0 || run["updated"].(float64) != 1 {
		t.Fatal(run)
	}
	check("3", `SELECT count(*)::text `+items)
	check("1", `SELECT count(*)::text FROM item_activities a JOIN work_items w ON w.id=a.item_id JOIN projects p ON p.id=w.project_id WHERE p.key='IMP' AND a.field='comment'`)
	check("Parent, renamed", `SELECT w.title `+items+` WHERE w.number=1`)
	owner.call(204, "POST", commentPath+"/remove", nil)
	check("0", `SELECT count(*)::text `+comment+` AND EXISTS(SELECT 1 FROM item_comments c WHERE c.id=a.comment_id AND c.deleted_at IS NULL)`)

	// A CSV file, sent as a form. A later export has another name and still updates the same items.
	upload := func(name, content string) {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		part, _ := form.CreateFormFile("file", name)
		part.Write([]byte(content))
		form.Close()
		req := httptest.NewRequest("POST", "/api/v1/projects/IMP/imports", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.Header.Set("Origin", "https://kam.example.test")
		req.RemoteAddr = "10.0.0.5:1"
		for _, cookie := range owner.cookies {
			if strings.HasPrefix(req.URL.Path, cookie.Path) {
				req.AddCookie(cookie)
			}
		}
		res := httptest.NewRecorder()
		owner.handler.ServeHTTP(res, req)
		if res.Code != 202 {
			t.Fatal(res.Code, res.Body)
		}
	}
	for i, file := range []struct{ name, content string }{
		{"export-1.csv", "Key,Title,Status\nA-1,From a file,Done\n"},
		{"export-2.csv", "Key,Title,Status\nA-1,From a file again,Done\n"},
	} {
		upload(file.name, file.content)
		run = importRun(t, owner, "mapping")
		owner.call(204, "POST", "/api/v1/projects/IMP/imports/"+run["id"].(string)+"/confirm", map[string]any{"statuses": suggestedStatuses(run), "people": map[string]any{}})
		run = importRun(t, owner, "done")
		if run["created"].(float64) != float64(1-i) || run["updated"].(float64) != float64(i) {
			t.Fatal(file.name, run)
		}
	}
	check("4", `SELECT count(*)::text `+items)
	check("From a file again", `SELECT w.title `+items+` WHERE w.number=4`)
	upload("export-3.csv", "Key,Title,Status\nA-1,From a file again,Done\n")
	run = importRun(t, owner, "mapping")
	// Stopping keeps what came; here nothing had.
	owner.call(204, "POST", "/api/v1/projects/IMP/imports/"+run["id"].(string)+"/stop", nil)
	importRun(t, owner, "stopped")
	check("4", `SELECT count(*)::text `+items)

	// A file whose columns kam does not know waits for them, and shows a new preview once they are chosen.
	upload("aufgaben.csv", "Aufgabe,Stand,Wer,Bis\nPlanen,Offen,Nobody Known,03/04/2026\n")
	run = importRun(t, owner, "mapping")
	if run["found"].(float64) != 0 || len(run["preview"].(map[string]any)["table"].(map[string]any)["columns"].([]any)) != 4 {
		t.Fatal(run)
	}
	path := "/api/v1/projects/IMP/imports/" + run["id"].(string)
	choices := map[string]any{"statuses": map[string]string{}, "people": map[string]any{}, "dayFirst": true,
		"columns": map[string]string{"title": "Aufgabe", "status": "Stand", "assignees": "Wer", "due": "Bis"}}
	person.call(409, "POST", path+"/choices", choices)
	owner.call(204, "POST", path+"/choices", choices)
	for deadline := time.Now().Add(20 * time.Second); run["found"].(float64) != 1; run = importRun(t, owner, "mapping") {
		if time.Now().After(deadline) {
			t.Fatal(run)
		}
		time.Sleep(100 * time.Millisecond)
	}
	preview := run["preview"].(map[string]any)
	if first := preview["items"].([]any)[0].(map[string]any); first["title"] != "Planen" || first["dueDate"] != "2026-04-03" {
		t.Fatal(first)
	}
	// Someone who cannot open the project is not assigned to its work.
	outsider := text(`INSERT INTO people(email,name) VALUES('outside-import@example.test','Nobody Known') RETURNING id::text`)
	choices["statuses"], choices["people"] = suggestedStatuses(run), map[string]any{"Nobody Known": outsider}
	owner.call(409, "POST", path+"/confirm", choices)
	choices["people"] = map[string]any{"Nobody Known": robin.String()}
	owner.call(204, "POST", path+"/confirm", choices)
	importRun(t, owner, "done")
	check("2026-04-03|"+robin.String(), `SELECT w.due_date::text||'|'||a.person_id::text `+items+` JOIN item_assignees a ON a.item_id=w.id WHERE w.title='Planen'`)
}

// suggestedStatuses takes the status that the preview suggests for each one found.
func suggestedStatuses(run map[string]any) map[string]string {
	statuses := map[string]string{}
	for _, choice := range run["preview"].(map[string]any)["statuses"].([]any) {
		c := choice.(map[string]any)
		statuses[c["name"].(string)] = c["state"].(string)
	}
	return statuses
}
