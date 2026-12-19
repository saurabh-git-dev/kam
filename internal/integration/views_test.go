package integration

import (
	"encoding/json"
	"strings"
	"testing"

	"kam/internal/core/board"
)

// testViewLayouts saves a view in each layout, so the server and the database agree on the names, and checks who may
// change the project's default view and its shared ones.
func testViewLayouts(t *testing.T, s suggestionTest) {
	s.exec("INSERT INTO projects(key,name) VALUES('VWL','View layouts')")
	s.exec("INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'viewer' FROM projects WHERE key='VWL'", s.member)
	s.exec("INSERT INTO project_states(project_id,name,state_group,position) SELECT id,'Todo','unstarted',0 FROM projects WHERE key='VWL'")
	for _, layout := range board.ViewLayouts {
		s.call("member", "POST", "/projects/VWL/views", `{"name":"`+layout+`","layout":"`+layout+`"}`, 200)
		s.check(s.call("member", "GET", "/projects/VWL/board", "", 200), true, `"layout":"`+layout+`"`)
	}
	s.call("member", "POST", "/projects/VWL/views", `{"name":"Other","layout":"gallery"}`, 422)

	// The project got its default view with its first status, and it comes first.
	var answer struct {
		States []struct{ ID string }
		Views  []struct {
			ID, Name, Visibility    string
			ProjectDefault, CanEdit bool
		}
	}
	read := func(as string) {
		t.Helper()
		if err := json.Unmarshal([]byte(s.call(as, "GET", "/projects/VWL/board", "", 200)), &answer); err != nil {
			t.Fatal(err)
		}
	}
	read("member")
	first := answer.Views[0]
	if !first.ProjectDefault || first.Name != "All work" || first.CanEdit {
		t.Fatalf("the default view comes first and only managers edit it: %+v", first)
	}
	todo := answer.States[0].ID
	view := `{"name":"All work","layout":"board","display":{"columns":[{"id":"a","name":"Open","states":["` + todo + `"]}]}}`
	s.call("member", "PUT", "/projects/VWL/views/"+first.ID, view, 404)
	s.call("member", "POST", "/projects/VWL/views/"+first.ID+"/remove", "", 404)
	s.call("owner", "PUT", "/projects/VWL/views/"+first.ID, view, 204)
	s.call("owner", "POST", "/projects/VWL/views/"+first.ID+"/remove", "", 404)

	// A status is in one column of a view only.
	twice := `{"name":"Twice","layout":"board","display":{"columns":[{"id":"a","name":"A","states":["` + todo + `"]},{"id":"b","name":"B","states":["` + todo + `"]}]}}`
	s.call("member", "POST", "/projects/VWL/views", twice, 422)
	// A status taken out of every column is in none of them.
	removed := `{"name":"Removed","layout":"board","display":{"columns":[{"id":"a","name":"A","states":["` + todo + `"]}],"removed":["` + todo + `"]}}`
	s.call("member", "POST", "/projects/VWL/views", removed, 422)

	// A view's slug comes from its name, is unique in the project, and follows a new name.
	s.check(s.call("member", "GET", "/projects/VWL/board", "", 200), true, `"slug":"all-work"`, `"slug":"board"`)
	s.call("member", "POST", "/projects/VWL/views", `{"name":"Board!","layout":"board"}`, 200)
	s.check(s.call("member", "GET", "/projects/VWL/board", "", 200), true, `"slug":"board-2"`)

	// Anyone in the project shares a view with it; others see it but don't change it, and choose it as theirs.
	shared := s.call("member", "POST", "/projects/VWL/views", `{"name":"Review queue","icon":"review","layout":"board","visibility":"project"}`, 200)
	id := strings.Split(strings.Split(shared, `"id":"`)[1], `"`)[0]
	read("owner")
	s.check(s.call("owner", "GET", "/projects/VWL/board", "", 200), true, `"name":"Review queue"`)
	s.check(s.call("owner", "GET", "/projects/VWL/board", "", 200), false, `"name":"board"`)
	s.call("owner", "PUT", "/projects/VWL/views/chosen", `{"id":"`+id+`"}`, 204)
	s.check(s.call("owner", "GET", "/projects/VWL/board", "", 200), true, `"chosen":true`)
	s.call("member", "PUT", "/projects/VWL/views/"+id, `{"name":"Mine now","layout":"list","visibility":"private"}`, 204)
	s.call("owner", "PUT", "/projects/VWL/views/chosen", `{"id":"`+id+`"}`, 404)
	s.call("owner", "PUT", "/projects/VWL/views/chosen", `{}`, 204)
}
