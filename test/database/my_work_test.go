package database

import (
	"strings"
	"testing"
)

// My work lists the finished items last, the latest finished first, so its Done group can show the latest few.
func testMyWorkOrder(t *testing.T, s suggestionTest) {
	s.call("member", "POST", "/projects", `{"key":"MWO","name":"My work order"}`, 201)
	s.exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by,closed_at)
 SELECT p.id,x.n,x.title,(SELECT st.id FROM project_states st WHERE st.project_id=p.id AND st.state_group=x.kind ORDER BY st.id LIMIT 1),$1,x.closed
 FROM projects p CROSS JOIN (VALUES (1,'Open one','unstarted',NULL::timestamptz),(2,'Done long ago','completed',now()-interval '9 days'),
  (3,'Done just now','completed',now()-interval '1 hour'),(4,'Dropped last week','cancelled',now()-interval '5 days')) x(n,title,kind,closed)
 WHERE p.key='MWO'`, s.member)
	s.exec(`INSERT INTO item_assignees(item_id,person_id) SELECT w.id,$1 FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='MWO'`, s.member)
	got := s.call("member", "GET", "/my-work", "", 200)
	at := func(title string) int { return strings.Index(got, `"`+title+`"`) }
	if !(at("Open one") < at("Done just now") && at("Done just now") < at("Dropped last week") && at("Dropped last week") < at("Done long ago")) || at("Open one") < 0 {
		t.Fatalf("finished items should come last, the latest first: %s", got)
	}
	// The later tests count the projects a chat may use.
	s.exec(`DELETE FROM projects WHERE key='MWO'`)
}
