package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kam/internal/core/app"
	"kam/internal/core/files"

	"github.com/jackc/pgx/v5/pgxpool"
)

// textFilesWorld is what the scenarios of ATL-296 use from TestItemBasics: people who can read the project TST, an
// outsider's project SEC, and the in-memory storage.
type textFilesWorld struct {
	db      *pgxpool.Pool
	app     *app.App
	handler http.Handler
	stored  *testStorage
	call    func(want int, name, method, path string, body any) string
	add     func(title string) string
	query   func(sql string, args ...any) string
}

// testTextFiles: a file pasted into text uploads at once as its writer's draft, linked to nothing; the save of a text
// that shows it takes it there, copies one the writer can open elsewhere, and keeps the rest as written.
func testTextFiles(t *testing.T, w textFilesWorld) {
	ctx := context.Background()
	type object = map[string]any
	saveDescription := func(name, item, text string) http.Header {
		t.Helper()
		was := w.query("SELECT description FROM work_items WHERE id=$1", item)
		return w.send(t, 204, name, "/projects/TST/items/"+item+"/description", object{"description": text, "was": was})
	}
	draft := func(name, content string) string {
		t.Helper()
		var file struct{ ID string }
		if err := json.Unmarshal([]byte(w.call(201, name, http.MethodPost, "/files?name=shot.png", content)), &file); err != nil {
			t.Fatal(err)
		}
		return file.ID
	}
	image := func(id string) string { return "![shot.png](file:" + id + ")" }
	reads := func(name, item, id string) bool {
		t.Helper()
		return w.code(t, name, "/projects/TST/items/"+item+"/attachments/"+id) == 200 && w.code(t, name, "/files/"+id) == 200
	}
	owner := func(id string) string {
		return w.query("SELECT coalesce((SELECT item_id::text FROM item_attachments WHERE id=$1 AND NOT draft),(SELECT 'draft' FROM file_drafts WHERE id=$1),'none')", id)
	}
	uses := func(name, item, text string) string {
		t.Helper()
		var answer struct{ Files []struct{ ID, Use string } }
		if err := json.Unmarshal([]byte(w.call(200, name, http.MethodPost, "/files/check", object{"body": text, "item": item})), &answer); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range answer.Files {
			got = append(got, f.Use)
		}
		return strings.Join(got, ",")
	}

	first, second, third := w.add("Pasted into"), w.add("Saved in"), w.add("Copied into")

	// 1. Pasted and saved where it was pasted: the item's file, which every reader of the item opens.
	pasted := draft("member", "one")
	if owner(pasted) != "draft" || w.code(t, "viewer", "/files/"+pasted) != 404 || w.code(t, "member", "/files/"+pasted) != 200 {
		t.Fatal("a draft is its writer's alone")
	}
	if got := uses("member", first, image(pasted)); got != "attach" {
		t.Fatal("check of a draft:", got)
	}
	if owner(pasted) != "draft" {
		t.Fatal("the check changed something")
	}
	saveDescription("member", first, "Look: "+image(pasted))
	if owner(pasted) != first || !reads("viewer", first, pasted) {
		t.Fatal("a pasted file not the item's:", owner(pasted))
	}

	// 9. Today's case: pasted while writing one item, not saved there, and the text saved in another. It is the other's.
	moved := draft("member", "two")
	saveDescription("member", second, image(moved))
	if owner(moved) != second || !reads("viewer", second, moved) || w.code(t, "viewer", "/projects/TST/items/"+first+"/attachments/"+moved) != 404 {
		t.Fatal("the draft is not the item's whose text was saved:", owner(moved))
	}

	// 15. Shown again in the same item: kept, nothing new.
	rows := w.query("SELECT count(*)::text FROM item_attachments")
	if got := uses("member", second, image(moved)+image(moved)); got != "keep" {
		t.Fatal("check of a file of the item:", got)
	}
	saveDescription("member", second, image(moved)+" again "+image(moved))
	if w.query("SELECT count(*)::text FROM item_attachments") != rows {
		t.Fatal("a file of the item was copied")
	}

	// 10. A saved file of another item copied into this one: a new id, new bytes, the text names the copy. Deleting
	// either leaves the other.
	if got := uses("member", third, image(pasted)); got != "copy" {
		t.Fatal("check of another item's file:", got)
	}
	saveDescription("member", third, "From the first: "+image(pasted))
	text := w.query("SELECT description FROM work_items WHERE id=$1", third)
	copied := strings.TrimSuffix(strings.TrimPrefix(text, "From the first: ![shot.png](file:"), ")")
	if copied == pasted || owner(copied) != third || w.stored.all()[copied] != w.stored.all()[pasted] || !reads("viewer", third, copied) {
		t.Fatalf("not copied: %q", text)
	}
	w.call(204, "member", http.MethodPost, "/projects/TST/items/"+first+"/attachments/"+pasted+"/remove", nil)
	if !reads("viewer", third, copied) {
		t.Fatal("deleting the original took the copy")
	}
	w.call(204, "member", http.MethodPost, "/projects/TST/items/"+third+"/attachments/"+copied+"/remove", nil)
	w.call(204, "member", http.MethodPost, "/projects/TST/items/"+first+"/attachments/"+pasted+"/restore", nil)
	if !reads("viewer", first, pasted) {
		t.Fatal("deleting the copy took the original")
	}

	// A draft of an item from before ATL-296, the writer's, shown in another item: copied there.
	var legacy string
	if err := w.db.QueryRow(ctx, `INSERT INTO item_attachments(id,item_id,file_name,size_bytes,uploaded_by,draft)
SELECT gen_random_uuid(),$1,'old.png',3,id,true FROM people WHERE email='member@example.test' RETURNING id::text`, first).Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	w.stored.put(legacy, "old")
	saveDescription("member", second, image(legacy))
	if text := w.query("SELECT description FROM work_items WHERE id=$1", second); strings.Contains(text, legacy) || !reads("viewer", second, strings.TrimSuffix(strings.TrimPrefix(text, "![shot.png](file:"), ")")) {
		t.Fatal("an old draft of another item not copied:", text)
	}

	// 12, 13, 16. A file of a project the writer can't open, someone else's draft, an unknown id: the save goes on,
	// the text stays as written, and the answer names them.
	secret := w.query(`WITH item AS (
 INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT p.id,900,'Private',s.id,u.id FROM projects p JOIN project_states s ON s.project_id=p.id JOIN people u ON u.email='outsider@example.test'
 WHERE p.key='SEC' LIMIT 1 RETURNING id,created_by
) INSERT INTO item_attachments(id,item_id,file_name,size_bytes,uploaded_by) SELECT gen_random_uuid(),id,'secret.png',3,created_by FROM item RETURNING id::text`)
	theirs := draft("owner", "theirs")
	unknown := "00000000-0000-4000-8000-000000000001"
	written := image(secret) + image(theirs) + image(unknown)
	if got := uses("member", third, written); strings.Count(got, "unavailable") != 3 {
		t.Fatal("check of files that won't show:", got)
	}
	header := saveDescription("member", third, written)
	if w.query("SELECT description FROM work_items WHERE id=$1", third) != written || len(strings.Split(header.Get("Unavailable-Files"), ",")) != 3 {
		t.Fatal("unavailable files not kept as written, or not named:", header)
	}
	if owner(theirs) != "draft" || w.query("SELECT item_id::text FROM item_attachments WHERE id=$1", secret) == third {
		t.Fatal("someone else's file was taken")
	}

	// 7. Pasted into a comment, and into a comment edit.
	inComment, inEdit := draft("member", "comment"), draft("member", "edit")
	w.call(201, "member", http.MethodPost, "/projects/TST/items/"+second+"/comments", object{"body": "See " + image(inComment)})
	comment := w.query("SELECT id::text FROM item_comments WHERE body LIKE '%'||$1||'%'", inComment)
	w.call(204, "member", http.MethodPost, "/projects/TST/items/"+second+"/comments/"+comment, object{"body": "See " + image(inComment) + image(inEdit)})
	if owner(inComment) != second || owner(inEdit) != second || !reads("viewer", second, inEdit) {
		t.Fatal("files of a comment not the item's")
	}

	// 8, 14. A new wiki page takes the writer's draft, and copies an item's file; an item copies a page's file.
	forPage := draft("member", "page")
	var page struct{ ID string }
	if err := json.Unmarshal([]byte(w.call(201, "member", http.MethodPost, "/wiki", object{"title": "Shots", "body": image(forPage) + image(moved)})), &page); err != nil {
		t.Fatal(err)
	}
	body := w.query("SELECT body FROM wiki_pages WHERE id=$1", page.ID)
	if w.query("SELECT count(*)::text FROM wiki_files WHERE page_id=$1", page.ID) != "2" || !strings.Contains(body, forPage) || strings.Contains(body, moved) {
		t.Fatal("the page did not take its files:", body)
	}
	saveDescription("member", first, image(forPage))
	if strings.Contains(w.query("SELECT description FROM work_items WHERE id=$1", first), forPage) {
		t.Fatal("a page's file shown in an item is not copied")
	}

	// 3, 5. A draft no save takes goes after a day.
	left := draft("member", "left")
	if _, err := w.db.Exec(ctx, "UPDATE file_drafts SET created_at=now()-interval '25 hours' WHERE id=$1", left); err != nil {
		t.Fatal(err)
	}
	if _, err := files.NewService(w.app).DiscardDrafts(ctx); err != nil {
		t.Fatal(err)
	}
	if owner(left) != "none" || owner(theirs) != "draft" || w.query("SELECT count(*)::text FROM discarded_files WHERE id=$1", left) != "1" {
		t.Fatal("the day-old draft is not discarded, or a newer one is")
	}
}

func (w textFilesWorld) send(t *testing.T, want int, name, path string, body any) http.Header {
	t.Helper()
	encoded, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1"+path, strings.NewReader(string(encoded)))
	req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
	req.Header.Set("Origin", w.app.Origin)
	res := httptest.NewRecorder()
	w.handler.ServeHTTP(res, req)
	if res.Code != want {
		t.Fatalf("%s POST %s: got %d, want %d: %s", name, path, res.Code, want, res.Body)
	}
	return res.Header()
}

func (w textFilesWorld) code(t *testing.T, name, path string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil)
	req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
	res := httptest.NewRecorder()
	w.handler.ServeHTTP(res, req)
	return res.Code
}

func (s *testStorage) put(key, value string) {
	s.Lock()
	defer s.Unlock()
	s.files[key] = value
}
