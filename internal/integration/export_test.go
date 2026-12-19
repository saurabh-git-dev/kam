package integration

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// testExport checks that only people who manage a project export it, also when it is archived, and that items in
// projects they cannot open stay hidden.
func testExport(t *testing.T, owner, person *browser, robin uuid.UUID, exec func(string, ...any)) {
	for _, key := range []string{"EXP", "SEC"} {
		owner.call(201, "POST", "/api/v1/projects", map[string]any{"key": key, "name": key + " work"})
	}
	exec(`INSERT INTO work_items(project_id,number,title,description,state_id,created_by,due_date)
 SELECT p.id,n,t,'Some *text*',(SELECT id FROM project_states s WHERE s.project_id=p.id ORDER BY position LIMIT 1),$1,'2027-01-02'
 FROM projects p, (VALUES ('EXP',1,'Ship the export'),('SEC',1,'Secret plan')) x(k,n,t) WHERE p.key=x.k`, robin)
	exec(`INSERT INTO item_activity(item_id,actor,field,new_value) SELECT w.id,$1,'comment','Looks good' FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='EXP'`, robin)
	exec(`INSERT INTO work_item_relations(project_id,source_id,target_id,kind,target_project_id)
 SELECT b.project_id,b.id,a.id,'blocks',a.project_id FROM work_items a JOIN projects pa ON pa.id=a.project_id AND pa.key='EXP',
  work_items b JOIN projects pb ON pb.id=b.project_id AND pb.key='SEC'`)
	exec(`UPDATE members SET role='member' WHERE person_id=$1`, robin)
	defer exec(`UPDATE members SET role='admin' WHERE person_id=$1`, robin)

	const path = "/api/v1/projects/EXP/export"
	// Someone who only works in the project may not.
	exec(`INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'member' FROM projects WHERE key='EXP' ON CONFLICT (project_id,person_id) DO UPDATE SET role='member'`, robin)
	person.call(404, "GET", path, nil)
	anyone := &browser{t: t, handler: owner.handler}
	anyone.call(401, "GET", path, nil)

	read := func(who *browser, query string) map[string]string {
		t.Helper()
		res := who.send("GET", path+query, nil)
		if res.Code != 200 || res.Header().Get("Content-Type") != "application/zip" {
			t.Fatalf("%d %s", res.Code, res.Body)
		}
		archive, err := zip.NewReader(bytes.NewReader(res.Body.Bytes()), int64(res.Body.Len()))
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, f := range archive.File {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(r)
			files[f.Name] = string(body)
		}
		return files
	}

	// A project admin may, also once the project is archived, and sees only the key-less "hidden" for SEC.
	exec(`UPDATE project_members SET role='admin' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='EXP')`, robin)
	exec(`UPDATE projects SET archived_at=now() WHERE key='EXP'`)
	files := read(person, "?files=false")
	all, page := files["project-export.json"], files["items/EXP-1.md"]
	if !strings.Contains(all, `"format": "project-export"`) || !strings.Contains(all, "Ship the export") || !strings.Contains(all, "Looks good") ||
		!strings.Contains(all, `"item": "hidden"`) || strings.Contains(all, "Secret plan") || strings.Contains(all, "SEC-1") {
		t.Fatal(all)
	}
	// People have their ID next to the name.
	if !strings.Contains(all, `"byId": "`+robin.String()+`"`) || !strings.Contains(all, `"id": "`+robin.String()+`"`) || !strings.Contains(all, `"createdById": "`) {
		t.Fatal("no IDs of people:", all)
	}
	if !strings.Contains(page, "# EXP-1 Ship the export") || !strings.Contains(page, "**Due:** 2027-01-02") || !strings.Contains(page, "Looks good") ||
		!strings.Contains(page, "blocks (from") || strings.Contains(page, "SEC") {
		t.Fatal(page)
	}
	if !strings.Contains(files["README.md"], "[EXP-1](items/EXP-1.md)") {
		t.Fatal(files["README.md"])
	}
	// Root may open SEC, so sees which item it is.
	if all := read(owner, "?files=false")["project-export.json"]; !strings.Contains(all, `"item": "SEC-1"`) {
		t.Fatal(all)
	}
	if got := owner.call(200, "GET", "/api/settings/history", nil); !strings.Contains(got, "Exported a project") || !strings.Contains(got, "EXP EXP work, without files") {
		t.Fatal(got)
	}
	exec(`UPDATE projects SET archived_at=NULL WHERE key='EXP'`)
}
