package database

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/files"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// textFilesWorld is what the scenarios of files in texts use from TestItemBasics: people who read the project
// TST (the viewer only reads), the outsider's project SEC, the owner's EXT, and the in-memory storage.
type textFilesWorld struct {
	db      *pgxpool.Pool
	app     *app.App
	handler http.Handler
	stored  *testStorage
	call    func(want int, name, method, path string, body any) string
	add     func(title string) string
	query   func(sql string, args ...any) string
}

// testTextFiles runs the numbered scenarios of files in texts on one files table: a file
// pasted into text is its writer's draft, linked to nothing; saving a text links the files it shows that the writer may
// use, with their ids, and keeps the rest as written; the bytes go a day after nothing links to them.
func testTextFiles(t *testing.T, w textFilesWorld) {
	ctx := context.Background()
	type object = map[string]any
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	description := func(item string) string { return w.query("SELECT description FROM work_items WHERE id=$1", item) }
	save := func(name, item, text string) http.Header {
		t.Helper()
		return w.send(t, 204, name, "/projects/TST/items/"+item+"/description", object{"description": text, "was": description(item)})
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
	links := func(id string) string {
		return w.query(`SELECT coalesce(string_agg(place,' ' ORDER BY place),'none') FROM (
 SELECT 'item:'||item_id AS place FROM item_attachments WHERE id=$1 AND deleted_at IS NULL UNION ALL
 SELECT 'page:'||coalesce(page_id::text,'draft') FROM wiki_files WHERE id=$1) x`, id)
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
	sweep := func() {
		t.Helper()
		exec("DELETE FROM discarded_files")
		if _, err := files.NewService(w.app).DiscardDrafts(ctx); err != nil {
			t.Fatal(err)
		}
	}
	age := func(id, hours string) {
		exec("UPDATE files SET created_at=now()-($2||' hours')::interval WHERE id=$1", id, hours)
	}
	discarded := func(id string) bool {
		return w.query("SELECT count(*)::text FROM discarded_files WHERE id=$1", id) == "1" && w.query("SELECT count(*)::text FROM files WHERE id=$1", id) == "0"
	}

	first, second, third := w.add("Pasted into"), w.add("Saved in"), w.add("Copied into")

	t.Run("1 pasted and saved there", func(t *testing.T) {
		pasted := draft("member", "one")
		if links(pasted) != "none" || w.code(t, "viewer", "/files/"+pasted) != 404 || w.code(t, "member", "/files/"+pasted) != 200 {
			t.Fatal("a draft is linked nowhere and its writer's alone")
		}
		if got := uses("member", first, image(pasted)); got != "attach" || links(pasted) != "none" {
			t.Fatal("the check:", got, links(pasted))
		}
		save("member", first, "Look: "+image(pasted))
		if links(pasted) != "item:"+first || !reads("viewer", first, pasted) {
			t.Fatal("not the item's:", links(pasted))
		}
	})
	t.Run("2 pasted into a new item", func(t *testing.T) {
		pasted := draft("member", "new")
		fresh := w.add("New")
		save("member", fresh, image(pasted))
		if !reads("viewer", fresh, pasted) {
			t.Fatal("the new item does not show it")
		}
	})
	t.Run("9 pasted while writing one item, saved in another, read by others", func(t *testing.T) {
		pasted := draft("member", "two")
		save("member", second, image(pasted))
		if links(pasted) != "item:"+second || !reads("viewer", second, pasted) || w.code(t, "viewer", "/projects/TST/items/"+first+"/attachments/"+pasted) != 404 {
			t.Fatal("not the item whose text was saved:", links(pasted))
		}
	})
	t.Run("6 and 24 the same image twice, and a drawing's pair", func(t *testing.T) {
		a, b := draft("member", "same"), draft("member", "same")
		save("member", second, description(second)+image(a)+image(b))
		if links(a) != "item:"+second || links(b) != "item:"+second || w.stored.all()[a] != w.stored.all()[b] {
			t.Fatal("both are not linked")
		}
	})
	t.Run("15 shown again in the same item", func(t *testing.T) {
		shown := w.query("SELECT id::text FROM item_attachments WHERE item_id=$1 LIMIT 1", second)
		rows := w.query("SELECT count(*)::text FROM item_attachments")
		if got := uses("member", second, image(shown)+image(shown)); got != "keep" {
			t.Fatal("check:", got)
		}
		save("member", second, description(second)+" again "+image(shown))
		if w.query("SELECT count(*)::text FROM item_attachments") != rows {
			t.Fatal("a new link for a file already here")
		}
	})
	t.Run("10 a saved file of another item, and 21 deleting either", func(t *testing.T) {
		pasted := draft("member", "ten")
		save("member", first, description(first)+image(pasted))
		if got := uses("member", third, image(pasted)); got != "attach" {
			t.Fatal("check:", got)
		}
		save("member", third, "From the first: "+image(pasted))
		if description(third) != "From the first: "+image(pasted) || !strings.Contains(links(pasted), "item:"+first) || !strings.Contains(links(pasted), "item:"+third) || !reads("viewer", third, pasted) {
			t.Fatal("not linked with the same id:", description(third), links(pasted))
		}
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+first+"/attachments/"+pasted+"/remove", nil)
		if !reads("viewer", third, pasted) || w.code(t, "viewer", "/projects/TST/items/"+first+"/attachments/"+pasted) != 404 {
			t.Fatal("removing it from one item touched the other")
		}
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+first+"/attachments/"+pasted+"/restore", nil)
		gone := w.add("Deleted")
		save("member", gone, image(pasted))
		exec("DELETE FROM work_items WHERE id=$1", gone)
		age(pasted, "48")
		sweep()
		if !reads("viewer", third, pasted) || discarded(pasted) {
			t.Fatal("deleting an item took a file other items link to")
		}
	})
	t.Run("11 from a project the writer can read and the reader can't", func(t *testing.T) {
		secret := w.secretFile(t)
		exec("INSERT INTO project_members(project_id,person_id,role) SELECT p.id,u.id,'viewer' FROM projects p, people u WHERE p.key='SEC' AND u.email='member@example.test'")
		save("member", third, image(secret))
		exec("DELETE FROM project_members m USING projects p, people u WHERE m.project_id=p.id AND m.person_id=u.id AND p.key='SEC' AND u.email='member@example.test'")
		if !reads("viewer", third, secret) {
			t.Fatal("B's readers need access to A")
		}
	})
	t.Run("12 13 16 and 25 files that won't show: saved as written, named, never refused", func(t *testing.T) {
		secret, theirs, unknown := w.secretFile(t), draft("owner", "theirs"), "00000000-0000-4000-8000-000000000001"
		written := image(secret) + image(theirs) + image(unknown)
		if got := uses("member", third, written); strings.Count(got, "unavailable") != 3 {
			t.Fatal("check:", got)
		}
		header := save("member", third, written)
		if description(third) != written || len(strings.Split(header.Get("Unavailable-Files"), ",")) != 3 {
			t.Fatal("not kept as written, or not named:", header)
		}
		if links(theirs) != "none" || strings.Contains(links(secret), third) || w.code(t, "viewer", "/files/"+secret) != 404 {
			t.Fatal("someone else's file was linked")
		}
		if header := w.send(t, 201, "member", "/projects/TST/items/"+third+"/comments", object{"body": image(secret)}); header.Get("Unavailable-Files") != secret {
			t.Fatal("a comment's answer does not name it:", header)
		}
	})
	t.Run("7 a comment and a comment edit", func(t *testing.T) {
		inComment, inEdit := draft("member", "comment"), draft("member", "edit")
		w.call(201, "member", http.MethodPost, "/projects/TST/items/"+second+"/comments", object{"body": "See " + image(inComment)})
		comment := w.query("SELECT id::text FROM item_comments WHERE body LIKE '%'||$1||'%'", inComment)
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+second+"/comments/"+comment, object{"body": "See " + image(inComment) + image(inEdit)})
		if links(inComment) != "item:"+second || links(inEdit) != "item:"+second || !reads("viewer", second, inEdit) {
			t.Fatal("files of a comment not the item's")
		}
		// 20. Deleting the comment keeps its files with the item, and restoring it shows them again.
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+second+"/comments/"+comment+"/remove", nil)
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+second+"/comments/"+comment+"/restore", nil)
		if !reads("viewer", second, inEdit) {
			t.Fatal("a restored comment's file is gone")
		}
	})
	t.Run("8 and 14 wiki pages, and one file in an item and a page", func(t *testing.T) {
		forPage := draft("member", "page")
		fromItem := w.query("SELECT id::text FROM item_attachments WHERE item_id=$1 AND deleted_at IS NULL LIMIT 1", second)
		var page struct{ ID string }
		if err := json.Unmarshal([]byte(w.call(201, "member", http.MethodPost, "/wiki", object{"title": "Shots", "body": image(forPage) + image(fromItem)})), &page); err != nil {
			t.Fatal(err)
		}
		if links(forPage) != "page:"+page.ID || links(fromItem) != "item:"+second+" page:"+page.ID || w.code(t, "viewer", "/files/"+forPage) != 200 {
			t.Fatal("the page did not link its files:", links(forPage), links(fromItem))
		}
		save("member", first, description(first)+image(forPage))
		if links(forPage) != "item:"+first+" page:"+page.ID {
			t.Fatal("a page's file shown in an item is not linked:", links(forPage))
		}
		w.call(204, "member", http.MethodPost, "/wiki-files/attachments/"+forPage+"/remove", nil)
		age(forPage, "48")
		sweep()
		if links(forPage) != "item:"+first || !reads("viewer", first, forPage) || discarded(forPage) {
			t.Fatal("removing the page's link touched the item's:", links(forPage))
		}
	})
	t.Run("8 a file of the writer's Pilot chat", func(t *testing.T) {
		chat := w.query("INSERT INTO pilot_sessions(person_id,title) SELECT id,'Files' FROM people WHERE email='member@example.test' RETURNING id::text")
		var file struct{ ID string }
		if err := json.Unmarshal([]byte(w.call(201, "member", http.MethodPost, "/pilot/sessions/"+chat+"/files?name=chat.png", "chat")), &file); err != nil {
			t.Fatal(err)
		}
		save("member", first, description(first)+image(file.ID))
		if !reads("viewer", first, file.ID) || w.code(t, "member", "/pilot/sessions/"+chat+"/files/"+file.ID) != 200 {
			t.Fatal("a chat's file shown in an item")
		}
	})
	t.Run("17 18 19 a new version of an image, one taken out, one deleted", func(t *testing.T) {
		old, edited := draft("member", "before"), draft("member", "after")
		item := w.add("Versions")
		save("member", item, image(old))
		save("member", item, image(edited))
		if !reads("viewer", item, old) || !reads("viewer", item, edited) {
			t.Fatal("the image taken out of the text is no longer the item's")
		}
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+item+"/attachments/"+old+"/remove", nil)
		save("member", item, image(old))
		if w.code(t, "viewer", "/projects/TST/items/"+item+"/attachments/"+old) != 404 {
			t.Fatal("restoring the text brought back a deleted file")
		}
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+item+"/attachments/"+old+"/restore", nil)
		if !reads("viewer", item, old) {
			t.Fatal("not restorable")
		}
	})
	t.Run("22 23 moved to another project, and losing access", func(t *testing.T) {
		pasted := draft("owner", "moving")
		item := w.add("Moving")
		save("owner", item, image(pasted))
		state := w.query("SELECT s.id::text FROM project_states s JOIN projects p ON p.id=s.project_id WHERE p.key='EXT' ORDER BY s.position LIMIT 1")
		w.call(200, "owner", http.MethodPost, "/projects/TST/items/"+item+"/move-to-project", object{"project": "EXT", "stateId": state})
		if w.code(t, "owner", "/projects/EXT/items/"+item+"/attachments/"+pasted) != 200 || w.code(t, "viewer", "/files/"+pasted) != 404 {
			t.Fatal("the file did not follow the item")
		}
	})
	t.Run("27 two tabs", func(t *testing.T) {
		item := w.add("Tabs")
		a, b := draft("member", "tab a"), draft("member", "tab b")
		save("member", item, image(a))
		w.send(t, 409, "member", "/projects/TST/items/"+item+"/description", object{"description": image(b), "was": ""})
		if links(a) != "item:"+item || links(b) != "none" {
			t.Fatal("a refused save linked its files")
		}
	})
	t.Run("3 4 5 drafts no save takes, and files nothing links", func(t *testing.T) {
		kept, left, dropped := draft("member", "kept"), draft("member", "left"), draft("member", "dropped")
		age(kept, "23")
		age(left, "25")
		sweep()
		if !discarded(left) || discarded(kept) || w.code(t, "member", "/files/"+kept) != 200 {
			t.Fatal("the sweep took the wrong drafts")
		}
		item := w.add("Reloaded")
		save("member", item, image(kept)) // 4: after a reload, within the day
		save("member", item, "taken out") // 5: the other was pasted and taken out before saving
		age(kept, "48")
		age(dropped, "48")
		sweep()
		if discarded(kept) || !discarded(dropped) {
			t.Fatal("a linked file went, or a dropped draft stayed")
		}
		exec("DELETE FROM work_items WHERE id=$1", item)
		sweep()
		if !discarded(kept) {
			t.Fatal("a file nothing links to stayed")
		}
	})
	t.Run("an app puts its person's draft on an item, and nothing else", func(t *testing.T) {
		item, own, theirs, linked := w.add("By an app"), draft("member", "own"), draft("owner", "theirs"), draft("member", "linked")
		save("member", first, description(first)+image(linked))
		attach := func(name, file string) error {
			id := uuid.MustParse(w.query("SELECT id::text FROM people WHERE email=$1", name+"@example.test"))
			_, err := items.AttachDraft(ctx, w.db, items.AttachDraftParams{FileID: uuid.MustParse(file), ItemID: uuid.MustParse(item), Key: "TST", Actor: id})
			return err
		}
		for _, wrong := range [][2]string{{"member", theirs}, {"member", linked}, {"owner", own}, {"viewer", draft("viewer", "reads only")}} {
			if err := attach(wrong[0], wrong[1]); !errors.Is(err, pgx.ErrNoRows) {
				t.Fatal(wrong, err)
			}
		}
		if err := attach("member", own); err != nil || links(own) != "item:"+item || !reads("viewer", item, own) {
			t.Fatal(err, links(own))
		}
	})
	t.Run("the cleanup job", func(t *testing.T) { testCleanupJob(t, w) })
}

