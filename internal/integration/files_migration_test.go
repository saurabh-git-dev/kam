package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The migration to one files table (ATL-299) keeps every file's id, so the texts that name it and its stored bytes
// stay as they were: each file of an item, a wiki page, a Pilot chat and an unsaved draft still downloads.
func TestFilesMigration(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_FILES_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_FILES_DATABASE_URL to an empty test database")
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
	for {
		done, err := migration.Applied(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(done, "core/0026") {
			break
		}
		if err := migration.Run(ctx, db, true); err != nil {
			t.Fatal(err)
		}
	}
	person := uuid.New()
	item, page, chat, draft := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for _, step := range []struct {
		sql  string
		file uuid.UUID
	}{
		{"INSERT INTO people(id,email,name) VALUES ($1,'files@example.test','Files')", uuid.Nil},
		{"INSERT INTO members(person_id,role) VALUES ($1,'admin')", uuid.Nil},
		{"INSERT INTO projects(key,name) VALUES ('FIL','Files')", uuid.Nil},
		{"INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'admin' FROM projects WHERE key='FIL'", uuid.Nil},
		{"INSERT INTO project_states(project_id,name,state_group,position) SELECT id,'To do','unstarted',0 FROM projects WHERE key='FIL'", uuid.Nil},
		{`WITH w AS (INSERT INTO work_items(project_id,number,title,state_id,created_by,description)
 SELECT s.project_id,1,'With files',s.id,$1,'![a](file:'||$2::text||')' FROM project_states s JOIN projects p ON p.id=s.project_id WHERE p.key='FIL' RETURNING id)
INSERT INTO item_attachments(id,item_id,file_name,size_bytes,uploaded_by,media_type,sha256) SELECT $2::uuid,id,'item.png',4,$1,'image/png','x' FROM w`, item},
		{`WITH p AS (INSERT INTO wiki_pages(title,body,updated_by,created_by) VALUES ('Page','',$1,$1) RETURNING id)
INSERT INTO wiki_files(id,page_id,file_name,size_bytes,uploaded_by,media_type,sha256,version_of) SELECT $2::uuid,id,'page.png',4,$1,'image/png','y',$2::uuid FROM p`, page},
		{`WITH c AS (INSERT INTO ai_chats(person_id,title) VALUES ($1,'Chat') RETURNING id)
INSERT INTO ai_chat_files(id,chat_id,file_name,size_bytes,media_type) SELECT $2::uuid,id,'chat.png',4,'image/png' FROM c`, chat},
		{"INSERT INTO file_drafts(id,uploaded_by,file_name,size_bytes,media_type) VALUES ($2,$1,'draft.png',5,'image/png')", draft},
	} {
		values := []any{person}
		if step.file != uuid.Nil {
			values = append(values, step.file)
		}
		if !strings.Contains(step.sql, "$1") {
			values = nil
		}
		if _, err := db.Exec(ctx, step.sql, values...); err != nil {
			t.Fatal(step.sql, err)
		}
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM files WHERE id=ANY($1) AND uploaded_by=$2`, []uuid.UUID{item, page, chat, draft}, person).Scan(&count); err != nil || count != 4 {
		t.Fatal("files kept with their ids:", count, err)
	}
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM item_attachments WHERE id=$1)+(SELECT count(*) FROM wiki_files WHERE id=$2)
 +(SELECT count(*) FROM ai_chat_files WHERE id=$3)+(SELECT count(*) FROM item_attachments a WHERE a.id=$4)`, item, page, chat, draft).Scan(&count); err != nil || count != 3 {
		t.Fatal("links kept, the draft linked nowhere:", count, err)
	}

	bucket, stored := newTestStorage(t)
	for _, id := range []uuid.UUID{item, page, chat, draft} {
		stored.put(id.String(), "bytes of "+id.String())
	}
	q := newTestQueries(db)
	if err := startTestSession(ctx, q, "files", person); err != nil {
		t.Fatal(err)
	}
	handler := core.Handler(app.App{DB: db, Attachments: bucket, Origin: "https://kam.example.test"})
	download := func(path string, id uuid.UUID) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1"+path, nil)
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "files"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		body, _ := io.ReadAll(res.Body)
		if res.Code != http.StatusOK || string(body) != "bytes of "+id.String() {
			t.Errorf("%s: %d %s", path, res.Code, body)
		}
	}
	var itemID, chatID string
	if err := db.QueryRow(ctx, "SELECT (SELECT id::text FROM work_items WHERE title='With files'),(SELECT id::text FROM ai_chats WHERE title='Chat')").Scan(&itemID, &chatID); err != nil {
		t.Fatal(err)
	}
	download("/projects/FIL/items/"+itemID+"/attachments/"+item.String(), item)
	for _, id := range []uuid.UUID{item, page, chat, draft} {
		download("/files/"+id.String(), id)
	}
	download("/ai/chats/"+chatID+"/files/"+chat.String(), chat)
}
