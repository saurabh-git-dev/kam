package integration

import "testing"

// testRenameProject renames a project as its admin, and finds that a member, someone outside and an archived project can't.
func testRenameProject(t *testing.T, s suggestionTest) {
	const project = "/projects/REN"
	s.call("member", "POST", "/projects", `{"key":"REN","name":"Typo projcet"}`, 201)
	defer s.exec("DELETE FROM projects WHERE key='REN'")
	s.call("member", "POST", project, `{"name":"  ","description":"x"}`, 422)
	s.call("member", "POST", project, `{"name":"Renamed","description":"  What the team builds next  "}`, 204)
	if s.number("SELECT count(*) FROM projects WHERE key='REN' AND name='Renamed' AND description='What the team builds next'") != 1 {
		t.Fatal("the project was not renamed")
	}
	s.check(s.call("member", "GET", "/projects", "", 200), true, `"description":"What the team builds next"`)

	// A member works on items but does not manage the project. Someone outside does not learn that it exists.
	s.exec("UPDATE project_members SET role='member' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='REN')", s.member)
	s.call("member", "POST", project, `{"name":"Taken over"}`, 404)
	s.exec("DELETE FROM project_members WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='REN')", s.member)
	s.call("member", "POST", project, `{"name":"Taken over"}`, 404)
	s.exec("INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'admin' FROM projects WHERE key='REN'", s.member)

	// An archived project keeps its name.
	s.call("member", "POST", project+"/archived", `{"archived":true}`, 204)
	s.check(s.call("member", "POST", project, `{"name":"Taken over"}`, 409), true, "archived")
	if s.number("SELECT count(*) FROM projects WHERE key='REN' AND name='Renamed'") != 1 {
		t.Fatal("the name changed")
	}
}
