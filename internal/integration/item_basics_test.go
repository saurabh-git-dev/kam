package integration

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	boardq "kam/internal/core/board/queries"
	itemsq "kam/internal/core/items/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/files"
	"kam/internal/core/items"
	"kam/internal/core/wiki"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestItemBasics(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_ITEMS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_ITEMS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	query := func(sql string, args ...any) string {
		t.Helper()
		var value string
		if err := db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return value
	}
	// The database itself keeps the order of items, whoever writes to it.
	if _, err := db.Exec(ctx, `
INSERT INTO people(email,name) VALUES('first@example.test','First');
INSERT INTO projects(key,name) VALUES('OLD','Order');
INSERT INTO project_states(project_id,name,state_group,position) SELECT id,'To do','unstarted',0 FROM projects WHERE key='OLD';
INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT s.project_id,n,title,s.id,u.id FROM project_states s CROSS JOIN people u CROSS JOIN (VALUES (1,'Parent'),(2,'Child'),(3,'Second parent')) i(n,title)
 WHERE s.name='To do' AND u.email='first@example.test';
INSERT INTO item_relations(project_id,source_id,target_id,kind)
 SELECT c.project_id,c.id,p.id,'parent' FROM work_items c CROSS JOIN work_items p WHERE c.title='Child' AND p.title='Parent';`); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ child, parent, constraint string }{
		{"Child", "Second parent", "work_item_single_parent"},
		{"Parent", "Child", "item_parent_acyclic"},
		{"Parent", "Parent", "item_parent_acyclic"},
	} {
		_, err := db.Exec(ctx, `INSERT INTO item_relations(project_id,source_id,target_id,kind)
      SELECT c.project_id,c.id,p.id,'parent' FROM work_items c CROSS JOIN work_items p WHERE c.title=$1 AND p.title=$2`, test.child, test.parent)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != test.constraint {
			t.Fatalf("expected %s, got %v", test.constraint, err)
		}
	}

	q := newTestQueries(db)
	people := map[string]uuid.UUID{}
	for _, name := range []string{"owner", "member", "viewer", "outsider"} {
		people[name] = uuid.New()
		if _, err := db.Exec(ctx, "WITH x(id,email,name,role) AS (VALUES ($1::uuid,$2,$3,'member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,role FROM x", people[name], name+"@example.test", name); err != nil {
			t.Fatal(err)
		}
		if err := startTestSession(ctx, q, name, people[name]); err != nil {
			t.Fatal(err)
		}
	}
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: people["owner"]})
	if err != nil {
		t.Fatal(err)
	}
	other, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "SEC", Name: "Private work", CreatorID: people["outsider"]})
	if err != nil {
		t.Fatal(err)
	}
	for name, role := range map[string]string{"member": "member", "viewer": "viewer"} {
		if _, err := db.Exec(ctx, "INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,$3)", project.ID, people[name], role); err != nil {
			t.Fatal(err)
		}
	}
	bucket, stored := newTestStorage(t)
	s := app.App{DB: db, Attachments: bucket, Origin: "https://kam.example.test"}
	handler := core.Handler(s)
	call := func(want int, name, method, path string, body any) string {
		t.Helper()
		encoded, _ := json.Marshal(body)
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(string(encoded)))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		req.Header.Set("Origin", s.Origin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s %s: got %d, want %d: %s", name, method, path, res.Code, want, res.Body)
		}
		return res.Body.String()
	}
	type object = map[string]any
	t.Run("workspace pages", func(t *testing.T) {
		var page struct{ ID string }
		if err := json.Unmarshal([]byte(call(201, "owner", "POST", "/wiki", object{"title": "Guide", "body": "# Start"})), &page); err != nil {
			t.Fatal(err)
		}
		call(201, "member", "POST", "/wiki", object{"title": "Chapter", "parentId": page.ID})
		call(404, "member", "POST", "/wiki", object{"title": "Invalid parent", "parentId": uuid.NewString()})
		call(200, "member", "POST", "/wiki/"+page.ID, object{"title": "Updated", "revision": 1})
		call(409, "owner", "POST", "/wiki/"+page.ID, object{"title": "Conflict", "revision": 1})
		call(200, "owner", "POST", "/wiki/"+page.ID, object{"title": "Long", "revision": 2, "body": strings.Repeat("é", wiki.WikiTextLimit)})
		if wrong := call(422, "owner", "POST", "/wiki/"+page.ID, object{"title": "Longer", "revision": 3, "body": strings.Repeat("é", wiki.WikiTextLimit+1)}); !strings.Contains(wrong, `"pointer":"#/body"`) {
			t.Errorf("a page too long: %s", wrong)
		}
		if !strings.Contains(call(200, "owner", "GET", "/wiki", nil), "Chapter") {
			t.Fatal("missing page")
		}
		if _, err := db.Exec(ctx, "UPDATE members SET role='viewer' WHERE person_id=$1", people["outsider"]); err != nil {
			t.Fatal(err)
		}
		call(200, "outsider", "GET", "/wiki/"+page.ID, nil)
		call(403, "outsider", "POST", "/wiki", object{"title": "Denied"})

		// Search finds pages by title and text. A deleted page disappears everywhere until it is restored.
		var chapter struct{ ID string }
		if err := json.Unmarshal([]byte(call(201, "member", "POST", "/wiki", object{"title": "Zebra crossing", "body": "About giraffes", "parentId": page.ID})), &chapter); err != nil {
			t.Fatal(err)
		}
		found := func(want bool) {
			t.Helper()
			for _, words := range []string{"zebra", "giraffe"} {
				if got := call(200, "outsider", "GET", "/search?q="+words, nil); strings.Contains(got, chapter.ID) != want {
					t.Fatalf("searching for %s: want %v, got %s", words, want, got)
				}
			}
		}
		found(true)
		call(404, "outsider", "POST", "/wiki/"+chapter.ID+"/delete", nil)
		if got := call(409, "owner", "POST", "/wiki/"+page.ID+"/delete", nil); !strings.Contains(got, "pages under it") {
			t.Fatal(got)
		}
		call(204, "member", "POST", "/wiki/"+chapter.ID+"/delete", nil)
		call(404, "member", "POST", "/wiki/"+chapter.ID+"/delete", nil)
		found(false)
		call(404, "owner", "GET", "/wiki/"+chapter.ID, nil)
		call(404, "owner", "POST", "/wiki/"+chapter.ID, object{"title": "Late", "revision": 1})
		call(404, "owner", "POST", "/wiki", object{"title": "Under a deleted page", "parentId": chapter.ID})
		if got := call(200, "owner", "GET", "/wiki", nil); strings.Count(got, chapter.ID) != 1 || !strings.Contains(got, "deletedBy") {
			t.Fatalf("a deleted page should only be in the list to restore: %s", got)
		}
		if got := call(200, "outsider", "GET", "/wiki", nil); strings.Contains(got, chapter.ID) || strings.Contains(got, people["owner"].String()) {
			t.Fatal("a viewer sees deleted pages or the list of people")
		}
		call(404, "outsider", "POST", "/wiki/"+chapter.ID+"/restore", nil)
		call(204, "owner", "POST", "/wiki/"+chapter.ID+"/restore", nil)
		call(404, "owner", "POST", "/wiki/"+chapter.ID+"/restore", nil)
		found(true)
		if query("SELECT (parent_id IS NOT NULL)::text FROM wiki_pages WHERE title='Zebra crossing'") != "true" {
			t.Fatal("the page should return to its place")
		}
		if _, err := db.Exec(ctx, "UPDATE members SET role='member' WHERE person_id=$1", people["outsider"]); err != nil {
			t.Fatal(err)
		}

		setRole := func(role string) {
			if _, err := db.Exec(ctx, "UPDATE members SET role=$2 WHERE person_id=$1", people["owner"], role); err != nil {
				t.Fatal(err)
			}
		}
		// Private pages. Nobody else gets anything from them, admins included.
		write := func(who, title string, more object) string {
			t.Helper()
			more["title"], more["body"] = title, "Quokka facts in "+title
			var made struct{ ID string }
			if err := json.Unmarshal([]byte(call(201, who, "POST", "/wiki", more)), &made); err != nil {
				t.Fatal(err)
			}
			return made.ID
		}
		secret := write("member", "Secret plan", object{"private": true})
		under := write("member", "Secret detail", object{"parentId": secret})
		sees := func(who, id string, want bool) {
			t.Helper()
			status := 200
			if !want {
				status = 404
			}
			call(status, who, "GET", "/wiki/"+id, nil)
			for _, path := range []string{"/wiki", "/search?q=quokka"} {
				if got := call(200, who, "GET", path, nil); strings.Contains(got, id) != want {
					t.Fatalf("%s in %s: want %v, got %s", who, path, want, got)
				}
			}
		}
		closed := func(who, id string) {
			t.Helper()
			sees(who, id, false)
			path := "/wiki/" + id
			call(404, who, "POST", path, object{"title": "Taken", "revision": 1})
			call(404, who, "POST", path+"/delete", nil)
			call(404, who, "POST", path+"/move", object{})
			call(404, who, "POST", path+"/comments", object{"body": "Hello", "quote": "facts"})
			call(404, who, "POST", "/wiki", object{"title": "Under it", "parentId": id})
			call(404, who, "POST", "/wiki/"+page.ID+"/move", object{"parentId": id})
		}
		move := func(want int, who, id string, where object) string {
			t.Helper()
			return call(want, who, "POST", "/wiki/"+id+"/move", where)
		}
		setRole("admin")
		for _, id := range []string{secret, under} {
			sees("member", id, true)
			closed("owner", id)
			closed("outsider", id)
		}
		// Its deleted page is in nobody else's list either.
		call(204, "member", "POST", "/wiki/"+under+"/delete", nil)
		if got := call(200, "member", "GET", "/wiki", nil); !strings.Contains(got, under) {
			t.Fatal("the owner cannot restore a private page")
		}
		sees("owner", secret, false)
		if strings.Contains(call(200, "owner", "GET", "/wiki", nil), under) {
			t.Fatal("an admin sees a deleted private page")
		}
		call(404, "owner", "POST", "/wiki/"+under+"/restore", nil)
		call(204, "member", "POST", "/wiki/"+under+"/restore", nil)

		// Sharing takes the pages under it along. So does taking them back, for the person who made them all.
		move(204, "member", secret, object{"private": false})
		sees("owner", secret, true)
		sees("outsider", under, true)
		setRole("member")
		move(403, "owner", secret, object{"private": true})
		sees("member", secret, true)
		others := write("outsider", "Added by someone else", object{"parentId": under})
		if got := move(403, "member", secret, object{"private": true}); !strings.Contains(got, "Only someone who manages the wiki") {
			t.Fatal(got)
		}
		sees("outsider", others, true)
		sees("owner", secret, true)
		// Deleted pages keep their place in the list of who could restore them.
		call(204, "outsider", "POST", "/wiki/"+others+"/delete", nil)
		move(204, "member", secret, object{"private": true})
		closed("owner", under)
		call(204, "outsider", "POST", "/wiki/"+others+"/restore", nil)
		sees("owner", others, true)
		if got := query("SELECT (parent_id IS NULL)::text FROM wiki_pages WHERE id=$1", others); got != "true" {
			t.Fatal("a shared page came back under a private one")
		}
		// Pages from before their maker was recorded are still listed, and only an admin can hide them.
		if _, err := db.Exec(ctx, "UPDATE wiki_pages SET created_by=NULL WHERE id=$1", others); err != nil {
			t.Fatal(err)
		}
		for _, who := range []string{"owner", "outsider", "member"} {
			sees(who, others, true)
		}
		move(403, "outsider", others, object{"private": true})
		// An admin can take a page away from everyone, and it is then theirs.
		setRole("admin")
		move(204, "owner", others, object{"private": true})
		closed("outsider", others)
		closed("member", others)
		move(204, "owner", others, object{"parentId": page.ID, "private": true})
		sees("member", others, true)
		setRole("member")

		// Under another page, a page is like that one. It cannot be under itself.
		move(409, "member", secret, object{"parentId": under})
		move(409, "member", secret, object{"parentId": secret})
		move(404, "member", secret, object{"parentId": uuid.NewString()})
		move(204, "member", under, object{"parentId": page.ID, "private": true})
		sees("owner", under, true)
		move(204, "member", under, object{"parentId": secret})
		closed("owner", under)
		if _, err := db.Exec(ctx, "UPDATE members SET role='viewer' WHERE person_id=$1", people["member"]); err != nil {
			t.Fatal(err)
		}
		call(200, "member", "GET", "/wiki/"+secret, nil)
		move(404, "member", secret, object{"private": false})
		if _, err := db.Exec(ctx, "UPDATE members SET role='member' WHERE person_id=$1", people["member"]); err != nil {
			t.Fatal(err)
		}
		sees("owner", secret, false)
	})
	post := func(want int, name, path string, body any) string {
		t.Helper()
		return call(want, name, http.MethodPost, "/projects/TST"+path, body)
	}
	state := func(group string) string {
		return query("SELECT id::text FROM project_states WHERE project_id=$1 AND state_group=$2", project.ID, group)
	}
	add := func(title string) string {
		t.Helper()
		var item struct{ ID string }
		if err := json.Unmarshal([]byte(post(201, "owner", "/items", map[string]any{"title": title, "stateId": state("backlog")})), &item); err != nil {
			t.Fatal(err)
		}
		return item.ID
	}
	a, b, c := add("Alpha"), add("Beta"), add("Gamma")
	t.Run("workspace references respect both projects", func(t *testing.T) {
		ext, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "EXT", Name: "External", CreatorID: people["owner"]})
		if err != nil {
			t.Fatal(err)
		}
		var row, rel struct{ ID string }
		if err := json.Unmarshal([]byte(call(201, "owner", "POST", "/projects/EXT/items", object{"title": "External item", "stateId": query("SELECT id::text FROM project_states WHERE project_id=$1 AND state_group='backlog'", ext.ID)})), &row); err != nil {
			t.Fatal(err)
		}
		path := "/items/" + a
		if err := json.Unmarshal([]byte(post(201, "owner", path+"/relations", object{"kind": "blocked_by", "otherId": row.ID})), &rel); err != nil {
			t.Fatal(err)
		}
		post(404, "member", path+"/relations/"+rel.ID+"/remove", object{})
		post(204, "owner", path+"/parent", object{"parentId": row.ID})
		post(404, "member", path+"/parent", object{"parentId": b})
		post(404, "member", path+"/parent", object{"parentId": ""})
		if !strings.Contains(call(200, "member", "GET", "/projects/TST/board", nil), `"parentRestricted":true`) {
			t.Fatal("missing restricted parent indicator")
		}
		backlog := query("SELECT name FROM project_states WHERE project_id=$1 AND state_group='backlog'", ext.ID)
		checkKeys := func(want ...string) {
			t.Helper()
			body := call(200, "member", "GET", "/projects/TST/board", nil)
			var board struct {
				RestrictedRelations []boardq.RestrictedRelationKeysRow
			}
			if err := json.Unmarshal([]byte(body), &board); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(body, "External item") || strings.Contains(body, row.ID) || len(board.RestrictedRelations) != len(want) {
				t.Fatal("unexpected restricted relation details")
			}
			for _, direction := range want {
				found := false
				for _, ref := range board.RestrictedRelations {
					// Its status shows, but nothing else (ATL-216).
					if ref.ItemID.String() == a && ref.Direction == direction && ref.DisplayKey == "EXT-1" && ref.State == backlog && ref.Icon != "" {
						found = true
					}
				}
				if !found {
					t.Fatalf("missing restricted %s", direction)
				}
			}
		}
		checkKeys("Parent", "Blocked by")
		call(409, "owner", "POST", "/projects/EXT/items/"+row.ID+"/parent", object{"parentId": a})
		for _, suffix := range []string{"/board", path, "/relation-items"} {
			for _, actor := range []string{"owner", "member"} {
				body := call(200, actor, "GET", "/projects/TST"+suffix, nil)
				if strings.Contains(body, row.ID) != (actor == "owner") {
					t.Fatalf("incorrect visibility for %s on %s", actor, suffix)
				}
			}
		}
		post(204, "owner", path+"/parent", object{"parentId": ""})
		call(204, "owner", "POST", "/projects/EXT/items/"+row.ID+"/parent", object{"parentId": a})
		post(200, "owner", path+"/relations/"+rel.ID, object{"kind": "blocks", "otherId": row.ID})
		checkKeys("Sub-item", "Blocks")
		call(204, "owner", "POST", "/projects/EXT/items/"+row.ID+"/parent", object{"parentId": ""})
		call(204, "owner", "POST", "/projects/EXT/items/"+row.ID+"/relations/"+rel.ID+"/remove", object{})
	})
	t.Run("relation candidates come a page at a time and follow the search", func(t *testing.T) {
		ext := query("SELECT id::text FROM projects WHERE key='EXT'")
		backlog := query("SELECT id::text FROM project_states WHERE project_id=$1 AND state_group='backlog'", ext)
		for i := range 55 {
			call(201, "owner", "POST", "/projects/EXT/items", object{"title": fmt.Sprintf("Candidate %02d", i), "stateId": backlog})
		}
		type candidate struct {
			Number int32
			Title  string
		}
		list := func(actor, search string) []candidate {
			t.Helper()
			var rows []candidate
			if err := json.Unmarshal(listItems(call(200, actor, "GET", "/projects/TST/relation-items?search="+url.QueryEscape(search), nil)), &rows); err != nil {
				t.Fatal(err)
			}
			return rows
		}
		if rows := list("owner", ""); len(rows) != 50 {
			t.Fatalf("got %d candidates, want a page of 50", len(rows))
		}
		if rows := list("owner", "candidate 07"); len(rows) != 1 || rows[0].Title != "Candidate 07" {
			t.Fatalf("title search: %+v", rows)
		}
		if rows := list("owner", " ext-2 "); len(rows) == 0 || rows[0].Number != 2 {
			t.Fatalf("key search should put EXT-2 first: %+v", rows)
		}
		if rows := list("member", ""); len(rows) != 0 {
			t.Fatal("candidates from a project the caller cannot write to")
		}
		// The board still gets every linked row, with no page limit.
		if strings.Contains(call(200, "owner", "GET", "/projects/TST/board", nil), "Candidate") {
			t.Fatal("unlinked candidates leaked into the board")
		}
	})
	t.Run("attachment metadata follows item access", func(t *testing.T) {
		itemID := uuid.MustParse(a)
		upload := itemsq.AddAttachmentParams{AttachmentID: uuid.New(), Key: "TST", Actor: people["member"], ItemID: itemID, FileName: "Notes.txt", SizeBytes: 12, MediaType: "text/plain", Digest: strings.Repeat("a", 64), Modified: 1700000000000}
		if _, err := q.AddAttachment(ctx, upload); err != nil {
			t.Fatal(err)
		}
		list := func(person string) []itemsq.ListAttachmentsRow {
			rows, err := q.ListAttachments(ctx, itemsq.ListAttachmentsParams{ItemID: itemID, Key: "TST", Actor: people[person]})
			if err != nil {
				t.Fatal(err)
			}
			return rows
		}
		rows := list("viewer")
		if len(rows) != 1 || rows[0].MediaType != upload.MediaType || rows[0].Sha256 != upload.Digest || rows[0].ModifiedMs != upload.Modified || rows[0].Uploader != "member" || !rows[0].CreatedAt.Valid {
			t.Fatal("missing upload details")
		}
		if len(list("outsider")) != 0 {
			t.Fatal("private upload metadata visible outside project")
		}
		// A comment takes only its author's own new files, and they go when it goes.
		comment := "/items/" + a + "/comments"
		other := upload
		other.AttachmentID, other.Actor = uuid.New(), people["owner"]
		if _, err := q.AddAttachment(ctx, other); err != nil {
			t.Fatal(err)
		}
		post(404, "member", comment, object{"body": "Not mine", "files": []string{other.AttachmentID.String()}})
		post(422, "member", comment, object{"body": " "})
		post(201, "member", comment, object{"body": "", "files": []string{upload.AttachmentID.String()}})
		post(404, "member", comment, object{"body": "Again", "files": []string{upload.AttachmentID.String()}})
		commentID := query("SELECT id::text FROM item_comments WHERE body='Attached 1 file.'")
		if rows = list("viewer"); len(rows) != 2 || fmt.Sprint(rows[0].CommentID) != commentID || rows[1].CommentID != 0 {
			t.Fatal("wrong comment on the files", rows)
		}
		// Its author can swap files later. Nobody else can, and a file from elsewhere is refused.
		swapped := upload
		swapped.AttachmentID = uuid.New()
		if _, err := q.AddAttachment(ctx, swapped); err != nil {
			t.Fatal(err)
		}
		edit := comment + "/" + commentID
		post(404, "owner", edit, object{"body": "Mine now", "removeFiles": []string{upload.AttachmentID.String()}})
		post(404, "member", edit, object{"body": "x", "removeFiles": []string{other.AttachmentID.String()}})
		post(422, "member", edit, object{"body": "", "removeFiles": []string{upload.AttachmentID.String()}})
		if len(list("viewer")) != 3 {
			t.Fatal("a refused edit changed files")
		}
		post(204, "member", edit, object{"body": "", "files": []string{swapped.AttachmentID.String()}, "removeFiles": []string{upload.AttachmentID.String()}})
		if query("SELECT string_agg(a.id::text,',') FROM item_attachments a JOIN item_comments h ON h.id=a.comment_id WHERE a.deleted_at IS NULL AND h.edited_at IS NOT NULL AND h.body='Attached 1 file.'") != swapped.AttachmentID.String() {
			t.Fatal("wrong files after the edit")
		}
		deleted := func(id uuid.UUID) bool {
			return query("SELECT (deleted_at IS NOT NULL)::text FROM item_attachments WHERE id=$1::text::uuid", id.String()) == "true"
		}
		if !deleted(upload.AttachmentID) {
			t.Fatal("a file taken off a comment is not marked deleted")
		}
		upload = swapped
		post(204, "member", comment+"/"+commentID+"/remove", nil)
		if rows = list("viewer"); len(rows) != 1 || !deleted(upload.AttachmentID) || query("SELECT count(*)::text FROM discarded_files") != "0" {
			t.Fatal("the deleted comment's file is not kept, marked deleted", rows)
		}
		upload = other
		_, err := q.RemoveAttachment(ctx, itemsq.RemoveAttachmentParams{AttachmentID: upload.AttachmentID, ItemID: itemID, Key: "TST", Actor: upload.Actor})
		if err != nil || len(list("viewer")) != 0 {
			t.Fatal("removed upload metadata still visible", err)
		}
	})
	var relation struct{ ID string }
	if err := json.Unmarshal([]byte(post(201, "owner", "/items/"+a+"/relations", object{"kind": "blocks", "otherId": b})), &relation); err != nil {
		t.Fatal(err)
	}
	post(404, "owner", "/items/"+c+"/relations/"+relation.ID, object{"kind": "related", "otherId": a})
	post(200, "owner", "/items/"+a+"/relations/"+relation.ID, object{"kind": "blocked_by", "otherId": c})
	if query("SELECT source_id::text FROM item_relations WHERE id=$1", relation.ID) != c {
		t.Fatal("wrong direction after edit")
	}
	post(204, "owner", "/items/"+a+"/relations/"+relation.ID+"/remove", object{})
	post(204, "owner", "/items/"+b+"/parent", object{"parentId": a})
	post(204, "owner", "/items/"+c+"/parent", object{"parentId": b})
	post(409, "owner", "/items/"+a+"/parent", object{"parentId": c})
	post(204, "owner", "/items/"+c+"/parent", object{"parentId": a})
	post(204, "owner", "/items/"+b+"/parent", object{"parentId": ""})
	post(204, "owner", "/items/"+c+"/parent", object{"parentId": ""})

	t.Run("Wiki versions and shared drafts", func(t *testing.T) {
		read := func(text string) (out struct {
			ID, Draft                    string
			Revision, PageRevision, Last int
			Changed                      bool
			Steps                        []struct {
				ID   int
				Data []byte
			}
			People []struct{ Name, Place string }
		}) {
			t.Helper()
			if err := json.Unmarshal([]byte(text), &out); err != nil {
				t.Fatal(err, text)
			}
			return out
		}
		as := func(role string) {
			if _, err := db.Exec(ctx, "UPDATE members SET role=$2 WHERE person_id=$1", people["outsider"], role); err != nil {
				t.Fatal(err)
			}
		}
		as("viewer")
		defer as("member")
		page := read(call(201, "owner", "POST", "/wiki", object{"title": "Secret plan", "body": "Mine", "private": true})).ID
		at := "/wiki/" + page
		call(200, "owner", "POST", at, object{"title": "Secret plan", "body": "Still mine", "revision": 1})
		call(404, "member", "GET", at+"/versions", nil)
		call(404, "member", "POST", at+"/draft", object{"client": 1, "revision": 2, "seed": []byte("x")})
		call(404, "member", "GET", at+"/draft/events", nil)
		call(204, "owner", "POST", at+"/move", object{"private": false})
		call(200, "member", "POST", at, object{"title": "Open plan", "body": "Ours", "revision": 2})
		if got := call(200, "member", "GET", at+"/versions", nil); strings.Count(got, "revision") != 2 || strings.Contains(got, `"revision":1`) {
			t.Fatal("sharing a page does not share what it said before", got)
		}
		call(404, "member", "GET", at+"/versions/1", nil)
		if got := call(200, "member", "GET", at+"/versions/2", nil); !strings.Contains(got, "Still mine") {
			t.Fatal(got)
		}
		if got := call(200, "owner", "GET", at+"/versions/1", nil); !strings.Contains(got, `"Mine"`) {
			t.Fatal(got)
		}
		// Writing together.
		draft := at + "/draft"
		call(204, "owner", "POST", draft, object{"client": 1})
		call(409, "owner", "POST", draft, object{"client": 1, "revision": 2, "seed": []byte("old")})
		first := read(call(200, "owner", "POST", draft, object{"client": 1, "revision": 3, "seed": []byte("seed"), "place": "here"}))
		second := read(call(200, "member", "POST", draft, object{"client": 2, "revision": 3, "seed": []byte("too late")}))
		if first.Changed || second.Draft != first.Draft || len(second.Steps) != 1 || string(second.Steps[0].Data) != "seed" || len(second.People) != 1 || second.People[0].Place != "here" {
			t.Fatal("the second one joins the draft of the first", first, second)
		}
		call(404, "outsider", "POST", draft, object{"client": 3})
		if got := call(200, "outsider", "GET", at, nil); !strings.Contains(got, `"writers":["`) {
			t.Fatal("readers see who writes", got)
		}
		// Nobody moves the mark of someone else.
		call(200, "member", "POST", draft, object{"draft": first.Draft, "client": 1, "place": "fake"})
		both := read(call(200, "member", "POST", draft, object{"draft": first.Draft, "client": 2, "after": second.Last, "steps": [][]byte{[]byte("a"), []byte("b")}}))
		if !both.Changed || len(both.Steps) != 2 || both.People[0].Place != "here" {
			t.Fatal(both)
		}
		call(409, "owner", "POST", draft, object{"draft": uuid.NewString(), "client": 1, "steps": [][]byte{[]byte("lost")}})
		call(200, "owner", "POST", at, object{"title": "Open plan", "body": "Ours, together", "revision": 3, "draft": first.Draft, "step": both.Steps[0].ID})
		now := read(call(200, "owner", "POST", draft, object{"draft": first.Draft, "client": 1}))
		if now.Revision != 4 || now.PageRevision != 4 || !now.Changed || len(now.Steps) != 3 {
			t.Fatal("a change made while publishing stays a change", now)
		}
		now = read(call(200, "owner", "POST", draft, object{"draft": first.Draft, "client": 1, "compact": []byte("all"), "upto": both.Last}))
		if len(now.Steps) != 1 || string(now.Steps[0].Data) != "all" || now.Steps[0].ID != both.Last {
			t.Fatal("one step takes the place of the others", now)
		}
		// With changes a draft waits for its writers, without any it goes away with the last one.
		for who, client := range map[string]int{"owner": 1, "member": 2} {
			call(204, who, "POST", draft, object{"draft": first.Draft, "client": client, "leave": true})
		}
		if got := read(call(200, "owner", "POST", draft, object{"client": 1})); got.Draft != first.Draft {
			t.Fatal("the draft is lost", got)
		}
		call(200, "owner", "POST", at, object{"title": "Open plan", "body": "Done", "revision": 4, "draft": first.Draft, "step": both.Last})
		call(204, "owner", "POST", draft, object{"draft": first.Draft, "client": 1, "leave": true})
		call(204, "owner", "POST", draft, object{"client": 1})
		again := read(call(200, "owner", "POST", draft, object{"client": 1, "revision": 5, "seed": []byte("seed")}))
		call(404, "outsider", "POST", draft+"/discard", object{"draft": again.Draft})
		call(204, "member", "POST", draft+"/discard", object{"draft": again.Draft})
		call(409, "owner", "POST", draft, object{"draft": again.Draft, "client": 1})
	})

	t.Run("Replies", func(t *testing.T) {
		say := func(want int, who, text, to string) string {
			t.Helper()
			body := object{"body": text}
			if to != "" {
				body["replyTo"] = json.Number(to)
			}
			post(want, who, "/items/"+a+"/comments", body)
			return query("SELECT id::text||' '||coalesce(reply_to::text,'-') FROM item_comments ORDER BY id DESC LIMIT 1")
		}
		heard := func(email, comment string) bool {
			t.Helper()
			return query("SELECT EXISTS(SELECT 1 FROM inbox_entries e JOIN people p ON p.id=e.recipient WHERE p.email=$1 AND e.activity_id=$2)::text", email, comment) == "true"
		}
		post(204, "member", "/items/"+a+"/watch", object{"watching": false})
		first, _, _ := strings.Cut(say(201, "member", "Which colour?", ""), " ")
		id, root, _ := strings.Cut(say(201, "owner", "Blue", first), " ")
		if root != first || !heard("member@example.test", id) {
			t.Fatal("the author of a comment hears about a reply, also without watching", root)
		}
		second, root, _ := strings.Cut(say(201, "member", "Light blue?", id), " ")
		if root != first || heard("member@example.test", second) {
			t.Fatal("an answer to a reply stays in the thread, and nobody hears about their own", root)
		}
		if query("SELECT answers::text FROM item_comments WHERE id=$1::text::bigint", second) != id {
			t.Fatal("a reply knows which one it answers")
		}
		say(404, "owner", "Nowhere", "999999")
		post(404, "owner", "/items/"+b+"/comments", object{"body": "Wrong item", "replyTo": json.Number(first)})
		post(204, "member", "/items/"+a+"/comments/"+first+"/remove", nil)
		if _, root, _ = strings.Cut(say(201, "owner", "Still here", id), " "); root != first {
			t.Fatal("a thread stays together without its first comment", root)
		}
		if _, err := db.Exec(ctx, "DELETE FROM inbox_entries WHERE activity_id>=$1::text::bigint", first); err != nil {
			t.Fatal(err)
		}
		post(204, "member", "/items/"+a+"/watch", object{"watching": true})
	})

	// Blocked work: the rule of the project, who hears that it is free again, and blockers that stay private.
	t.Run("BlockedWork", func(t *testing.T) {
		var done, open string
		if err := db.QueryRow(ctx, "SELECT (SELECT id::text FROM project_states WHERE project_id=p.id AND state_group='completed' LIMIT 1),(SELECT id::text FROM project_states WHERE project_id=p.id AND state_group='backlog' LIMIT 1) FROM projects p WHERE key='TST'").Scan(&done, &open); err != nil {
			t.Fatal(err)
		}
		move := func(want int, who, item, state string, anyway bool) string {
			t.Helper()
			return post(want, who, "/items/"+item+"/move", object{"stateId": state, "anyway": anyway})
		}
		was := func(item string) string {
			t.Helper()
			return query("SELECT coalesce((SELECT new_value FROM item_activities WHERE item_id=$1 AND field='blocked' ORDER BY id DESC LIMIT 1),'-')", item)
		}
		waiting := func(item string) string {
			t.Helper()
			return query("SELECT count(*)::text FROM inbox_queue q JOIN item_activities x ON x.id=q.activity_id WHERE x.item_id=$1 AND x.field='blocked'", item)
		}
		move(204, "owner", a, open, false)
		move(204, "owner", b, open, false)
		var link struct{ ID string }
		if err := json.Unmarshal([]byte(post(201, "owner", "/items/"+b+"/relations", object{"kind": "blocked_by", "otherId": a})), &link); err != nil {
			t.Fatal(err)
		}
		if was(b) != "blocked" || waiting(b) != "0" {
			t.Fatal("a new blocker belongs in the history and is no news")
		}
		if got := move(409, "member", b, done, false); !strings.Contains(got, `"rule":"warn"`) || !strings.Contains(got, `"hidden":0`) || !strings.Contains(got, "TST-") {
			t.Fatal(got)
		}
		post(409, "member", "/items/"+b+"/place", object{"stateId": done})
		post(204, "member", "/bulk-move", object{"itemIds": []string{a, b}, "stateId": done})
		if was(b) != "blocked" {
			t.Fatal("finished work is not news any more", was(b))
		}
		move(204, "owner", b, open, false)
		move(204, "owner", a, open, false)
		move(204, "member", b, done, true)
		move(204, "owner", b, open, false)
		post(404, "member", "/blocked-rule", object{"rule": "strict"})
		post(422, "owner", "/blocked-rule", object{"rule": "maybe"})
		post(204, "owner", "/blocked-rule", object{"rule": "strict"})
		move(409, "owner", b, done, true)
		post(204, "owner", "/blocked-rule", object{"rule": "inform"})
		move(204, "owner", b, done, false)
		move(204, "owner", b, open, false)
		post(204, "owner", "/blocked-rule", object{"rule": "warn"})

		// The last blocker is finished, opened again, and finished: only people who follow the item hear it, and once.
		if _, err := db.Exec(ctx, "DELETE FROM inbox_queue"); err != nil {
			t.Fatal(err)
		}
		post(204, "owner", "/items/"+b+"/watch", object{"watching": true})
		move(204, "member", a, done, false)
		if was(b) != "unblocked" || waiting(b) == "0" {
			t.Fatal("nobody hears that the item is free again", was(b), waiting(b))
		}
		move(204, "member", a, open, false)
		if was(b) != "blocked" || waiting(b) != "0" {
			t.Fatal("the news was not taken back")
		}
		post(204, "member", "/items/"+b+"/relations/"+link.ID+"/remove", object{})
		if was(b) != "unblocked" || waiting(b) == "0" {
			t.Fatal("removing the link frees the item too")
		}

		// A blocker in a project that the person cannot open is counted and not named.
		if _, err := db.Exec(ctx, `WITH made AS (INSERT INTO projects(key,name) VALUES('HID','Hidden') RETURNING id),
 st AS (INSERT INTO project_states(project_id,name,state_group,position) SELECT id,'Later','backlog',0 FROM made RETURNING id,project_id)
 INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT project_id,1,'Secret plan',id,(SELECT id FROM people WHERE email='owner@example.test') FROM st`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT h.project_id,h.id,$1::uuid,'blocks' FROM work_items h WHERE h.title='Secret plan'", b); err != nil {
			t.Fatal(err)
		}
		if got := move(409, "member", b, done, false); !strings.Contains(got, `"hidden":1`) || strings.Contains(got, "HID") || strings.Contains(got, "Secret") {
			t.Fatal(got)
		}
		move(204, "member", b, done, true)
		move(204, "owner", b, open, false)
		if _, err := db.Exec(ctx, "DELETE FROM projects WHERE key='HID'"); err != nil {
			t.Fatal(err)
		}
	})

	// The own fields of a project.
	field := func(body object) string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(post(201, "owner", "/fields", body)), &made); err != nil {
			t.Fatal(err)
		}
		return made.ID
	}
	post(404, "member", "/fields", object{"name": "Mine", "kind": "text"})
	post(422, "owner", "/fields", object{"name": "Mine", "kind": "color"})
	post(422, "owner", "/fields", object{"name": "Size", "kind": "choice", "options": []object{}})
	// A body that breaks a rule names the field (ATL-225).
	if body := post(422, "owner", "/fields", object{"name": "Size", "kind": "choice", "options": []object{{"name": "Small"}, {"name": "small"}}}); !strings.Contains(body, `"pointer":"#/options/1/name"`) {
		t.Fatalf("the second choice is not named: %s", body)
	}
	size := field(object{"name": "Size", "kind": "choice", "hint": "How big", "options": []object{{"name": "Small"}, {"name": "Large"}}})
	post(409, "owner", "/fields", object{"name": "size", "kind": "text"})
	option := func(name string) string {
		return query("SELECT id::text FROM project_field_options WHERE field_id=$1 AND name=$2", size, name)
	}
	small, large := option("Small"), option("Large")
	last := func() string {
		return query("SELECT field||'|'||old_value||'|'||new_value FROM item_activities WHERE item_id=$1 ORDER BY id DESC LIMIT 1", a)
	}
	setField := func(want int, who, id string, value ...string) {
		t.Helper()
		post(want, who, "/items/"+a+"/fields/"+id, object{"value": value})
	}
	setField(404, "viewer", size, small)
	setField(422, "member", size, uuid.NewString())
	setField(422, "member", size, small, large)
	setField(204, "member", size, small)
	setField(204, "member", size, large)
	if got := last(); got != "field:Size|Small|Large" {
		t.Fatal(got)
	}
	entries := query("SELECT count(*)::text FROM item_activities WHERE item_id=$1", a)
	setField(204, "member", size, large)
	if query("SELECT count(*)::text FROM item_activities WHERE item_id=$1", a) != entries {
		t.Fatal("the same value again is no change")
	}
	// A choice that is gone stays where it was used. Unused ones disappear, and its name brings it back.
	post(200, "owner", "/fields/"+size, object{"name": "T-shirt size", "options": []object{{"name": "Medium"}}})
	if query("SELECT count(*)::text FROM project_field_options WHERE field_id=$1 AND name='Small'", size) != "0" || query("SELECT archived::text FROM project_field_options WHERE id=$1", large) != "true" {
		t.Fatal("wrong choices were kept")
	}
	setField(204, "member", size, large)
	setField(204, "member", size, option("Medium"))
	setField(422, "member", size, large)
	setField(204, "member", size)
	if got := last(); got != "field:T-shirt size|Medium|" {
		t.Fatal(got)
	}
	post(200, "owner", "/fields/"+size, object{"name": "T-shirt size", "options": []object{{"id": option("Medium"), "name": "Middle"}, {"name": "large"}}})
	if query("SELECT name FROM project_field_options WHERE id=$1", large) != "large" || option("Middle") == "" {
		t.Fatal("a choice was not renamed or not brought back")
	}
	for kind, values := range map[string][2]string{"text": {"Some words", ""}, "number": {"-2.5", "two"}, "date": {"2026-12-31", "31.12.2026"}, "checkbox": {"yes", "maybe"},
		"link": {"https://example.test/a", "javascript:alert(1)"}, "person": {query("SELECT id::text FROM people WHERE email='member@example.test'"), uuid.NewString()}} {
		id := field(object{"name": "One " + kind, "kind": kind})
		setField(204, "member", id, values[0])
		if values[1] != "" {
			setField(422, "member", id, values[1])
		}
	}
	if got := query("SELECT new_value FROM item_activities WHERE item_id=$1 AND field='field:One person'", a); got == "" || len(got) > 30 {
		t.Fatal("the history holds the name of the person", got)
	}
	several := field(object{"name": "Platforms", "kind": "choices", "options": []object{{"name": "Web"}, {"name": "Phone"}}})
	setField(204, "member", several, query("SELECT id::text FROM project_field_options WHERE name='Phone'"), query("SELECT id::text FROM project_field_options WHERE name='Web'"))
	if got := last(); got != "field:Platforms||Web, Phone" {
		t.Fatal(got)
	}
	// An archived field is hidden and cannot be filled in. Its values come back with it.
	post(200, "owner", "/fields/"+several, object{"name": "Platforms", "archived": true})
	setField(404, "member", several)
	post(200, "owner", "/fields/"+several, object{"name": "Platforms", "archived": false})
	if query("SELECT cardinality(value)::text FROM item_field_values WHERE field_id=$1", several) != "2" {
		t.Fatal("an archived field lost its values")
	}

	// Dates.
	edit := func(want int, name string, extra object) {
		t.Helper()
		body := object{"title": "Alpha", "description": "Plain words", "priority": "none", "assignee": "owner@example.test"}
		maps.Copy(body, extra)
		post(want, name, "/items/"+a, body)
	}
	dates := func() string {
		return query("SELECT coalesce(start_date::text,'-')||' '||coalesce(due_date::text,'-') FROM work_items WHERE id=$1", a)
	}
	edit(204, "owner", object{"startDate": "2026-12-01", "dueDate": "2026-12-20"})
	edit(204, "owner", nil)
	if got := dates(); got != "2026-12-01 2026-12-20" {
		t.Fatalf("leaving dates out must keep them, got %s", got)
	}
	edit(422, "owner", object{"dueDate": "2026-11-20"})
	edit(422, "owner", object{"dueDate": "20/12/2026"})
	edit(404, "viewer", object{"dueDate": "2026-12-25"})
	edit(204, "owner", object{"startDate": ""})
	post(204, "owner", "/bulk-properties", object{"itemIds": []string{a, b}, "dueDate": "2026-12-24"})
	if got := dates(); got != "- 2026-12-24" {
		t.Fatalf("got dates %s", got)
	}

	// Manual order.
	order := func() string {
		t.Helper()
		var board struct{ Items []struct{ Title string } }
		if err := json.Unmarshal([]byte(call(200, "viewer", http.MethodGet, "/projects/TST/board", nil)), &board); err != nil {
			t.Fatal(err)
		}
		titles := []string{}
		for _, item := range board.Items {
			titles = append(titles, item.Title)
		}
		return strings.Join(titles, " ")
	}
	place := func(want int, name, item string, body object) {
		t.Helper()
		post(want, name, "/items/"+item+"/place", body)
	}
	if got := order(); got != "Gamma Beta Alpha" {
		t.Fatalf("new work goes first, got %s", got)
	}
	place(204, "owner", b, object{})
	place(204, "owner", c, object{})
	place(204, "member", c, object{"beforeId": a})
	if got := order(); got != "Gamma Alpha Beta" {
		t.Fatalf("got order %s", got)
	}
	for range 201 { // Always between the same two, which is the hardest case for fractions.
		place(204, "owner", a, object{"beforeId": b})
		place(204, "owner", c, object{"beforeId": b})
	}
	if got := order(); got != "Alpha Gamma Beta" {
		t.Fatalf("got order %s", got)
	}
	place(204, "owner", a, object{"stateId": state("started")})
	if got := order(); got != "Gamma Beta Alpha" || query("SELECT state_id::text FROM work_items WHERE id=$1", a) != state("started") {
		t.Fatalf("got order %s", got)
	}
	place(404, "viewer", a, object{"beforeId": b})
	place(404, "outsider", a, object{"beforeId": b})
	place(422, "owner", a, object{"beforeId": a})
	place(404, "owner", a, object{"stateId": state("backlog"), "beforeId": uuid.NewString()})
	if query("SELECT state_id::text FROM work_items WHERE id=$1", a) != state("started") {
		t.Fatal("a refused move must not change the status")
	}
	d := add("Delta")
	if got := order(); got != "Delta Gamma Beta Alpha" {
		t.Fatalf("new work goes first, got %s", got)
	}

	// Whoever creates an item watches it only when they say so. An assignee does anyway.
	for title, want := range map[string]string{"Quiet": "", "Watched": "true", "Own": ""} {
		body := object{"title": title, "stateId": state("backlog"), "watch": title == "Watched"}
		if title == "Own" {
			body["assigneeIds"] = []string{people["owner"].String()}
		}
		call(201, "owner", http.MethodPost, "/projects/TST/items", body)
		if got := query("SELECT coalesce((SELECT watching::text FROM item_watchers k JOIN work_items w ON w.id=k.item_id WHERE w.title=$1 AND k.person_id=$2),'')", title, people["owner"]); got != want {
			t.Fatalf("%s: watching is %q", title, got)
		}
		if got := query("SELECT count(*)::text FROM item_followers((SELECT id FROM work_items WHERE title=$1))", title); (got == "1") != (title != "Quiet") {
			t.Fatalf("%s: %s followers", title, got)
		}
		query("WITH x AS (DELETE FROM work_items WHERE title=$1 RETURNING 1) SELECT count(*)::text FROM x", title)
	}

	// Assignees and watchers.
	inbox := func(name string) string {
		return query("SELECT count(*)::text FROM inbox_entries WHERE recipient=$1", people[name])
	}
	assign := func(want int, actor, name string, selected bool) {
		t.Helper()
		post(want, actor, "/items/"+a+"/assignees", object{"personId": people[name], "selected": selected})
	}
	assign(404, "viewer", "member", true)
	assign(404, "owner", "outsider", true)
	assign(204, "owner", "owner", true) // Already the assignee.
	assign(204, "owner", "member", true)
	assign(204, "owner", "member", true)
	if inbox("member") != "1" {
		t.Fatalf("being assigned should notify once, got %s", inbox("member"))
	}
	if names := query("SELECT assignee_names($1)", a); names != "member, owner" {
		t.Fatalf("got assignees %s", names)
	}
	if !strings.Contains(call(200, "member", http.MethodGet, "/my-work", nil), "Alpha") {
		t.Fatal("shared work belongs in My work")
	}
	comment := func(want int, name, body string) {
		t.Helper()
		post(want, name, "/items/"+a+"/comments", object{"body": body})
	}
	comment(201, "owner", "First comment")
	if inbox("member") != "2" {
		t.Fatal("assigned people watch by default")
	}
	post(204, "member", "/items/"+a+"/watch", object{"watching": false})
	comment(201, "owner", "Second comment about zebras")
	if inbox("member") != "2" {
		t.Fatal("someone who stopped watching must not be notified")
	}
	assign(204, "owner", "member", false)
	assign(204, "owner", "member", true)
	// Taking the assignment back removed the unread entry, so this is the only one about it.
	if inbox("member") != "2" {
		t.Fatalf("being assigned is announced even when not watching, got %s", inbox("member"))
	}
	edit(204, "owner", object{"assignee": "member@example.test"})
	if query("SELECT count(*)::text FROM item_assignees WHERE item_id=$1", a) != "2" {
		t.Fatal("the assignee must not be listed twice")
	}
	post(204, "viewer", "/items/"+a+"/watch", object{"watching": true})
	post(404, "outsider", "/items/"+a+"/watch", object{"watching": true})
	comment(201, "owner", "Third comment")
	if inbox("viewer") != "1" || inbox("outsider") != "0" {
		t.Fatal("watchers should be notified")
	}

	// Comments.
	id := query("SELECT id::text FROM item_comments WHERE body='First comment'")
	change := "/items/" + a + "/comments/" + id
	post(404, "member", change, object{"body": "Not mine"})
	post(422, "owner", change, object{"body": " "})
	post(422, "owner", change, object{"body": strings.Repeat("é", items.ItemTextLimit+1)})
	post(204, "owner", change, object{"body": "**Edited** comment"})
	post(404, "owner", "/items/"+b+"/comments/"+id, object{"body": "Wrong item"})
	if body := call(200, "viewer", http.MethodGet, "/projects/TST/items/"+a+"/comments", nil); !strings.Contains(body, "**Edited** comment") || strings.Contains(body, "First comment") || !strings.Contains(body, `"editedAt":"`) {
		t.Fatalf("edit is missing: %s", body)
	}
	post(404, "member", change+"/remove", nil)
	comment(201, "member", "From a member")
	theirs := query("SELECT id::text FROM item_comments WHERE body='From a member'")
	post(204, "owner", "/items/"+a+"/comments/"+theirs+"/remove", nil) // Project admins can remove anyone's.
	post(204, "owner", change+"/remove", nil)
	post(404, "owner", change+"/remove", nil)
	created := query("SELECT id::text FROM item_activities WHERE item_id=$1 AND field='created'", a)
	post(404, "owner", "/items/"+a+"/comments/"+created+"/remove", nil)

	// Mentions.
	at := func(name string) string { return "[@" + name + "](person:" + people[name].String() + ")" }
	unread := func(name string) string {
		return query(`SELECT coalesce(string_agg(notification_kind(h.field,h.new_value,h.mentions,e.recipient),' ' ORDER BY h.id),'')
 FROM inbox_entries e JOIN item_activities h ON h.id=e.activity_id WHERE e.recipient=$1 AND e.read_at IS NULL`, people[name])
	}
	expect := func(why string, want map[string]string) {
		t.Helper()
		for name, kinds := range want {
			if got := unread(name); got != kinds {
				t.Errorf("%s: %s got %q, want %q", why, name, got, kinds)
			}
		}
		if _, err := db.Exec(ctx, "UPDATE inbox_entries SET read_at=now()"); err != nil {
			t.Fatal(err)
		}
	}
	expect("before", nil)
	post(204, "viewer", "/items/"+a+"/watch", object{"watching": false})
	comment(201, "owner", "Hello "+at("viewer")+" and "+at("viewer")+", "+at("outsider")+", "+at("owner"))
	expect("a mention reaches people who do not watch, but not those without access or the author", map[string]string{"viewer": "mention", "outsider": "", "owner": "", "member": ""})
	if got := call(200, "viewer", http.MethodGet, "/inbox", nil); !strings.Contains(got, "Hello @viewer and @viewer, @outsider, @owner") || !strings.Contains(got, `"mentioned":true`) {
		t.Fatalf("the inbox must show names, not ids: %s", got)
	}
	said := query("SELECT max(id)::text FROM item_activities WHERE field='comment'")
	post(204, "viewer", "/items/"+a+"/watch", object{"watching": true})
	reword := func(body string) { t.Helper(); post(204, "owner", "/items/"+a+"/comments/"+said, object{"body": body}) }
	reword("Hello again " + at("viewer"))
	expect("rewording must not notify again", map[string]string{"viewer": ""})
	comment(201, "owner", "Plain update")
	expect("watchers get comments", map[string]string{"viewer": "comment"})
	said = query("SELECT max(id)::text FROM item_activities WHERE field='comment'")
	reword("Plain update for " + at("viewer") + " " + at("member"))
	expect("people added in an edit are told, even if they read it before", map[string]string{"viewer": "mention", "member": "mention"})
	edit(204, "owner", object{"description": "Ask " + at("member")})
	edit(204, "owner", object{"description": "Please ask " + at("member") + " for words"})
	expect("a description mentions someone once", map[string]string{"member": "mention", "viewer": ""})
	if n := query("SELECT count(*)::text FROM notification_deliveries n JOIN item_activities a ON a.id=n.activity_id WHERE n.person_id=$1 AND n.provider='email' AND a.field='description'", people["member"]); n != "1" {
		t.Fatalf("a later edit must not drop the mention, got %s", n)
	}
	if n := query("SELECT count(*)::text FROM inbox_entries WHERE recipient=$1", people["outsider"]); n != "0" {
		t.Fatal("mentioned someone without access")
	}

	// Archive.
	post(404, "viewer", "/archive", object{"itemIds": []string{d}, "archived": true})
	post(404, "owner", "/archive", object{"itemIds": []string{d, uuid.NewString()}, "archived": true})
	post(204, "owner", "/archive", object{"itemIds": []string{d, a}, "archived": true})
	post(204, "owner", "/archive", object{"itemIds": []string{d}, "archived": true})
	if strings.Contains(call(200, "member", http.MethodGet, "/my-work", nil), "Alpha") {
		t.Fatal("archived work must leave My work")
	}
	if n := query("SELECT count(*)::text FROM item_activities WHERE item_id=$1 AND field='archive'", d); n != "1" {
		t.Fatalf("archiving twice is one change, got %s", n)
	}
	post(204, "owner", "/archive", object{"itemIds": []string{a}, "archived": false})

	// Search shows only projects the person can open.
	if _, err := db.Exec(ctx, "INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT $1,1,'Secret zebras plan',id,$2 FROM project_states WHERE project_id=$1 AND position=0", other.ID, people["outsider"]); err != nil {
		t.Fatal(err)
	}
	search := func(name, text string) string {
		t.Helper()
		var found struct {
			Items []struct {
				ProjectKey string
				Number     int
				Excerpt    string
				InComment  bool
				Archived   bool
			}
		}
		if err := json.Unmarshal([]byte(call(200, name, http.MethodGet, "/search?q="+url.QueryEscape(text), nil)), &found); err != nil {
			t.Fatal(err)
		}
		keys := []string{}
		for _, item := range found.Items {
			key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
			if item.InComment {
				key += " comment: " + item.Excerpt
			}
			if item.Archived {
				key += " archived"
			}
			keys = append(keys, key)
		}
		slices.Sort(keys)
		return strings.Join(keys, ", ")
	}
	for _, test := range []struct{ name, text, want string }{
		{"viewer", "zebra", "TST-1 comment: Second comment about zebras"}, {"outsider", "zebras", "SEC-1"}, {"outsider", "alpha", ""}, {"viewer", "SEC-1", ""},
		{"viewer", "tst-2", "TST-2"}, {"viewer", "elt", "TST-4 archived"}, {"viewer", "words", "TST-1"}, {"viewer", `"'); & | ! <->`, ""}, {"viewer", "the", ""},
	} {
		if got := search(test.name, test.text); got != test.want {
			t.Errorf("%s searching %q: got %q, want %q", test.name, test.text, got, test.want)
		}
	}
	call(400, "viewer", http.MethodGet, "/search?q=", nil)
	// An excerpt reads as plain text: no table pipes or divider rows, links show their words.
	comment(201, "owner", "## Okapi notes\n| Who | How |\n|-----|:---:|\n| **Ann** | see [the okapi guide](https://example.test/okapi) |")
	excerpt := strings.Join(strings.Fields(strings.TrimPrefix(search("viewer", "okapi"), "TST-1 comment: ")), " ")
	if excerpt != "Okapi notes Who · How Ann · see the okapi guide" {
		t.Errorf("search excerpt keeps its Markdown: %q", excerpt)
	}

	// Templates.
	var label struct{ ID string }
	// Every wrong field comes back in one answer, the tags' and the handler's own alike (ATL-225).
	if body := post(422, "owner", "/labels", object{"name": "   ", "color": "blue"}); !strings.Contains(body, `"pointer":"#/name"`) || !strings.Contains(body, `"pointer":"#/color"`) {
		t.Fatalf("a label with two wrong fields does not name both: %s", body)
	}
	if err := json.Unmarshal([]byte(post(201, "owner", "/labels", object{"name": "Ops", "color": "#112233"})), &label); err != nil {
		t.Fatal(err)
	}
	template := object{"name": "Release", "title": "Release ", "priority": "high", "description": "- [ ] Tag it", "labelIds": []string{label.ID, uuid.NewString()}}
	post(404, "member", "/templates", template)
	post(201, "owner", "/templates", template)
	post(409, "owner", "/templates", template)
	made := query("SELECT id::text FROM item_templates WHERE project_id=$1 AND name='Release'", project.ID)
	template["priority"] = "urgent"
	post(204, "owner", "/templates/"+made, template)
	var item struct{ ID string }
	if err := json.Unmarshal([]byte(post(201, "member", "/items", object{"title": "Release 4", "stateId": state("backlog"), "templateId": made})), &item); err != nil {
		t.Fatal(err)
	}
	if got := query("SELECT priority||' '||description||' '||(SELECT count(*) FROM item_labels WHERE item_id=w.id) FROM work_items w WHERE id=$1", item.ID); got != "urgent - [ ] Tag it 1" {
		t.Fatalf("template was not used: %s", got)
	}
	before := query("SELECT count(*)::text FROM work_items")
	post(404, "member", "/items", object{"title": "Nothing", "stateId": state("backlog"), "templateId": uuid.NewString()})
	if query("SELECT count(*)::text FROM work_items") != before {
		t.Fatal("a missing template must not leave an item behind")
	}
	// Everything can be chosen at once. What is wrong leaves nothing behind.
	module := query("INSERT INTO modules(project_id,name) VALUES($1,'New item module') RETURNING id::text", project.ID)
	full := object{"title": "Release 5", "stateId": state("started"), "templateId": made, "priority": "low", "assigneeIds": []uuid.UUID{people["member"], people["owner"]}, "withoutLabelIds": []string{label.ID}, "moduleId": module}
	if err := json.Unmarshal([]byte(post(201, "member", "/items", full)), &item); err != nil {
		t.Fatal(err)
	}
	if got := query("SELECT priority||' '||(SELECT count(*) FROM item_labels WHERE item_id=w.id)||' '||(SELECT count(*) FROM item_assignees WHERE item_id=w.id)||' '||(module_id='"+module+"') FROM work_items w WHERE id=$1", item.ID); got != "low 0 2 true" {
		t.Fatal(got)
	}
	before = query("SELECT count(*)::text FROM work_items")
	if got := post(422, "member", "/items", object{"title": "Nothing", "stateId": state("backlog"), "priority": "soon"}); !strings.Contains(got, `"pointer":"#/priority"`) {
		t.Fatalf("a wrong priority must name its field: %s", got)
	}
	// A blank title is the handler's own rule and a wrong priority is the tag's: one answer names both.
	if got := post(422, "member", "/items", object{"title": "   ", "stateId": state("backlog"), "priority": "soon"}); !strings.Contains(got, `"pointer":"#/priority"`) || !strings.Contains(got, `"pointer":"#/title"`) {
		t.Fatalf("every wrong field must be named at once: %s", got)
	}
	full["assigneeIds"] = []uuid.UUID{people["outsider"]}
	post(404, "member", "/items", full)
	if query("SELECT count(*)::text FROM work_items") != before {
		t.Fatal("a wrong person must not leave an item behind")
	}
	post(404, "member", "/templates/"+made+"/remove", nil)
	post(204, "owner", "/templates/"+made+"/remove", nil)

	// Workflow defaults, rename-safe behavior, and snoozing independent of labels.
	if got := query("SELECT string_agg(name,',' ORDER BY position) FROM project_states WHERE project_id=$1", project.ID); got != "Backlog,Todo,In Progress,Review,Completed,Cancelled" {
		t.Fatal(got)
	}
	// A new project has Parked in place of a Review label, and a default view that puts Review with In Progress.
	if got := query("SELECT string_agg(name,',' ORDER BY position) FROM labels WHERE project_id=$1 AND default_key IN ('parked','review')", project.ID); got != "Parked" {
		t.Fatal(got)
	}
	if got := query("SELECT string_agg(c->>'name' || CASE WHEN (c->>'hidden')::boolean THEN ' (hidden)' ELSE '' END,',') FROM saved_views v, jsonb_array_elements(v.display->'columns') c WHERE v.project_id=$1 AND v.project_default", project.ID); got != "Backlog,Todo,Working On,Completed,Cancelled (hidden)" {
		t.Fatal(got)
	}
	triage := query("SELECT id::text FROM labels WHERE project_id=$1 AND default_key='triage'", project.ID)
	workflowItem := add("Workflow test")
	original := add("Original")
	duplicate := query("SELECT id::text FROM labels WHERE project_id=$1 AND default_key='duplicate'", project.ID)
	post(422, "owner", "/states", object{"name": "Intake", "group": "triage"})
	post(204, "owner", "/labels/"+duplicate, object{"name": "Already tracked", "icon": "copy", "color": "#222222", "position": 6})
	post(204, "owner", "/labels/"+triage, object{"name": "Evaluate", "icon": "flag", "color": "#abcdef", "position": 10})
	path := "/items/" + workflowItem
	future := time.Now().Add(time.Hour)
	post(404, "viewer", path+"/snooze", object{"until": future})
	post(422, "owner", path+"/snooze", object{"until": time.Now().Add(-time.Hour)})
	post(204, "member", path+"/snooze", object{"until": future})
	post(204, "member", path+"/labels", object{"labelId": triage, "selected": true})
	post(404, "viewer", "/labels/"+triage+"/remove", nil)
	post(409, "owner", "/labels/"+triage+"/remove", nil)
	if query("SELECT count(*)::text FROM item_labels WHERE item_id=$1 AND label_id=$2", workflowItem, triage) != "1" {
		t.Fatal("protected label assignment lost")
	}
	post(204, "member", path+"/labels", object{"labelId": triage, "selected": false})
	post(409, "owner", "/labels/"+triage+"/remove", nil)
	blocked := query("SELECT id::text FROM labels WHERE project_id=$1 AND default_key='blocked'", project.ID)
	post(204, "owner", "/labels/"+blocked+"/remove", nil)
	var custom struct{ ID string }
	if err := json.Unmarshal([]byte(post(201, "owner", "/labels", object{"name": "Triage", "color": "#123456"})), &custom); err != nil {
		t.Fatal(err)
	}
	post(204, "owner", "/labels/"+custom.ID+"/remove", nil)
	if query("SELECT (snoozed_until>now())::text FROM work_items WHERE id=$1", workflowItem) != "true" {
		t.Fatal("label deletion affected snooze")
	}
	post(200, "owner", "/labels/restore", object{})
	post(200, "owner", "/labels/restore", object{})
	if query("SELECT count(*)::text FROM labels WHERE project_id=$1 AND default_key IS NOT NULL", project.ID) != "9" {
		t.Fatal("missing default labels")
	}
	post(204, "member", path+"/snooze", object{"until": nil})
	post(204, "member", path+"/move", object{"stateId": state("unstarted")})
	post(204, "member", path+"/snooze", object{"until": future})
	post(404, "member", path+"/move", object{"stateId": duplicate})
	post(422, "member", path+"/duplicate", object{"stateId": state("cancelled"), "originalId": workflowItem})
	post(204, "member", path+"/duplicate", object{"stateId": state("cancelled"), "originalId": original})
	if query("SELECT count(*)::text FROM item_labels WHERE item_id=$1 AND label_id=$2", workflowItem, duplicate) != "1" {
		t.Fatal("missing duplicate label")
	}
	if query("SELECT (completed_at IS NULL AND snoozed_until IS NULL)::text FROM work_items WHERE id=$1", workflowItem) != "true" {
		t.Fatal("duplicate counted or still snoozed")
	}
	post(404, "member", path+"/snooze", object{"until": future})
	rel := query("SELECT id::text FROM item_relations WHERE duplicate_item_id=$1", workflowItem)
	post(404, "member", path+"/relations/"+rel+"/remove", nil)
	post(204, "member", path+"/move", object{"stateId": state("backlog")})
	post(204, "member", path+"/relations/"+rel+"/remove", nil)

	// Deleting a cycle or module keeps its work.
	for _, kind := range []string{"cycle", "module"} {
		call(201, "member", http.MethodPost, "/projects/TST/"+kind+"s", object{"name": "Gone", "startDate": "2026-01-01", "endDate": "2026-01-02"})
		id := query("SELECT id::text FROM " + kind + "s WHERE name='Gone'")
		if _, err := db.Exec(ctx, "UPDATE work_items SET "+kind+"_id=$1 WHERE id=$2", id, a); err != nil {
			t.Fatal(err)
		}
		call(404, "viewer", http.MethodPost, "/projects/TST/"+kind+"s/"+id+"/remove", nil)
		call(204, "member", http.MethodPost, "/projects/TST/"+kind+"s/"+id+"/remove", nil)
		call(404, "member", http.MethodPost, "/projects/TST/"+kind+"s/"+id+"/remove", nil)
		if query("SELECT (cycle_id IS NULL AND module_id IS NULL)::text FROM work_items WHERE id=$1", a) != "true" {
			t.Fatal("the work item still has a deleted " + kind)
		}
	}

	// References show only work the reader can open. Of other work, a saved reference gives only the key and status: never
	// the title (ATL-216).
	hidden := query("INSERT INTO work_items(project_id,number,title,state_id,created_by) SELECT $1,77,'Hidden launch',id,$2 FROM project_states WHERE project_id=$1 LIMIT 1 RETURNING id::text", other.ID, people["outsider"])
	hiddenState := query("SELECT st.name FROM work_items w JOIN project_states st ON st.id=w.state_id WHERE w.id=$1", hidden)
	got := call(200, "member", http.MethodGet, "/item-references?id="+a+"&id="+hidden, nil)
	if !strings.Contains(got, a) || strings.Contains(got, "Hidden") ||
		!strings.Contains(got, `{"id":"`+hidden+`","projectKey":"SEC","number":77,"title":"","state":"`+hiddenState+`"`) || !strings.Contains(got, `"restricted":true`) {
		t.Fatalf("wrong references: %s", got)
	}
	// By key, only once something the reader can open mentions it, so keys can't be guessed one by one.
	if got := call(200, "member", http.MethodGet, "/item-references?key=SEC-77", nil); got != `{"items":[],"next":""}` {
		t.Fatalf("an unmentioned key gave its status: %s", got)
	}
	comment(201, "member", "Waits on SEC-77.")
	got = call(200, "member", http.MethodGet, "/item-references?key=SEC-77&key=SEC-7", nil)
	if !strings.HasPrefix(got, `{"items":[{"id":"","projectKey":"SEC","number":77,"title":"","state":"`+hiddenState+`",`) || strings.Count(got, `"projectKey"`) != 1 ||
		!strings.Contains(got, `"restricted":true`) || strings.Contains(got, hidden) {
		t.Fatalf("a mentioned key should give only its status: %s", got)
	}
	for _, search := range []string{"hidden", "SEC-77", "77", ""} {
		if got := call(200, "member", http.MethodGet, "/item-references?q="+search, nil); strings.Contains(got, "Hidden") {
			t.Fatalf("%q found hidden work: %s", search, got)
		}
	}
	if got := call(200, "outsider", http.MethodGet, "/item-references?q=sec-7", nil); !strings.Contains(got, "Hidden launch") {
		t.Fatalf("a key should find its item: %s", got)
	}
	call(400, "member", http.MethodGet, "/item-references?id=nope", nil)
	if got := query("SELECT plain_mentions('See [#SEC-77](item:" + hidden + ") now')"); got != "See #SEC-77 now" {
		t.Fatal(got)
	}

	// Each save is one history entry, a save of the same text again adds none, and a save never replaces text the
	// writer has not seen.
	about := func(want int, name, was, text string) string {
		t.Helper()
		return call(want, name, http.MethodPost, "/projects/TST/items/"+a+"/description", object{"was": was, "description": text})
	}
	history := func() string {
		t.Helper()
		return query("SELECT string_agg(old_value||'>'||new_value,',' ORDER BY id) FROM item_activities WHERE field='description' AND item_id='" + a + "'")
	}
	query("UPDATE work_items SET description='' WHERE id='" + a + "' RETURNING ''")
	query("WITH gone AS (DELETE FROM item_activities WHERE field='description' AND item_id='" + a + "') SELECT ''")
	about(204, "member", "", "One")
	about(204, "member", "One", "One two")
	about(204, "member", "One", "One two")
	if got := history(); got != ">One,One>One two" {
		t.Fatalf("history %q", got)
	}
	if got := about(409, "owner", "One", "Mine"); !strings.Contains(got, "One two") {
		t.Fatalf("conflict %s", got)
	}
	about(204, "owner", "One two", "Mine")
	about(204, "member", "Mine", "Ours")
	if got := history(); got != ">One,One>One two,One two>Mine,Mine>Ours" {
		t.Fatalf("history %q", got)
	}
	about(404, "viewer", "Ours", "No")
	about(422, "member", "Ours", strings.Repeat("x", 10001))
	// Editing the item has the same limits for its description.
	for _, wrong := range []string{strings.Repeat("x", 10001), "a\x00b"} {
		call(422, "member", http.MethodPost, "/projects/TST/items/"+a, object{"title": "Kept", "priority": "low", "description": wrong})
	}
	call(204, "member", http.MethodPost, "/projects/TST/items/"+a, object{"title": "Kept", "priority": "low", "description": strings.Repeat("é", 10000)})
	about(204, "member", strings.Repeat("é", 10000), "Ours")
	// Changing something else leaves the description alone.
	call(204, "member", http.MethodPost, "/projects/TST/items/"+a, object{"title": "Kept", "priority": "low"})
	if got := query("SELECT description FROM work_items WHERE id='" + a + "'"); got != "Ours" {
		t.Fatalf("description %q", got)
	}

	// Files inside text stay hidden drafts until the text is saved, and follow the access of where they belong.
	upload := func(want int, name, route string) string {
		t.Helper()
		var file struct{ ID string }
		if body := call(want, name, http.MethodPost, route, object{"x": name}); want == 201 {
			if err := json.Unmarshal([]byte(body), &file); err != nil {
				t.Fatal(err)
			}
		}
		return file.ID
	}
	shown := func(name, id string) bool {
		t.Helper()
		return strings.Contains(call(200, name, http.MethodGet, "/files?id="+id, nil), id)
	}
	itemFiles := "/projects/TST/items/" + a + "/attachments?draft=true&name=a.png"
	inText, unsaved := upload(201, "member", itemFiles), upload(201, "member", itemFiles)
	upload(404, "viewer", itemFiles)
	// Only its uploader can download a draft.
	download := "/projects/TST/items/" + a + "/attachments/"
	call(200, "member", http.MethodGet, download+inText, nil)
	call(404, "viewer", http.MethodGet, download+inText, nil)
	call(404, "owner", http.MethodGet, download+inText, nil)
	if !shown("member", inText) || shown("viewer", inText) || shown("outsider", inText) {
		t.Fatal("a draft belongs to its uploader")
	}
	if strings.Contains(call(200, "member", http.MethodGet, "/projects/TST/items/"+a, nil), inText) {
		t.Fatal("a draft is listed")
	}
	show := func(id string) string { return "See ![a.png](file:" + id + ")" }
	post(201, "owner", "/items/"+a+"/comments", object{"body": show(inText)})
	if shown("viewer", inText) {
		t.Fatal("someone else kept a draft")
	}
	post(201, "member", "/items/"+a+"/comments", object{"body": show(inText)})
	if !shown("viewer", inText) || shown("outsider", inText) {
		t.Fatal("a saved file follows its project")
	}
	call(200, "viewer", http.MethodGet, download+inText, nil)
	if got := call(200, "viewer", http.MethodGet, "/files/"+inText, nil); !strings.Contains(got, "member") {
		t.Fatalf("wrong file: %s", got)
	}
	call(404, "outsider", http.MethodGet, "/files/"+inText, nil)
	if got := query("SELECT plain_mentions('" + show(inText) + "')"); got != "See a.png" {
		t.Fatal(got)
	}

	// A wiki page saved by someone who may use an item's file links it, so the page's readers open it too (ATL-299).
	// Its own files are for the whole workspace.
	wikiFile := upload(201, "member", "/wiki-files/attachments?name=plan.png")
	if shown("outsider", wikiFile) {
		t.Fatal("a wiki draft is visible")
	}
	var page struct{ ID string }
	if err := json.Unmarshal([]byte(call(201, "member", http.MethodPost, "/wiki", object{"title": "Pictures", "body": show(wikiFile) + show(inText)})), &page); err != nil {
		t.Fatal(err)
	}
	if !shown("outsider", wikiFile) || !shown("outsider", inText) {
		t.Fatal("wrong access from a wiki page")
	}
	attached := upload(201, "member", "/wiki-files/attachments?name=b.txt&page="+page.ID)
	// The files of a private page are as private as the page.
	call(204, "member", http.MethodPost, "/wiki/"+page.ID+"/move", object{"private": true})
	for _, file := range []string{wikiFile, attached} {
		if shown("outsider", file) || !shown("member", file) {
			t.Fatal("wrong access to a file on a private page")
		}
		call(404, "outsider", http.MethodGet, "/files/"+file, nil)
	}
	if got := call(200, "outsider", http.MethodGet, "/wiki/"+page.ID+"/files", nil); strings.TrimSpace(got) != emptyList {
		t.Fatalf("files of a private page: %s", got)
	}
	upload(404, "outsider", "/wiki-files/attachments?name=e.txt&page="+page.ID)
	// The same name, or the file it says it replaces, makes a new version. Drawings with the same name are different ones.
	{
		version := func(id string) string {
			return query("SELECT version||' '||version_of FROM wiki_files WHERE id='" + id + "'")
		}
		same := func(want, id string) {
			t.Helper()
			if got := version(id); got != want {
				t.Fatalf("want version %s, got %s", want, got)
			}
		}
		to := "/wiki-files/attachments?page=" + page.ID + "&name="
		second, third := upload(201, "member", to+"B.txt"), upload(201, "member", to+"b.TXT")
		same("2 "+attached, second)
		call(204, "member", http.MethodPost, "/wiki-files/attachments/"+second+"/remove", nil)
		same("3 "+attached, third)
		call(204, "member", http.MethodPost, "/wiki-files/attachments/"+third+"/remove", nil)
		one, two := upload(201, "member", to+"Drawing.excalidraw.png"), upload(201, "member", to+"Drawing.excalidraw.png")
		same("1 "+two, two)
		changed := upload(201, "member", to+"Drawing.excalidraw.png&replaces="+one)
		same("2 "+one, changed)
		later := upload(201, "member", "/wiki-files/attachments?name=Drawing.excalidraw.png&replaces="+changed)
		same("3 "+one, later)
		upload(400, "member", to+"x.txt&replaces=x")
		foreign := upload(201, "outsider", "/wiki-files/attachments?name=Drawing.excalidraw.png&replaces="+later)
		same("1 "+foreign, foreign)
		if got := call(200, "member", http.MethodGet, "/wiki/"+page.ID+"/files", nil); !strings.Contains(got, `"versionOf":"`+one+`","version":2`) {
			t.Fatalf("no versions: %s", got)
		}
		for _, id := range []string{one, two, changed} {
			call(204, "member", http.MethodPost, "/wiki-files/attachments/"+id+"/remove", nil)
		}
		if _, err := db.Exec(ctx, "DELETE FROM wiki_files WHERE id IN ($1,$2)", later, foreign); err != nil {
			t.Fatal(err)
		}
	}
	call(404, "outsider", http.MethodPost, "/wiki-files/attachments/"+attached+"/remove", nil)
	call(204, "member", http.MethodPost, "/wiki/"+page.ID+"/move", object{"private": false})
	call(204, "member", http.MethodPost, "/wiki/"+page.ID+"/delete", nil)
	if shown("outsider", wikiFile) || shown("member", attached) {
		t.Fatal("files of a deleted page are visible")
	}
	upload(404, "member", "/wiki-files/attachments?name=d.txt&page="+page.ID)
	call(404, "member", http.MethodPost, "/wiki-files/attachments/"+attached+"/remove", nil)
	call(204, "member", http.MethodPost, "/wiki/"+page.ID+"/restore", nil)
	if got := call(200, "outsider", http.MethodGet, "/wiki/"+page.ID+"/files", nil); !strings.Contains(got, attached) || !strings.Contains(got, wikiFile) {
		t.Fatalf("wrong wiki files: %s", got)
	}
	if _, err := db.Exec(ctx, "UPDATE members SET role='viewer' WHERE person_id=$1", people["outsider"]); err != nil {
		t.Fatal(err)
	}
	upload(404, "outsider", "/wiki-files/attachments?name=c.txt")
	call(404, "outsider", http.MethodPost, "/wiki-files/attachments/"+attached+"/remove", nil)
	// A file that the storage lost says so, until it is there again.
	{
		lost := attached
		at := "/wiki/" + page.ID + "/files"
		stored.Lock()
		kept := stored.files[lost]
		delete(stored.files, lost)
		stored.Unlock()
		call(410, "member", http.MethodGet, "/files/"+lost, nil)
		if got := call(200, "member", http.MethodGet, at, nil); strings.Count(got, `"missing":true`) != 1 {
			t.Fatal("the list does not say that a file is lost", got)
		}
		stored.Lock()
		stored.files[lost] = kept
		stored.Unlock()
		call(200, "member", http.MethodGet, "/files/"+lost, nil)
		if got := call(200, "member", http.MethodGet, at, nil); strings.Contains(got, `"missing":true`) {
			t.Fatal("the file is back", got)
		}
	}
	call(204, "owner", http.MethodPost, "/wiki-files/attachments/"+attached+"/remove", nil)

	// A removed file is marked deleted and stays in the storage, so its uploader or a manager can restore it.
	{
		route := "/projects/TST/items/" + a + "/attachments"
		gone := upload(201, "member", route+"?name=gone.txt")
		call(404, "viewer", http.MethodPost, route+"/"+gone+"/remove", nil)
		call(204, "member", http.MethodPost, route+"/"+gone+"/remove", nil)
		if stored.all()[gone] == "" || query("SELECT count(*)::text FROM discarded_files WHERE id='"+gone+"'") != "0" {
			t.Fatal("a deleted file left the storage")
		}
		call(404, "member", http.MethodGet, route+"/"+gone, nil)
		call(404, "viewer", http.MethodPost, route+"/"+gone+"/restore", nil)
		call(204, "owner", http.MethodPost, route+"/"+gone+"/restore", nil)
		call(200, "member", http.MethodGet, route+"/"+gone, nil)
	}

	// Deleting a cycle or module says so in the history of each item that was in it.
	{
		cycle := query("INSERT INTO cycles(project_id,name,starts_on,ends_on) VALUES($1,'Sprint 12',current_date,current_date+7) RETURNING id::text", project.ID)
		module := query("INSERT INTO modules(project_id,name) VALUES($1,'Checkout') RETURNING id::text", project.ID)
		query("UPDATE work_items SET cycle_id=$1,module_id=$2 WHERE id=$3 RETURNING ''", cycle, module, a)
		call(404, "viewer", http.MethodPost, "/projects/TST/cycles/"+cycle+"/remove", nil)
		call(204, "member", http.MethodPost, "/projects/TST/cycles/"+cycle+"/remove", nil)
		call(204, "member", http.MethodPost, "/projects/TST/modules/"+module+"/remove", nil)
		if got := query("SELECT string_agg(field||':'||old_value||'>'||new_value||':'||(actor=$4)::text,',' ORDER BY id) FROM item_activities WHERE item_id=$1 AND field IN ('cycle','module') AND old_value IN ($2,$3)", a, cycle, module, people["member"]); got != "cycle:"+cycle+">:true,module:"+module+">:true" {
			t.Fatalf("history of a deleted cycle and module: %q", got)
		}
		if got := query("SELECT (cycle_id IS NULL AND module_id IS NULL)::text FROM work_items WHERE id=$1", a); got != "true" {
			t.Fatal("the item kept its cycle or module")
		}
	}

	t.Run("files shown in text go where the text is saved", func(t *testing.T) {
		testTextFiles(t, textFilesWorld{db: db, app: &s, handler: handler, stored: stored, call: call, add: add, query: query})
	})

	// Uploads nobody saved are cleared after a week.
	if _, err := db.Exec(ctx, "DELETE FROM discarded_files WHERE id<>$1", attached); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "WITH f AS (UPDATE files SET created_at=now()-interval '8 days' WHERE id IN ($1,$2,$3)) UPDATE item_attachments SET created_at=now()-interval '8 days' WHERE id IN ($1,$2)", inText, unsaved, attached); err != nil {
		t.Fatal(err)
	}
	if found, err := files.NewService(&s).DiscardDrafts(ctx); err != nil || !found {
		t.Fatal("no drafts cleared", err)
	}
	for range 2 {
		if _, err := files.NewService(&s).ClearDiscardedFile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	files := stored.all()
	if files[unsaved] != "" || files[attached] != "" || files[inText] == "" || files[wikiFile] == "" {
		t.Fatalf("wrong files cleared: %v", files)
	}

	// Saved views remember how the list is arranged.
	view := object{"name": "Mine", "layout": "list", "display": object{"group": "assignee", "sort": "due", "hidden": []string{"labels"}}}
	post(200, "viewer", "/views", view)
	if body := call(200, "viewer", http.MethodGet, "/projects/TST/board", nil); !strings.Contains(body, `\"group\": \"assignee\"`) {
		t.Fatalf("view arrangement is missing: %s", body)
	}
	post(200, "viewer", "/views", object{"name": "Grouped", "layout": "board", "display": object{"group": "stateGroup"}})
	view["display"] = object{"group": "nonsense"}
	post(422, "viewer", "/views", view)

	t.Run("live updates", func(t *testing.T) {
		// Two copies of kam with one database. Boards are open on the second.
		first, second := s, s
		live, stop := context.WithCancel(ctx)
		defer stop()
		first.StartLiveUpdates(live)
		second.StartLiveUpdates(live)
		for _, one := range []*app.ProjectEvents{first.Events, second.Events} {
			for range 101 {
				if one.Hears() {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
		}
		site := httptest.NewServer(core.Handler(second))
		defer func() {
			stop() // Closing waits for the open boards.
			site.Close()
		}()
		watch := func(who, project string) chan struct{} {
			t.Helper()
			req, _ := http.NewRequestWithContext(live, "GET", site.URL+"/api/v1/projects/"+project+"/events", nil)
			req.AddCookie(&http.Cookie{Name: "kam_access", Value: who})
			res, err := site.Client().Do(req)
			if err != nil || res.StatusCode != 200 {
				t.Fatalf("no live updates for %s: %v %v", who, res, err)
			}
			heard := make(chan struct{}, 20)
			go func() {
				defer res.Body.Close()
				for lines := bufio.NewScanner(res.Body); lines.Scan(); {
					if strings.HasPrefix(lines.Text(), "event:") {
						heard <- struct{}{}
					}
				}
			}()
			return heard
		}
		hears := func(what string, heard chan struct{}, want int) {
			t.Helper()
			for range want {
				select {
				case <-heard:
				case <-time.After(5 * time.Second):
					t.Fatalf("%s: the board was not told", what)
				}
			}
			select {
			case <-heard:
				t.Fatalf("%s: the board was told too often", what)
			case <-time.After(400 * time.Millisecond):
			}
		}
		board, private := watch("viewer", "TST"), watch("outsider", "SEC")
		hears("opening", board, 1)
		hears("opening", private, 1)

		// A write on the first copy, which is announced by the database and by the request.
		there := core.Handler(first)
		req := httptest.NewRequest("POST", "/api/v1/projects/TST/items/"+a+"/comments", strings.NewReader(`{"body":"From the other copy"}`))
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "member"})
		req.Header.Set("Origin", s.Origin)
		res := httptest.NewRecorder()
		there.ServeHTTP(res, req)
		if res.Code != 201 {
			t.Fatal(res.Code, res.Body)
		}
		hears("a comment on the other copy", board, 1)
		hears("a comment in another project", private, 0)

		// Slack, GitHub and background work write without a request to a project.
		if _, err := db.Exec(ctx, "UPDATE work_items SET title=title||'!' WHERE project_id=$1", project.ID); err != nil {
			t.Fatal(err)
		}
		hears("many items in one change", board, 1)
		if _, err := db.Exec(ctx, addComment, a, people["member"], "From Slack"); err != nil {
			t.Fatal(err)
		}
		hears("a comment from Slack", board, 1)

		// After a lost connection, boards refresh once, and hear about changes again.
		if query("SELECT count(pg_terminate_backend(pid))::text FROM pg_stat_activity WHERE datname=current_database() AND query='LISTEN project_changes'") != "2" {
			t.Fatal("expected one listening connection for each copy")
		}
		hears("connecting again", board, 1)
		if _, err := db.Exec(ctx, "UPDATE work_items SET title=title||'!' WHERE id=$1", a); err != nil {
			t.Fatal(err)
		}
		hears("a change after connecting again", board, 1)
	})
}