func (w textFilesWorld) secretFile(t *testing.T) string {
	t.Helper()
	id := w.query(`WITH item AS (
 INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT p.id,coalesce((SELECT max(number) FROM work_items WHERE project_id=p.id),900)+1,'Private',s.id,u.id FROM projects p JOIN project_states s ON s.project_id=p.id
 JOIN people u ON u.email='outsider@example.test' WHERE p.key='SEC' LIMIT 1 RETURNING id,created_by
), stored AS (
 INSERT INTO files(id,file_name,size_bytes,uploaded_by) SELECT gen_random_uuid(),'secret.png',3,created_by FROM item RETURNING id,uploaded_by
) INSERT INTO item_attachments(id,item_id,uploaded_by) SELECT s.id,i.id,s.uploaded_by FROM stored s, item i RETURNING id::text`)
	w.stored.put(id, "secret")
	return id
}

func (s *testStorage) put(key, value string) {
	s.Lock()
	defer s.Unlock()
	s.files[key] = value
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

// testCleanupJob runs the file cleanup job of internal/app on its own, with files made older instead of waiting: drafts
// nothing saved go after a day, files whose last link went lose their bytes on the next run, and nothing else is touched.
func testCleanupJob(t *testing.T, w textFilesWorld) {
	ctx := context.Background()
	type object = map[string]any
	service := files.NewService(w.app)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := w.db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	run := func() {
		t.Helper()
		if _, err := service.DiscardDrafts(ctx); err != nil {
			t.Fatal(err)
		}
		for {
			more, err := service.ClearDiscardedFile(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !more {
				return
			}
		}
	}
	draft := func(content string) string {
		t.Helper()
		var file struct{ ID string }
		if err := json.Unmarshal([]byte(w.call(201, "member", http.MethodPost, "/files?name=job.png", content)), &file); err != nil {
			t.Fatal(err)
		}
		return file.ID
	}
	age := func(id, hours string) {
		exec("UPDATE files SET created_at=now()-($2||' hours')::interval WHERE id=$1", id, hours)
	}
	row := func(id string) bool { return w.query("SELECT count(*)::text FROM files WHERE id=$1", id) == "1" }
	bytes := func(id string) bool { _, ok := w.stored.all()[id]; return ok }
	kept := func(id string) bool { return row(id) && bytes(id) }
	gone := func(id string) bool {
		return !row(id) && !bytes(id) && w.query("SELECT count(*)::text FROM discarded_files WHERE id=$1", id) == "0"
	}
	image := func(id string) string { return "![job.png](file:" + id + ")" }
	save := func(item, text string) {
		t.Helper()
		was := w.query("SELECT description FROM work_items WHERE id=$1", item)
		w.send(t, 204, "member", "/projects/TST/items/"+item+"/description", object{"description": text, "was": was})
	}
	run() // Whatever the scenarios before left.

	t.Run("1 an unsaved draft: kept for a day, then its row and bytes go", func(t *testing.T) {
		young, old := draft("young"), draft("old")
		age(young, "23")
		age(old, "25")
		run()
		if !kept(young) || !gone(old) {
			t.Fatal("young kept:", kept(young), "old gone:", gone(old))
		}
	})
	t.Run("2 a draft saved before the job runs, or while it runs", func(t *testing.T) {
		item := w.add("Saved just in time")
		before, during := draft("before"), draft("during")
		age(before, "25")
		age(during, "25")
		save(item, image(before))
		// A save that is linking a file while the job runs: the job neither waits for it nor takes the file.
		tx, err := w.db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, "INSERT INTO item_attachments(id,item_id,uploaded_by) SELECT $1::uuid,$2::uuid,uploaded_by FROM files WHERE id=$1::uuid", during, item); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { _, err := service.DiscardDrafts(ctx); done <- err }()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal("the job failed beside a save:", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the job waited for a save")
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal("the save failed beside the job:", err)
		}
		run()
		if !kept(before) || !kept(during) {
			t.Fatal("a saved draft was taken:", kept(before), kept(during))
		}
	})
	t.Run("3 a file that lost its last link loses its bytes, not one linked elsewhere", func(t *testing.T) {
		shared, alone, onPage := draft("shared"), draft("alone"), draft("page")
		for _, id := range []string{shared, alone, onPage} {
			age(id, "48")
		}
		first, second := w.add("Deleted later"), w.add("Deleted alone")
		save(first, image(shared))
		save(second, image(alone))
		var page struct{ ID string }
		if err := json.Unmarshal([]byte(w.call(201, "member", http.MethodPost, "/wiki", object{"title": "Job page", "body": image(shared) + image(onPage)})), &page); err != nil {
			t.Fatal(err)
		}
		exec("DELETE FROM work_items WHERE id IN ($1,$2)", first, second)
		run()
		if !kept(shared) || !gone(alone) || !kept(onPage) {
			t.Fatal("after the items went: shared kept", kept(shared), "alone gone", gone(alone))
		}
		w.call(204, "member", http.MethodPost, "/wiki-files/attachments/"+onPage+"/remove", nil)
		w.call(204, "member", http.MethodPost, "/wiki-files/attachments/"+shared+"/remove", nil)
		run()
		if !gone(onPage) || !gone(shared) {
			t.Fatal("the page's files stayed")
		}
	})
	t.Run("4 removed, then restored: the bytes stay", func(t *testing.T) {
		item, id := w.add("Removed and restored"), draft("restored")
		age(id, "48")
		save(item, image(id))
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+item+"/attachments/"+id+"/remove", nil)
		run()
		if !kept(id) {
			t.Fatal("a removed file lost its bytes before it could be restored")
		}
		w.call(204, "member", http.MethodPost, "/projects/TST/items/"+item+"/attachments/"+id+"/restore", nil)
		run()
		if !kept(id) || w.code(t, "viewer", "/files/"+id) != 200 {
			t.Fatal("the restored file is gone")
		}
	})
	t.Run("5 an object already missing, and storage that is down", func(t *testing.T) {
		missing, later := draft("missing"), draft("later")
		age(missing, "48")
		age(later, "48")
		w.stored.Lock()
		delete(w.stored.files, missing)
		w.stored.Unlock()
		if w.code(t, "member", "/files/"+missing) != 410 || w.query("SELECT count(*)::text FROM missing_files WHERE id=$1", missing) != "1" {
			t.Fatal("a missing object is not noted")
		}
		run()
		if !gone(missing) || !gone(later) || w.query("SELECT count(*)::text FROM missing_files WHERE id=$1", missing) != "0" {
			t.Fatal("a missing object stopped the job, or stays listed as missing")
		}
		// Storage down: the file waits ten minutes and is tried again; the run does not loop on it.
		down := draft("down")
		age(down, "48")
		w.stored.failDeletes(true)
		if _, err := service.DiscardDrafts(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := service.ClearDiscardedFile(ctx); err == nil {
			t.Fatal("a failed delete was not reported")
		}
		if more, err := service.ClearDiscardedFile(ctx); more || err != nil {
			t.Fatal("tried again at once:", more, err)
		}
		w.stored.failDeletes(false)
		exec("UPDATE discarded_files SET due_at=now() WHERE id=$1", down)
		run()
		if !gone(down) {
			t.Fatal("not deleted once storage was back")
		}
	})
	t.Run("6 a second run deletes nothing more", func(t *testing.T) {
		item, linked, young := w.add("Twice"), draft("twice"), draft("young twice")
		age(linked, "48")
		save(item, image(linked))
		run()
		count := func(table string) string { return w.query("SELECT count(*)::text FROM " + table) }
		files, objects, discarded := count("files"), len(w.stored.all()), count("discarded_files")
		run()
		if count("files") != files || len(w.stored.all()) != objects || count("discarded_files") != discarded || !kept(linked) || !kept(young) {
			t.Fatal("the second run deleted more")
		}
	})
}
