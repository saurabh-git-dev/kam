package database

import (
	"encoding/json"
	"testing"
)

// testPilotArchived leaves the work of an archived project out of what Pilot searches and lists, so it is never
// counted or called a duplicate, while its work named by key still reads and says that the project is archived.
func testPilotArchived(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	var made struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", "/pilot/sessions", `{}`, 201)), &made); err != nil {
		t.Fatal(err)
	}
	result := func(tool, input string) string {
		t.Helper()
		script(scripted("tool_use", block{"tool", tool, input}), scripted("end_turn", block{"text", "Done.", ""}))
		s.call("owner", "POST", "/pilot/sessions/"+made.ID+"/messages", `{"text":"Look it up"}`, 200)
		all := sent()
		var request struct{ Messages []json.RawMessage }
		if err := json.Unmarshal([]byte(all[len(all)-1]), &request); err != nil {
			t.Fatal(err)
		}
		return string(request.Messages[len(request.Messages)-1])
	}
	s.exec("UPDATE projects SET archived_at=now() WHERE id=$1", s.projects["SEC"])
	defer s.exec("UPDATE projects SET archived_at=NULL WHERE id=$1", s.projects["SEC"])

	found := result("search_items", `{"query":"checkout"}`)
	s.check(found, true, "TST-1", "OPS-1", "1 more match in archived projects")
	s.check(found, false, "SEC-1")
	listed := result("list_items", `{"status":"any"}`)
	s.check(listed, true, "TST-1")
	s.check(listed, false, "SEC-1")
	s.check(result("list_items", `{"project":"SEC"}`), true, "SEC is archived")
	s.check(result("project_overview", `{"project":"SEC"}`), true, "SEC is archived")
	projects := result("list_projects", `{}`)
	s.check(projects, true, "TST · ", "Archived, and left out of searches and lists: SEC")
	s.check(projects, false, "SEC · ")
	// Named by its key, it is still read, and Pilot is told that it is archived.
	s.check(result("get_item", `{"key":"SEC-1"}`), true, "SEC checkout", "Project archived: yes")
	s.check(result("search_items", `{"query":"SEC-1"}`), true, "SEC-1", "in an archived project")
}
