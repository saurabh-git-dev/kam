package integration

import (
	"encoding/json"
	"testing"

	codehostsq "kam/internal/core/codehosts/queries"
)

// testArchivedProject archives a project, looks for a way to still change it, and deletes it for good.
func testArchivedProject(t *testing.T, s suggestionTest) {
	const project = "/projects/OLD"
	ctx := t.Context()
	s.call("member", "POST", "/projects", `{"key":"OLD","name":"Old work"}`, 201)
	s.call("member", "POST", "/projects", `{"key":"NEW","name":"New work"}`, 201)
	s.call("owner", "POST", project+"/members", `{"email":"nobody@example.test","role":"viewer"}`, 404)
	// The owner is an admin of kam. The item waits in the other project.
	s.exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT p.id,1,'First',st.id,$1 FROM projects p JOIN project_states st ON st.project_id=p.id AND st.state_group='unstarted' WHERE p.key IN('OLD','NEW')`, s.member)
	s.exec(`INSERT INTO item_assignees(item_id,person_id) SELECT w.id,$1 FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='OLD'`, s.member)
	s.exec(`INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT a.project_id,a.id,b.id,'blocks' FROM work_items a JOIN projects pa ON pa.id=a.project_id AND pa.key='OLD',work_items b JOIN projects pb ON pb.id=b.project_id AND pb.key='NEW'`)
	s.exec(`SELECT note_blocked(w.id,$1) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='NEW'`, s.member)
	s.exec(addComments(`SELECT w.id AS item_id,$1::uuid AS author,'With a file' AS body,now() AS at FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='OLD'`), s.member)
	s.exec(`INSERT INTO files(id,file_name,size_bytes,uploaded_by) VALUES ('00000000-0000-4000-8000-00000000a171','a.txt',1,$1),('00000000-0000-4000-8000-00000000a172','b.txt',1,$1)`, s.member)
	s.exec(`WITH c AS (SELECT id,item_id FROM item_comments WHERE body='With a file')
 INSERT INTO item_attachments(id,item_id,uploaded_by,comment_id) SELECT '00000000-0000-4000-8000-00000000a171'::uuid,item_id,$1::uuid,id FROM c
 UNION ALL SELECT '00000000-0000-4000-8000-00000000a172',item_id,$1,NULL FROM c`, s.member)
	var item string
	if err := s.db.QueryRow(ctx, "SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='OLD'").Scan(&item); err != nil {
		t.Fatal(err)
	}
	s.check(s.call("member", "GET", "/my-work", "", 200), true, "Old work")
	if s.number("SELECT count(*) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='NEW' AND w.blocked") != 1 {
		t.Fatal("the item in the other project should be blocked")
	}

	// Someone who only reads can't archive, and a project in use can't be deleted.
	s.exec("UPDATE project_members SET role='viewer' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='OLD')", s.member)
	s.call("member", "POST", project+"/archived", `{"archived":true}`, 404)
	s.exec("UPDATE project_members SET role='admin' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='OLD')", s.member)
	s.call("member", "POST", project+"/archived", `{}`, 422)
	s.exec("INSERT INTO role_permissions(kind,role,permission) VALUES('instance','admin','projects.delete')")
	s.call("owner", "POST", project+"/delete", `{"name":"Old work"}`, 404)
	s.exec("DELETE FROM role_permissions WHERE permission='projects.delete'")
	s.call("member", "POST", project+"/archived", `{"archived":true}`, 204)
	s.call("member", "POST", project+"/archived", `{"archived":true}`, 404)

	// Reading works. Nothing else does, for nobody.
	s.check(s.call("member", "GET", "/my-work", "", 200), false, "Old work")
	s.check(s.call("member", "GET", project+"/board", "", 200), true, `"canEdit":false`, `"canManage":false`, `"canComment":false`, `"canManageMembers":false`, "First")
	s.check(s.call("member", "GET", project+"/items/"+item+"/comments", "", 200), true, "With a file")
	s.call("member", "POST", project+"/items/"+item+"/viewed", "{}", 204)
	for _, path := range []string{"/items", "/states", "/labels", "/cycles", "/modules", "/views", "/templates", "/fields", "/members", "/archive", "/blocked-rule", "/bulk-move", "/bulk-properties",
		"/items/" + item, "/items/" + item + "/comments", "/items/" + item + "/description", "/items/" + item + "/links", "/items/" + item + "/children", "/items/" + item + "/place"} {
		for _, who := range []string{"member", "owner"} {
			s.check(s.call(who, "POST", project+path, "{}", 409), true, "archived")
		}
	}
	s.exec("UPDATE members SET role='root' WHERE person_id=$1", s.owner)
	s.call("owner", "POST", project+"/items", "{}", 409)
	for _, wanted := range []string{"items.write", "comments.write", "project.manage", "members.manage"} {
		if s.number("SELECT count(*) FROM projects p,people x WHERE p.key='OLD' AND project_can(p.id,x.id,$1)", wanted) != 0 {
			t.Fatal("someone can still change an archived project:", wanted)
		}
	}
	s.exec("UPDATE members SET role='admin' WHERE person_id=$1", s.owner)
	// News of code hosts does not reach it, and takes nothing away.
	s.exec("INSERT INTO code_hosts(id,kind,name,address,login,encrypted_token,encrypted_secret,app) VALUES (gen_random_uuid(),'github','GitHub','https://github.com','','\\x','\\x',true) ON CONFLICT DO NOTHING")
	var gitHub string
	if err := s.db.QueryRow(ctx, "SELECT id::text FROM code_hosts WHERE app AND kind='github'").Scan(&gitHub); err != nil {
		t.Fatal(err)
	}
	s.exec("INSERT INTO code_host_objects(host,repository_id,ref,kind,title,state,source_updated_at) SELECT (SELECT id::text FROM code_hosts WHERE app AND kind='github'),171,n::text,'pull_request','Change','open',now() FROM generate_series(1,2) n")
	s.exec("INSERT INTO item_code_links(item_id,object_id,source) SELECT $1,id,'mention' FROM code_host_objects WHERE host=(SELECT id::text FROM code_hosts WHERE app AND kind='github') AND repository_id=171 AND number=1", item)
	s.exec("INSERT INTO project_repositories(project_id,host,repository_id,installation_id) SELECT id,(SELECT id::text FROM code_hosts WHERE app AND kind='github'),171,12 FROM projects WHERE key='OLD'")
	for _, refs := range [][]string{{"OLD-1"}, {}} {
		if _, err := newTestQueries(s.server.DB).LinkGitHubMentions(ctx, codehostsq.LinkGitHubMentionsParams{Host: gitHub, RepositoryID: 171, Number: int64(1 + len(refs)), Numbers: []int64{1}, Refs: refs}); err != nil {
			t.Fatal(err)
		}
	}
	if s.number("SELECT count(*) FROM item_code_links WHERE item_id=$1", item) != 1 {
		t.Fatal("the links of an archived project changed")
	}

	// Back, and archived again.
	s.call("member", "POST", project+"/archived", `{"archived":false}`, 204)
	s.check(s.call("member", "GET", project+"/board", "", 200), true, `"canEdit":true`)
	s.call("owner", "POST", project+"/archived", `{"archived":true}`, 204)
	var list []struct {
		Key        string
		ArchivedAt *string
		CanArchive bool
	}
	if err := json.Unmarshal(listItems(s.call("member", "GET", "/projects", "", 200)), &list); err != nil {
		t.Fatal(err)
	}
	for _, one := range list {
		if (one.ArchivedAt != nil) != (one.Key == "OLD") || one.Key == "OLD" && !one.CanArchive {
			t.Fatal(one)
		}
	}

	// Neither the admin of the project nor an admin of kam deletes it, until their role allows it.
	s.call("member", "POST", project+"/delete", `{"name":"Old work"}`, 403)
	s.call("owner", "POST", project+"/delete", `{"name":"Old work"}`, 403)
	s.exec("INSERT INTO role_permissions(kind,role,permission) VALUES('instance','admin','projects.delete')")
	defer s.exec("DELETE FROM role_permissions WHERE permission='projects.delete'")
	s.check(s.call("owner", "POST", project+"/delete", `{"name":"old work"}`, 409), true, "Nothing was deleted")
	s.call("owner", "POST", project+"/delete", `{"name":"Old work"}`, 204)
	s.call("owner", "GET", project+"/board", "", 404)
	if s.number("SELECT count(*) FROM projects WHERE key='OLD'")+s.number("SELECT count(*) FROM work_items WHERE id=$1", item) != 0 {
		t.Fatal("the project is still there")
	}
	// Its files are linked nowhere now, so the sweep of unlinked files deletes them.
	if s.number("SELECT count(*) FROM files WHERE id::text LIKE '00000000-0000-4000-8000-00000000a17%' AND NOT file_linked(id)") != 2 {
		t.Fatal("its files are kept")
	}
	if s.number("SELECT count(*) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='NEW' AND w.blocked") != 0 {
		t.Fatal("an item still waits for one that is gone")
	}
	if s.number("SELECT count(*) FROM instance_history WHERE detail='OLD Old work'") != 4 {
		t.Fatal("the history does not tell")
	}
	s.exec("DELETE FROM projects WHERE key='NEW'")
	s.exec("DELETE FROM files WHERE id::text LIKE '00000000-0000-4000-8000-00000000a17%'")
}
