package database

import (
	"errors"
	"os"
	"testing"

	inboxq "kam/internal/core/inbox/queries"
	itemsq "kam/internal/core/items/queries"
	notificationsq "kam/internal/core/notifications/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core/items"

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
	if err := upToDate(ctx, db); err != nil {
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
	notifyNow(t, db)
	exec("UPDATE work_items SET updated_at=now()-interval '1 day' WHERE id=$1", item)
	react := func(who uuid.UUID, emoji string, added bool, via string) (items.Reacted, error) {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if via != "" {
			if _, err := tx.Exec(ctx, "SELECT set_config('app.via','conversation:'||$1::text,true)", via); err != nil {
				t.Fatal(err)
			}
		}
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
	logged := func() int {
		t.Helper()
		return count("SELECT count(*) FROM item_activities WHERE comment_id=$1 AND field='reaction'", comment)
	}
	// The author's entries about reactions, unread ones only with unread.
	entries := func(unread bool) int {
		t.Helper()
		return count(`SELECT count(*) FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id
 WHERE e.recipient_id=$1 AND a.field='reaction' AND (NOT $2 OR e.read_at IS NULL)`, author, unread)
	}

	want(react(reader, "👍", true, ""))(true, 1)
	want(react(reader, "👍", true, ""))(false, 1)
	if n := count("SELECT count(*) FROM comment_reactions WHERE comment_id=$1", comment); n != 1 {
		t.Fatalf("one reaction per person and emoji, got %d", n)
	}
	if logged() != 1 {
		t.Fatalf("a reaction that changed nothing was logged: %d rows", logged())
	}
	var old, emoji string
	if err := db.QueryRow(ctx, "SELECT coalesce(old_value,''),new_value FROM item_activities WHERE comment_id=$1 AND field='reaction'", comment).Scan(&old, &emoji); err != nil || old != "" || emoji != "👍" {
		t.Fatalf("the reaction's row: %q %q %v", old, emoji, err)
	}
	if n := count("SELECT count(*) FROM work_items WHERE id=$1 AND updated_at>now()-interval '1 hour'", item); n != 0 {
		t.Fatal("a reaction counted as a change of the item")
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
	if logged() != 2 {
		t.Fatalf("a refused reaction was logged: %d rows", logged())
	}

	// The job tells the author of each reaction, in an entry of its own, and nobody else; nothing goes to webhooks.
	notifyNow(t, db)
	inbox, err := inboxq.New(db).ListInbox(ctx, inboxq.ListInboxParams{Actor: author})
	if err != nil || len(inbox) != 2 || inbox[0].Field != "reaction" || inbox[0].Reaction != "👍" || inbox[0].ActorID != viewer ||
		inbox[0].ActorName != "Vic" || inbox[0].CommentID != comment || inbox[0].NewValue != "Hello" || inbox[1].ActorID != reader {
		t.Fatalf("the author's inbox: %+v, %v", inbox, err)
	}
	if n := count("SELECT count(*) FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id WHERE a.field='reaction' AND e.recipient_id<>$1", author); n != 0 {
		t.Fatalf("%d others were told of a reaction", n)
	}
	if n := count("SELECT count(*) FROM notification_deliveries WHERE person_id=$1", author); n != 0 {
		t.Fatalf("a reaction was delivered %d times outside the inbox", n)
	}
	if n := count("SELECT count(*) FROM webhook_deliveries d JOIN item_activities a ON a.id=d.activity_id WHERE a.field='reaction'"); n != 0 {
		t.Fatalf("a reaction went to %d webhooks", n)
	}
	// The project's own unread number leaves reactions out; the inbox counts them.
	counts, err := projectsq.New(db).UnreadProjectCounts(ctx, author)
	if err != nil || len(counts) != 1 || counts[0].Unread != 0 || counts[0].Reactions != 2 {
		t.Fatalf("the unread counts: %+v, %v", counts, err)
	}

	// Taken back before it was read: the unread entry goes, the history keeps both, and nobody is told.
	want(react(viewer, "👍", false, ""))(true, 1)
	notifyNow(t, db)
	if entries(false) != 1 || logged() != 3 {
		t.Fatalf("taken back: %d entries, %d rows in the log", entries(false), logged())
	}
	if err := db.QueryRow(ctx, "SELECT old_value,new_value FROM item_activities WHERE comment_id=$1 AND field='reaction' ORDER BY id DESC LIMIT 1", comment).Scan(&old, &emoji); err != nil || old != "👍" || emoji != "" {
		t.Fatalf("the row of the reaction taken back: %q %q %v", old, emoji, err)
	}
	// Taken back while it still waited for the job: it is never told.
	want(react(viewer, "🎉", true, ""))(true, 1)
	want(react(viewer, "🎉", false, ""))(true, 0)
	notifyNow(t, db)
	if entries(false) != 1 {
		t.Fatalf("a reaction taken back before the job ran was told: %d entries", entries(false))
	}
	// Taken back after it was read: the read entry stays.
	if err := projectsq.New(db).MarkChangesRead(ctx, projectsq.MarkChangesReadParams{Key: "RCT", Actor: author, Ids: []int64{inbox[1].ActivityID}}); err != nil {
		t.Fatal(err)
	}
	if entries(true) != 0 {
		t.Fatal("the entry stayed unread after it was read")
	}
	want(react(reader, "👍", false, ""))(true, 0)
	notifyNow(t, db)
	if entries(false) != 1 {
		t.Fatal("a read entry went when its reaction was taken back")
	}
	want(react(author, "🎉", true, ""))(true, 1)
	notifyNow(t, db)
	if entries(false) != 1 {
		t.Fatal("the author was told of their own reaction")
	}
	if logged() != 7 {
		t.Fatalf("the log should keep every reaction and every one taken back: %d rows", logged())
	}

	// A rule of their own without reactions: the author is not told.
	exec(`INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'inbox')`, author)
	exec(`INSERT INTO notification_rules(place_id,position,minutes,events)
 SELECT id,0,0,'{comment}' FROM notification_channel_settings WHERE person_id=$1 AND provider='inbox'`, author)
	want(react(reader, "🚀", true, ""))(true, 1)
	notifyNow(t, db)
	if entries(true) != 0 {
		t.Fatal("the author was told though their rules leave reactions out")
	}
	exec(`UPDATE notification_rules r SET events='{comment,reaction}' FROM notification_channel_settings pl
 WHERE pl.id=r.place_id AND pl.person_id=$1 AND pl.provider='inbox'`, author)
	want(react(reader, "😕", true, ""))(true, 1)
	notifyNow(t, db)
	if entries(true) != 1 {
		t.Fatal("the author was not told after turning it on again")
	}
	// Opening the item does not read it: a reaction is read where its comment is, as a comment is.
	unread, err := projectsq.New(db).UnreadProjectChanges(ctx, projectsq.UnreadProjectChangesParams{Key: "RCT", Actor: author})
	if err != nil || len(unread) != 1 || unread[0].Field != "reaction" || unread[0].CommentID == nil || *unread[0].CommentID != comment || unread[0].Reaction != "😕" {
		t.Fatalf("the unread changes: %+v, %v", unread, err)
	}
	if err := itemsq.New(db).MarkItemSeen(ctx, itemsq.MarkItemSeenParams{ItemID: item, Key: "RCT", Actor: author}); err != nil || entries(true) != 1 {
		t.Fatal("opening the item read the reaction:", err)
	}
	if err := projectsq.New(db).MarkChangesRead(ctx, projectsq.MarkChangesReadParams{Key: "RCT", Actor: author, Ids: []int64{unread[0].ID}}); err != nil {
		t.Fatal(err)
	}
	if entries(true) != 0 {
		t.Fatal("the reaction stayed unread after it was read")
	}

	// A channel whose rule asks for reactions gets one, told as the reaction by whoever made it, with the comment.
	exec(`INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'email')`, author)
	exec(`INSERT INTO notification_rules(place_id,position,minutes,events)
 SELECT id,0,60,'{reaction}' FROM notification_channel_settings WHERE person_id=$1 AND provider='email'`, author)
	want(react(viewer, "👀", true, ""))(true, 1)
	notifyNow(t, db)
	var told int64
	if err := db.QueryRow(ctx, "SELECT activity_id FROM notification_deliveries WHERE person_id=$1 AND provider='email'", author).Scan(&told); err != nil {
		t.Fatal("a reaction did not reach the channel whose rule asks for it:", err)
	}
	notices, err := notificationsq.New(db).ChannelNotices(ctx, notificationsq.ChannelNoticesParams{Provider: "email", PersonID: author, ActivityIds: []int64{told}})
	if err != nil || len(notices) != 1 || notices[0].Field != "reaction" || notices[0].ActorName != "Vic" || notices[0].Reaction != "👀" ||
		notices[0].Comment != "Hello" || notices[0].Mentioned {
		t.Fatalf("the notice: %+v, %v", notices, err)
	}
	// Taking it back drops what still waits to go out.
	want(react(viewer, "👀", false, ""))(true, 0)
	if n := count("SELECT count(*) FROM notification_deliveries WHERE person_id=$1", author); n != 0 {
		t.Fatal("an email of a reaction taken back still waits")
	}
	exec("DELETE FROM notification_rules r USING notification_channel_settings pl WHERE pl.id=r.place_id AND pl.person_id=$1 AND pl.provider='email'", author)

	// A reaction from a chat service is logged as made there, and does not count as made in kam.
	want(react(viewer, "🚀", true, "slack"))(true, 1)
	var via string
	if err := db.QueryRow(ctx, "SELECT via FROM item_activities WHERE comment_id=$1 AND field='reaction' ORDER BY id DESC LIMIT 1", comment).Scan(&via); err != nil || via != "conversation:slack" {
		t.Fatalf("the reaction from a chat service: %q %v", via, err)
	}
	want(react(reader, "🚀", false, ""))(true, 0)

	// The history shows reactions only when asked; the line names whose comment it was.
	history, _, err := items.ActivitiesPage(ctx, db, "RCT", item, reader, 0, 100, false)
	if err != nil || len(history) != 1 || history[0].Field != "comment" {
		t.Fatalf("the history without reactions: %+v, %v", history, err)
	}
	history, _, err = items.ActivitiesPage(ctx, db, "RCT", item, reader, 0, 100, true)
	if err != nil || len(history) != logged()+1 || history[0].Field != "reaction" || history[0].CommentAuthor != "Ann" || history[0].OldValue != "🚀" {
		t.Fatalf("the history with reactions: %+v, %v", history, err)
	}
	if all, err := items.ItemHistory(ctx, db, items.ItemHistoryParams{Key: "RCT", ItemID: item, Actor: reader}); err != nil || len(all) != 1 {
		t.Fatalf("the whole history, as get_item reads it: %d rows, %v", len(all), err)
	}

	exec("DELETE FROM item_comments WHERE id=$1", comment)
	if n := count("SELECT count(*) FROM comment_reactions"); n != 0 {
		t.Fatalf("%d reactions outlived their comment", n)
	}
}
