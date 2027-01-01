package database

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/test/fakes"
)

// testImportMatching checks that Pilot is asked only for who may import, only from the preview, and that nothing it
// answers is saved.
func testImportMatching(t *testing.T, x suggestionTest) {
	var asked []string
	old := x.server.AIHTTP.Transport
	defer func() { x.server.AIHTTP.Transport = old }()
	x.server.AIHTTP.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		asked = append(asked, string(raw))
		answer, _ := json.Marshal(`{"columns":[{"field":"title","column":"Aufgabe"}],"statuses":[{"name":"Offen","state":"s1"},{"name":"Made up","state":"s1"}],"people":[],"dates":"day_first"}`)
		body := `{"model":"claude-opus-5-5","stop_reason":"end_turn","content":[{"type":"text","text":` + string(answer) + `}],"usage":{"input_tokens":10,"output_tokens":5}}`
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	preview := `{"statuses":[{"name":"Offen","kind":"","count":1,"state":"00000000-0000-0000-0000-000000000000","guessed":true}],"people":[],
 "table":{"columns":[{"name":"Aufgabe","field":"","samples":["Planen"],"frequent":[]}],"rows":1,"datesOpen":true},"read":{"columns":{},"dayFirst":null},
 "items":[],"new":0,"known":0,"labels":[],"modules":[],"cycles":[]}`
	var id string
	if err := x.db.QueryRow(t.Context(), `INSERT INTO item_imports(project_id,started_by,source,phase,preview)
 SELECT p.id,$1,'csv','mapping',$2::jsonb FROM projects p WHERE p.key='TST' RETURNING id::text`, x.owner, preview).Scan(&id); err != nil {
		t.Fatal(err)
	}
	defer x.exec("DELETE FROM item_imports WHERE id=$1::uuid", id)
	path := "/projects/TST/imports/" + id + "/suggest"
	x.call("member", "POST", path, "{}", 409)
	if len(asked) != 0 {
		t.Fatal("a model was asked for someone who may not import")
	}
	got := x.call("owner", "POST", path, "{}", 200)
	x.check(got, true, `"columns":{"title":"Aufgabe"}`, `"Offen":"`, `"dayFirst":true`)
	x.check(got, false, "Made up")
	if len(asked) != 1 {
		t.Fatal(len(asked), "calls")
	}
	x.check(asked[0], true, "Aufgabe", "Planen", "json_schema")
	if kept := x.number("SELECT count(*) FROM item_imports WHERE id=$1::uuid AND mapping IS NULL", id); kept != 1 {
		t.Fatal("an answer was saved")
	}
	x.exec("INSERT INTO pilot_project_settings(project_id,mode) SELECT id,'off' FROM projects WHERE key='TST' ON CONFLICT(project_id) DO UPDATE SET mode='off'")
	defer x.exec("UPDATE pilot_project_settings SET mode='propose' WHERE project_id=(SELECT id FROM projects WHERE key='TST')")
	x.check(x.call("owner", "POST", path, "{}", 409), true, "turned off in this project")
	if len(asked) != 1 {
		t.Fatal(fmt.Sprint(len(asked)), "calls with Pilot off")
	}
}
