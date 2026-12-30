package database

import (
	"fmt"
	"os"
	"strings"
	"testing"

	inboxq "kam/internal/core/inbox/queries"
	"kam/internal/core/items"
	itemsq "kam/internal/core/items/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A comment's rows in the item's log are only ever added to: an edit tells only whom it newly mentions, a deletion and
// a restore tell nobody, and the inbox hides what is about a deleted comment until it comes back.
func TestCommentHistory(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_COMMENTS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_COMMENTS_DATABASE_URL to an empty test database")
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
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string, args ...any) (s string) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	author, ben, cat := uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name) AS (VALUES ($1::uuid,'ann@example.test','Ann'),($2,'ben@example.test','Ben'),($3,'cat@example.test','Cat')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`, author, ben, cat)
	project, err := projectsq.New(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "CMH", Name: "Comments", CreatorID: author})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member'),($1,$3,'member') ON CONFLICT DO NOTHING", project.ID, ben, cat)
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Item',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, author)
	mention := func(id uuid.UUID, name string) string { return fmt.Sprintf("[@%s](person:%s)", name, id) }

	// The log as it stands; each step must leave every earlier row as it was.
	log := func() string {
		t.Helper()
		return text(`SELECT coalesce(string_agg(id||':'||field||':'||coalesce(new_value,'')||':'||coalesce(comment_id::text,'')||':'||mentions::text,' ' ORDER BY id),'')
 FROM item_activities WHERE item_id=$1`, item)
	}
	grown := func(why, before string) {
		t.Helper()
		if after := log(); !strings.HasPrefix(after, before) || after == before {
			t.Errorf("%s: the log was not only added to:\n before %s\n after  %s", why, before, after)
		}
	}
	// Who has which unread inbox entries, as the inbox lists them, and how many the inbox counts for them.
	inbox := func(person uuid.UUID) string {
		t.Helper()
		rows, err := inboxq.New(db).ListInbox(ctx, inboxq.ListInboxParams{Actor: person, Unread: true})
		if err != nil {
			t.Fatal(err)
		}
		counts, err := projectsq.New(db).UnreadProjectCounts(ctx, person)
		if err != nil {
			t.Fatal(err)
		}
		var counted int32
		for _, c := range counts {
			counted += c.Unread
		}
		if int(counted) != len(rows) {
			t.Errorf("the inbox lists %d entries and counts %d", len(rows), counted)
		}
		var out []string
		for _, r := range rows {
			out = append(out, fmt.Sprintf("%s %d %t", r.Field, r.CommentID, r.Mentioned))
		}
		return strings.Join(out, ", ")
	}
	want := func(why, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s: got %q, want %q", why, got, want)
		}
	}
	queued := func() string {
		return text("SELECT coalesce(string_agg(a.field,' ' ORDER BY q.id),'') FROM notification_queue q JOIN item_activities a ON a.id=q.activity_id")
	}

	before := log()
	id, err := items.AddComment(ctx, db, items.AddCommentParams{ItemID: item, Author: author, Body: "Hello " + mention(ben, "Ben")})
	if err != nil {
		t.Fatal(err)
	}
	grown("adding", before)
	notifyNow(t, db)
	want("the mentioned person hears of a new comment", inbox(ben), fmt.Sprintf("comment %d true", id))
	want("nobody else is told", inbox(cat), "")
	exec("UPDATE inbox_entries SET read_at=now()")

	before = log()
	if err := items.EditComment(ctx, db, item, items.EditCommentParams{ID: id, Body: "Hello " + mention(ben, "Ben") + " and " + mention(cat, "Cat")}, author); err != nil {
		t.Fatal(err)
	}
	grown("editing", before)
	want("the edit's row carries only whom it newly mentions",
		text("SELECT mentions::text FROM item_activities WHERE comment_id=$1 AND field='comment edited'", id), "{"+cat.String()+"}")
	notifyNow(t, db)
	want("only the newly mentioned person is told of an edit", inbox(cat), fmt.Sprintf("comment %d true", id))
	want("who was mentioned already is not told again", inbox(ben), "")

	before = log()
	if err := items.EditComment(ctx, db, item, items.EditCommentParams{ID: id, Body: "Hello " + mention(cat, "Cat")}, author); err != nil {
		t.Fatal(err)
	}
	grown("editing again", before)
	want("an edit that mentions nobody new is not queued", queued(), "")

	before = log()
	if n, err := items.DeleteComment(ctx, db, id, author); err != nil || n != 1 {
		t.Fatalf("deleting: %d, %v", n, err)
	}
	grown("deleting", before)
	want("the comment keeps its row", text("SELECT count(*)::text FROM item_activities WHERE id=$1 AND field='comment'", id), "1")
	want("a deletion tells nobody", queued(), "")
	want("the inbox hides what is about a deleted comment", inbox(cat), "")
	want("the entry itself stays", text("SELECT count(*)::text FROM inbox_entries WHERE recipient_id=$1 AND read_at IS NULL", cat), "1")
	history, err := items.ItemHistory(ctx, db, items.ItemHistoryParams{Key: "CMH", ItemID: item, Actor: author})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range history {
		if row.Field == "comment" && (row.NewValue != "" || !row.CommentGone || items.LiveComment(row)) {
			t.Errorf("the history shows a deleted comment: %+v", row)
		}
	}

	before = log()
	if n, err := itemsq.New(db).RestoreComment(ctx, itemsq.RestoreCommentParams{ID: id, ItemID: item, Key: "CMH", Actor: author}); err != nil || n != 1 {
		t.Fatalf("restoring: %d, %v", n, err)
	}
	grown("restoring", before)
	want("the log names the restore",
		text("SELECT string_agg(field,' ' ORDER BY id) FROM item_activities WHERE comment_id=$1", id), "comment comment edited comment edited comment deleted comment restored")
	want("a restore tells nobody", queued(), "")
	notifyNow(t, db)
	want("a restore brings the inbox entry back", inbox(cat), fmt.Sprintf("comment %d true", id))
}
