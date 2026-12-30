package database

import (
	"os"
	"testing"

	projectsq "kam/internal/core/projects/queries"

	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestSlackThreadsMove takes Slack's migration back and runs it again with a linked thread and its posts: they move to
// core's tables and back, as they were.
func TestSlackThreadsMove(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_MOVE_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_MOVE_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var initialized bool
	if err := db.QueryRow(ctx, "SELECT to_regclass('people') IS NOT NULL").Scan(&initialized); err != nil || initialized {
		t.Fatalf("need an empty test database: %v", err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	query := func(sql string, args ...any) string {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	// The move starts from before Slack's 0004: it is taken back, with all that came after it.
	applied := "SELECT EXISTS(SELECT FROM schema_history WHERE owner='slack' AND name='0004_slack_external_conversations.sql')::text"
	takeBack := func() {
		t.Helper()
		for query(applied) == "true" {
			if err := migration.Run(ctx, db, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	takeBack()

	owner, sharer, item := uuid.New(), uuid.New(), uuid.New()
	exec("WITH x(id,email,name) AS (VALUES ($1::uuid,'owner@example.test','Casey'),($2,'sharer@example.test','Jordan')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,'member' FROM x", owner, sharer)
	project, err := newTestQueries(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,encrypted_token) VALUES ('T1','Test','B1','\\x00')")
	exec("INSERT INTO slack_item_threads(team_id,channel_id,thread_ts,item_id,linked_by,linked_at,updates_by) VALUES ('T1','C1','100.1',$1,$2,'2026-12-01T10:00:00Z',$2)", item, owner)
	var comment int64
	if err := db.QueryRow(ctx, addCommentBefore, item, sharer, "A note").Scan(&comment); err != nil {
		t.Fatal(err)
	}
	// The trigger of Slack's queues the state change; the comment was shared and sent.
	exec("INSERT INTO item_activities(item_id,actor,field,new_value) VALUES ($1,$2,'state','x')", item, owner)
	exec("INSERT INTO slack_thread_posts(thread_id,activity_id,shared_by,due_at,attempts,sent_at) SELECT id,$1,$2,'2026-12-01T11:00:00Z',1,'2026-12-01T11:00:05Z' FROM slack_item_threads", comment, sharer)
	threads := "SELECT string_agg(concat_ws('|',channel_id,thread_ts,item_id,linked_by,linked_at AT TIME ZONE 'UTC',updates_by),',') FROM slack_item_threads"
	posts := "SELECT string_agg(concat_ws('|',x.activity_id,x.shared_by,x.attempts,x.sent_at IS NOT NULL),',' ORDER BY x.activity_id) FROM slack_thread_posts x"
	before, waiting := query(threads), query(posts)

	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	moved := query(`SELECT string_agg(concat_ws('|',o.provider,o.channel,o.thread,o.message,l.item_id,l.linked_by,l.linked_at AT TIME ZONE 'UTC',l.updates_by),',')
		FROM item_external_conversation_links l JOIN external_conversation_objects o ON o.id=l.object_id`)
	if want := "slack|C1|100.1||" + item.String() + "|" + owner.String() + "|2026-12-01 10:00:00|" + owner.String(); moved != want {
		t.Fatalf("the link moved as\n%s, want\n%s", moved, want)
	}
	if got := query("SELECT string_agg(concat_ws('|',x.activity_id,x.shared_by,x.attempts,x.sent_at IS NOT NULL),',' ORDER BY x.activity_id) FROM external_conversation_posts x"); got != waiting {
		t.Fatalf("the posts moved as %s, want %s", got, waiting)
	}
	if query("SELECT (to_regclass('slack_item_threads') IS NULL AND to_regclass('slack_thread_posts') IS NULL AND to_regproc('slack_queue_thread_post') IS NULL)::text") != "true" {
		t.Fatal("Slack's tables and trigger are gone")
	}

	takeBack()
	if got := query(threads); got != before {
		t.Fatalf("the thread came back as\n%s, want\n%s", got, before)
	}
	if got := query(posts); got != waiting {
		t.Fatalf("the posts came back as %s, want %s", got, waiting)
	}
	if query("SELECT count(*)::text FROM external_conversation_objects") != "0" {
		t.Fatal("core keeps no Slack thread once taken back")
	}
	// Slack's trigger queues again.
	exec("INSERT INTO item_activities(item_id,actor,field,new_value) VALUES ($1,$2,'assignee','x')", item, owner)
	if query("SELECT count(*)::text FROM slack_thread_posts WHERE sent_at IS NULL") != "2" {
		t.Fatal("Slack's trigger queues changes again")
	}
}

// addCommentBefore is addComment on the schema this test goes back to, before person columns ended in _id.
const addCommentBefore = `WITH n AS (SELECT nextval(pg_get_serial_sequence('item_activities','id')) AS id,text_mentions($1,$2,$3,'','{}') AS mentions),
 c AS (INSERT INTO item_comments(id,item_id,author,body,mentions) SELECT id,$1,$2,$3,mentions FROM n)
INSERT INTO item_activities(id,item_id,actor,field,new_value,comment_id,mentions) OVERRIDING SYSTEM VALUE SELECT id,$1,$2,'comment','',id,mentions FROM n RETURNING id`
