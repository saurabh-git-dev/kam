package database

import (
	"errors"
	"os"
	"testing"

	inboxq "kam/internal/core/inbox/queries"
	notificationsq "kam/internal/core/notifications/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core/items"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCommentReactions(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_REACTIONS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_REACTIONS_DATABASE_URL to an empty test database")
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
	count := func(sql string, args ...any) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	author, reader, viewer, outsider := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name) AS (VALUES ($1::uuid,'author@example.test','Ann'),($2,'reader@example.test','Ben'),($3,'viewer@example.test','Vic'),($4,'outsider@example.test','Oz')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`, author, reader, viewer, outsider)
	project, err := projectsq.New(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "RCT", Name: "Reactions", CreatorID: author})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member'),($1,$3,'viewer') ON CONFLICT DO NOTHING", project.ID, reader, viewer)
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Item',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, author)
	var comment int64
	if err := db.QueryRow(ctx, addComment, item, author, "Hello").Scan(&comment); err != nil {
		t.Fatal(err)
	}
	react := func(who uuid.UUID, emoji string, added bool, via string) (items.Reacted, error) {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		r, err := items.React(ctx, tx, items.Reaction{Actor: who, Key: "RCT", Item: item, Comment: comment, Emoji: emoji, Added: added, Via: via})
		if err == nil {
			err = tx.Commit(ctx)
		}
		return r, err
	}
	want := func(r items.Reacted, err error) func(changed bool, made int32) {
		return func(changed bool, made int32) {
			t.Helper()
			if err != nil || r.Changed != changed || r.MadeHere != made {
				t.Fatalf("got %+v, %v; want changed %t with %d made here", r, err, changed, made)
			}
		}
	}
	notes := func() int {
		t.Helper()
		return count("SELECT count(*) FROM inbox_entries WHERE recipient_id=$1 AND activity_id=$2 AND reaction IS NOT NULL", author, comment)
	}

	want(react(reader, "👍", true, ""))(true, 1)
	want(react(reader, "👍", true, ""))(false, 1)
	if n := count("SELECT count(*) FROM comment_reactions WHERE comment_id=$1", comment); n != 1 {
		t.Fatalf("one reaction per person and emoji, got %d", n)
	}
	want(react(viewer, "👍", true, ""))(true, 2)
	if _, err := react(outsider, "👍", true, ""); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("someone outside the project reacted: %v", err)
	}
	tx, _ := db.Begin(ctx)
	if _, err := items.React(ctx, tx, items.Reaction{Actor: reader, Key: "RCT", Item: uuid.New(), Comment: comment, Emoji: "👀", Added: true}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a reaction through another item's address: %v", err)
	}
	tx.Rollback(ctx)

	// The author hears of the latest one, and nothing goes elsewhere.
	inbox, err := inboxq.New(db).ListInbox(ctx, inboxq.ListInboxParams{Actor: author})
	if err != nil || len(inbox) != 1 || inbox[0].Reaction != "👍" || inbox[0].ActorID != viewer || inbox[0].ActorName != "Vic" {
		t.Fatalf("the author's inbox: %+v, %v", inbox, err)
	}
	if n := count("SELECT count(*) FROM notification_deliveries WHERE person_id=$1", author); n != 0 {
		t.Fatalf("a reaction was delivered %d times outside the inbox", n)
	}
	want(react(viewer, "👍", false, ""))(true, 1)
	if notes() != 0 {
		t.Fatal("the unread note stayed after the reaction was taken back")
	}
	want(react(author, "🎉", true, ""))(true, 1)
	if notes() != 0 {
		t.Fatal("the author was told of their own reaction")
	}

	// A rule of their own without reactions: the author is not told.
	exec(`INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'inbox')`, author)
	exec(`INSERT INTO notification_rules(place_id,position,minutes,events)
 SELECT id,0,0,'{comment}' FROM notification_channel_settings WHERE person_id=$1 AND provider='inbox'`, author)
	want(react(reader, "🚀", true, ""))(true, 1)
	if notes() != 0 {
		t.Fatal("the author was told though their rules leave reactions out")
	}
	exec(`UPDATE notification_rules r SET events='{comment,reaction}' FROM notification_channel_settings pl
 WHERE pl.id=r.place_id AND pl.person_id=$1 AND pl.provider='inbox'`, author)
	want(react(reader, "😕", true, ""))(true, 1)
	if notes() != 1 {
		t.Fatal("the author was not told after turning it on again")
	}
	// Reading the comment reads the note, though the comment is the author's own.
	if err := projectsq.New(db).MarkChangesRead(ctx, projectsq.MarkChangesReadParams{Key: "RCT", Actor: author, Ids: []int64{comment}}); err != nil {
		t.Fatal(err)
	}
	if n := count("SELECT count(*) FROM inbox_entries WHERE recipient_id=$1 AND read_at IS NULL", author); n != 0 {
		t.Fatal("the note stayed unread after its comment was read")
	}

	// A channel whose rule asks for reactions gets one, told as the reaction by whoever made it, and another reaction
	// after it was sent goes out again.
	exec(`INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'email')`, author)
	exec(`INSERT INTO notification_rules(place_id,position,minutes,events)
 SELECT id,0,60,'{reaction}' FROM notification_channel_settings WHERE person_id=$1 AND provider='email'`, author)
	emails := func() int {
		t.Helper()
		return count("SELECT count(*) FROM notification_deliveries WHERE person_id=$1 AND provider='email' AND activity_id=$2", author, comment)
	}
	want(react(viewer, "👀", true, ""))(true, 1)
	if emails() != 1 {
		t.Fatal("a reaction did not reach the channel whose rule asks for it")
	}
	notices, err := notificationsq.New(db).ChannelNotices(ctx, notificationsq.ChannelNoticesParams{Provider: "email", PersonID: author, ActivityIds: []int64{comment}})
	if err != nil || len(notices) != 1 || notices[0].Field != "reaction" || notices[0].ActorName != "Vic" || notices[0].Reaction != "👀" || notices[0].Mentioned {
		t.Fatalf("the notice: %+v, %v", notices, err)
	}
	exec("DELETE FROM notification_deliveries WHERE person_id=$1", author)
	want(react(reader, "👏", true, ""))(true, 1)
	if emails() != 1 {
		t.Fatal("a later reaction did not go out again")
	}
	exec("DELETE FROM notification_rules r USING notification_channel_settings pl WHERE pl.id=r.place_id AND pl.person_id=$1 AND pl.provider='email'", author)

	// A reaction from a chat service does not count as made in kam, so it is not sent back.
	want(react(viewer, "🚀", true, "slack"))(true, 1)
	want(react(reader, "🚀", false, ""))(true, 0)

	exec("DELETE FROM item_comments WHERE id=$1", comment)
	if n := count("SELECT count(*) FROM comment_reactions"); n != 0 {
		t.Fatalf("%d reactions outlived their comment", n)
	}
}
