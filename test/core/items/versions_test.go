//go:build e2e

package items

import (
	"context"
	"slices"
	"strconv"
	"testing"

	"kam/test/harness"
)

// Every save of a description or a comment is a version, written by the server; a deleted comment keeps its versions.
func TestTextVersions(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	var b board
	people.Member.Get(t, project+"/board").Want(200).JSON(&b)
	var made struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, project+"/items", map[string]any{"title": "Versions", "stateId": b.States[0].ID}).Want(201).JSON(&made)
	item := project + "/items/" + made.ID
	versions := func(comment string) string {
		t.Helper()
		var got string
		err := env.DB.QueryRow(context.Background(), `SELECT coalesce(string_agg(v.version||':'||v.body||':'||u.name,' | ' ORDER BY v.version),'')
FROM item_text_versions v JOIN people u ON u.id=v.edited_by WHERE v.item_id=$1::uuid AND v.comment_id IS NOT DISTINCT FROM nullif($2,'')::bigint`, made.ID, comment).Scan(&got)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	// Each save is a version; a save that changes nothing adds none.
	people.Member.Post(t, item+"/description", map[string]any{"description": "First", "was": ""}).Want(204)
	people.Member.Post(t, item+"/description", map[string]any{"description": "First draft", "was": "First"}).Want(204)
	people.Admin.Post(t, item+"/description", map[string]any{"description": "Second", "was": "First draft"}).Want(204)
	people.Admin.Post(t, item+"/description", map[string]any{"description": "Second", "was": "Second"}).Want(204)
	if got, want := versions(""), "1:First:Max Member | 2:First draft:Max Member | 3:Second:Ada Admin"; got != want {
		t.Fatalf("description versions: %q, want %q", got, want)
	}

	// A file the save names is kept with it, though the text does not show it.
	var file string
	if err := env.DB.QueryRow(context.Background(), `WITH f AS (INSERT INTO files(id,file_name,size_bytes,uploaded_by) SELECT gen_random_uuid(),'plan.pdf',1,id FROM people WHERE name='Ada Admin' RETURNING id,uploaded_by)
INSERT INTO item_attachments(id,item_id,uploaded_by,draft) SELECT id,$1::uuid,uploaded_by,true FROM f RETURNING id::text`, made.ID).Scan(&file); err != nil {
		t.Fatal(err)
	}
	people.Admin.Post(t, item+"/description", map[string]any{"description": "Second, with a file", "was": "Second", "files": []string{file}}).Want(204)
	var draft bool
	if err := env.DB.QueryRow(context.Background(), `SELECT draft FROM item_attachments WHERE id=$1::uuid`, file).Scan(&draft); err != nil || draft {
		t.Fatalf("the named file is still a draft (%v)", err)
	}
	// It is in the item's attachment list until a text shows it.
	standalone := func() bool {
		t.Helper()
		var d struct {
			Attachments struct {
				Files []struct {
					ID     string `json:"id"`
					Inline bool   `json:"inline"`
				} `json:"files"`
			} `json:"attachments"`
		}
		people.Viewer.Get(t, item).Want(200).JSON(&d)
		for _, a := range d.Attachments.Files {
			if a.ID == file {
				return !a.Inline
			}
		}
		t.Fatalf("file %s is not listed", file)
		return false
	}
	if !standalone() {
		t.Fatal("a file added by itself is not standalone")
	}
	shown := "Second ![plan](file:" + file + ")"
	people.Admin.Post(t, item+"/description", map[string]any{"description": shown, "was": "Second, with a file"}).Want(204)
	if standalone() {
		t.Fatal("a file the description shows is standalone")
	}
	people.Admin.Post(t, item+"/description", map[string]any{"description": "Second", "was": shown}).Want(204)
	// Once shown, it stays an inline file when the text drops it: older versions show it, and restoring one needs it.
	if standalone() {
		t.Fatal("a file the description showed before is standalone again")
	}

	people.Member.Post(t, item+"/comments", map[string]any{"body": "Hello"}).Want(201)
	d := history(t, people.Member, item)
	var comment string
	for _, h := range d.Comments {
		comment = strconv.FormatInt(h.ID, 10)
	}
	people.Member.Post(t, item+"/comments/"+comment, map[string]any{"body": "Hello again"}).Want(204)
	people.Admin.Post(t, item+"/comments", map[string]any{"body": "A reply", "replyTo": d.Comments[len(d.Comments)-1].ID}).Want(201)
	people.Viewer.Post(t, item+"/comments/"+comment, map[string]any{"body": "Not mine"}).Want(404)
	d = history(t, people.Viewer, item)
	if edits := countEntries(d.Entries, "comment edited", comment); edits != 1 {
		t.Fatalf("%d edits of the comment in the history, want 1", edits)
	}
	var revised struct {
		Description struct {
			Versions int `json:"versions"`
		} `json:"description"`
	}
	people.Viewer.Get(t, item).Want(200).JSON(&revised)
	var more []int64
	for _, one := range d.Comments {
		if one.Versions > 1 {
			more = append(more, one.ID)
		}
	}
	if id, _ := strconv.ParseInt(comment, 10, 64); revised.Description.Versions < 2 || !slices.Equal(more, []int64{id}) {
		t.Fatalf("revised: description %v, comments %v, want the comment %s", revised.Description.Versions, more, comment)
	}
	people.Member.Post(t, item+"/comments/"+comment+"/remove", nil).Want(204)
	if got, want := versions(comment), "1:Hello:Max Member | 2:Hello again:Max Member"; got != want {
		t.Fatalf("comment versions: %q, want %q", got, want)
	}
	var after itemHistory
	read := func() (comments int, deletedRows int) {
		t.Helper()
		after = history(t, people.Viewer, item)
		for _, h := range after.Comments {
			if strconv.FormatInt(h.ID, 10) == comment && h.Deleted == nil {
				comments++
			}
		}
		for _, h := range after.Entries {
			if h.Kind == "comment deleted" && h.Comment != nil && strconv.FormatInt(h.Comment.ID, 10) == comment {
				deletedRows++
			}
		}
		return comments, deletedRows
	}
	if shown, rows := read(); shown != 0 || rows != 1 || len(after.deleted()) != 1 || after.deleted()[0].Author.Name != "Max Member" || after.deleted()[0].Body != nil {
		t.Fatalf("after deleting: %d shown, %d rows, deleted %+v", shown, rows, after.deleted())
	}
	// Anyone who reads the item reads the versions of a deleted comment.
	var listed struct {
		Versions []struct {
			Version int    `json:"version"`
			Body    string `json:"body"`
			Editor  string `json:"editor"`
		} `json:"versions"`
	}
	people.Viewer.Get(t, item+"/versions?comment="+comment).Want(200).JSON(&listed)
	if len(listed.Versions) != 2 || listed.Versions[0].Body != "Hello again" || listed.Versions[1].Editor != "Max Member" {
		t.Fatalf("versions %+v", listed.Versions)
	}
	people.Viewer.Get(t, item+"/versions").Want(200).JSON(&listed)
	if len(listed.Versions) != 6 || listed.Versions[0].Body != "Second" {
		t.Fatalf("description versions %+v", listed.Versions)
	}

	// Its author brings it back; it tells nobody again.
	people.Viewer.Post(t, item+"/comments/"+comment+"/restore", nil).Want(404)
	people.Member.Post(t, item+"/comments/"+comment+"/restore", nil).Want(204)
	// The history only grows: the deletion stays in it and the restore follows.
	restored := 0
	if shown, rows := read(); shown != 1 || rows != 1 || len(after.deleted()) != 0 {
		t.Fatalf("after restoring: %d shown, %d rows, deleted %+v", shown, rows, after.deleted())
	}
	for _, h := range after.Entries {
		if h.Kind == "comment restored" && h.Comment != nil && strconv.FormatInt(h.Comment.ID, 10) == comment {
			restored++
		}
	}
	if restored != 1 {
		t.Fatalf("after restoring: %d restored rows, want 1", restored)
	}

	// Only whoever manages the project deletes it for good, and its reply stays.
	people.Member.Post(t, item+"/comments/"+comment+"/remove", nil).Want(204)
	people.Member.Post(t, item+"/comments/"+comment+"/purge", nil).Want(404)
	people.Admin.Post(t, item+"/comments/"+comment+"/purge", nil).Want(204)
	if shown, rows := read(); shown != 0 || rows != 0 || len(after.deleted()) != 0 || versions(comment) != "" {
		t.Fatalf("after deleting for good: %d shown, %d rows, deleted %+v", shown, rows, after.deleted())
	}
	replies := 0
	for _, h := range after.Comments {
		if h.Deleted == nil {
			replies++
		}
	}
	if replies != 1 {
		t.Fatalf("%d comments left, want the reply", replies)
	}
}

func countEntries(history []logEntry, kind, comment string) (n int) {
	for _, h := range history {
		if h.Kind == kind && h.Comment != nil && strconv.FormatInt(h.Comment.ID, 10) == comment {
			n++
		}
	}
	return n
}
