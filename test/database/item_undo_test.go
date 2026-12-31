package database

import (
	"errors"
	"os"
	"testing"
	"time"

	"kam/internal/core/items"
	itemsq "kam/internal/core/items/queries"
	projectsq "kam/internal/core/projects/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// One undo in core reverts a person's own changes of an item, each kind of field and several of one command together,
// refuses what is not theirs, gone, changed since or not undone, and takes away what waited to be told of them.
func TestItemUndo(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_ITEM_UNDO_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_ITEM_UNDO_DATABASE_URL to an empty test database")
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
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string, args ...any) string {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, "SELECT coalesce(("+sql+")::text,'none')", args...).Scan(&got); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return got
	}
	want := func(sql, expected string, args ...any) {
		t.Helper()
		if got := text(sql, args...); got != expected {
			t.Fatalf("%s: want %s, got %s", sql, expected, got)
		}
	}
	owner, other, helper, stranger := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name) AS (VALUES ($1::uuid,'owner@example.test','Casey'),($2,'other@example.test','Jordan'),($3,'helper@example.test','Robin'),
 ($4,'stranger@example.test','Sam')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`,
		owner, other, helper, stranger)
	project, err := newTestQueries(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'member')", project.ID, other, helper)
	exec("INSERT INTO labels(project_id,name,color) VALUES ($1,'bug','red'),($1,'ui','blue')", project.ID)
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Fix login',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	first := text("SELECT state_id FROM work_items WHERE id=$1", item)
	second := text("SELECT id FROM project_states WHERE project_id=$1 ORDER BY position OFFSET 1 LIMIT 1", project.ID)
	label := func(name string) uuid.UUID {
		return uuid.MustParse(text("SELECT id FROM labels WHERE project_id=$1 AND name=$2", project.ID, name))
	}

	// command runs one command of a person in a transaction of its own and gives the entries it recorded.
	command := func(person uuid.UUID, do func(tx pgx.Tx) error) []int64 {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if err := do(tx); err != nil {
			t.Fatal(err)
		}
		rows, err := tx.Query(ctx, "SELECT id FROM item_activities WHERE item_id=$1 AND actor_id=$2 AND created_at=now() ORDER BY id", item, person)
		if err != nil {
			t.Fatal(err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
		if err != nil || len(ids) == 0 {
			t.Fatalf("the command recorded nothing: %v", err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		return ids
	}
	undo := func(person uuid.UUID, ids []int64, after time.Time) ([]items.UndoneChange, error) {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		changes, err := items.Undo(ctx, tx, items.UndoParams{Key: "TST", Item: item, Actor: person, Activity: ids, MadeAfter: after})
		if err == nil {
			err = tx.Commit(ctx)
		}
		return changes, err
	}
	undone := func(person uuid.UUID, ids []int64) []items.UndoneChange {
		t.Helper()
		changes, err := undo(person, ids, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if len(changes) != len(ids) {
			t.Fatalf("want %d changes undone, got %+v", len(ids), changes)
		}
		return changes
	}
	refused := func(person uuid.UUID, ids []int64, after time.Time, expected error) {
		t.Helper()
		if _, err := undo(person, ids, after); !errors.Is(err, expected) {
			t.Fatalf("want %v, got %v", expected, err)
		}
	}
	move := func(state string) func(pgx.Tx) error {
		return func(tx pgx.Tx) error {
			_, err := items.MoveItems(ctx, tx, itemsq.MoveItemsParams{Key: "TST", Actor: owner, ItemIds: []uuid.UUID{item}, StateID: uuid.MustParse(state)}, false)
			return err
		}
	}
	toggleLabel := func(person uuid.UUID, name string, selected bool) func(pgx.Tx) error {
		return func(tx pgx.Tx) error {
			_, err := items.ToggleItemLabel(ctx, tx, items.ToggleItemLabelParams{Key: "TST", Actor: person, ItemID: item, LabelID: label(name), Selected: selected})
			return err
		}
	}
	toggleAssignee := func(person uuid.UUID, selected bool) func(pgx.Tx) error {
		return func(tx pgx.Tx) error {
			_, err := items.ToggleItemAssignee(ctx, tx, items.ToggleItemAssigneeParams{Key: "TST", Actor: owner, ItemID: item, PersonID: person, Selected: selected})
			return err
		}
	}
	labels := "SELECT string_agg(l.name,',' ORDER BY l.name) FROM item_labels il JOIN labels l ON l.id=il.label_id WHERE il.item_id=$1"
	assignees := "SELECT string_agg(p.name,',' ORDER BY p.name) FROM item_assignees a JOIN people p ON p.id=a.person_id WHERE a.item_id=$1"

	// The status goes back, and the change says what it was in words.
	changes := undone(owner, command(owner, move(second)))
	if changes[0].Field != "state" || changes[0].OldValue != first || changes[0].NewLabel == "" || changes[0].NewLabel == second {
		t.Fatalf("the change of status: %+v", changes[0])
	}
	want("SELECT state_id FROM work_items WHERE id=$1", first, item)

	// Priority and due date of one command go back together.
	edit := command(owner, func(tx pgx.Tx) error {
		due := "2027-01-15"
		_, err := items.BulkEditItemProperties(ctx, tx, items.BulkEditItemPropertiesParams{Key: "TST", Actor: owner, ItemIds: []uuid.UUID{item}, Priority: "high", DueDate: &due})
		return err
	})
	if len(edit) != 2 {
		t.Fatalf("priority and due date: %v", edit)
	}
	undone(owner, edit)
	want("SELECT priority||' '||coalesce(due_date::text,'-') FROM work_items WHERE id=$1", "none -", item)

	// A label added is taken off, and one taken off is put back; others stay as they are.
	command(owner, toggleLabel(owner, "ui", true))
	undone(owner, command(owner, toggleLabel(owner, "bug", true)))
	want(labels, "ui", item)
	undone(owner, command(owner, toggleLabel(owner, "ui", false)))
	want(labels, "ui", item)

	// An assignee added is taken off and one taken off is put back, without touching the others.
	command(owner, toggleAssignee(helper, true))
	undone(owner, command(owner, toggleAssignee(other, true)))
	want(assignees, "Robin", item)
	undone(owner, command(owner, toggleAssignee(helper, false)))
	want(assignees, "Robin", item)

	// Several changes of one command go back together.
	several := command(owner, func(tx pgx.Tx) error {
		for _, step := range []func(pgx.Tx) error{move(second), toggleLabel(owner, "bug", true), toggleAssignee(other, true)} {
			if err := step(tx); err != nil {
				return err
			}
		}
		return nil
	})
	if len(several) != 3 {
		t.Fatalf("three changes: %v", several)
	}
	undone(owner, several)
	want("SELECT state_id FROM work_items WHERE id=$1", first, item)
	want(labels, "ui", item)
	want(assignees, "Robin", item)

	// A comment of the person is deleted.
	comment := command(owner, func(tx pgx.Tx) error {
		_, err := items.CommentItem(ctx, tx, items.CommentItemParams{Key: "TST", Actor: owner, ItemID: item, Body: "Looks done"})
		return err
	})
	undone(owner, comment)
	want("SELECT count(*) FROM item_comments WHERE item_id=$1 AND deleted_at IS NULL", "0", item)

	// Refusals change nothing.
	refused(owner, comment, time.Time{}, items.ErrUndoneAlready)
	refused(owner, []int64{several[0] + 100000}, time.Time{}, items.ErrUndoneAlready)
	theirs := command(other, toggleLabel(other, "bug", true))
	refused(owner, theirs, time.Time{}, items.ErrNotTheirs)
	refused(stranger, theirs, time.Time{}, pgx.ErrNoRows)
	var title int64
	if err := db.QueryRow(ctx, "INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES ($1,$2,'title','Fix login','Fix sign-in') RETURNING id", item, owner).Scan(&title); err != nil {
		t.Fatal(err)
	}
	refused(owner, []int64{title}, time.Time{}, items.ErrNotUndoable)
	refused(owner, nil, time.Time{}, items.ErrNotUndoable)
	late := command(owner, move(second))
	refused(owner, late, time.Now().Add(time.Hour), items.ErrUndoTooLate)
	command(owner, toggleLabel(owner, "ui", false))
	refused(owner, late, time.Time{}, items.ErrChangedSince)
	want("SELECT state_id FROM work_items WHERE id=$1", second, item)

	// What waited to be told of the change and of its revert goes: the person's notification and both posts into the
	// linked conversation.
	var channel uuid.UUID
	if err := db.QueryRow(ctx, "INSERT INTO discussion_channels(kind,source,key) VALUES ('external','chatkind','C1') RETURNING id").Scan(&channel); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO item_discussion_links(item_id,channel_id,thread_key,linked_by) VALUES ($1,$2,'100.1',$3)", item, channel, owner)
	exec("INSERT INTO item_subscriptions(item_id,channel_id,thread_key,comments,subscribed_by) VALUES ($1,$2,'100.1',false,$3)", item, channel, owner)
	told := command(owner, move(first))
	exec("INSERT INTO inbox_entries(item_activity_id,recipient_id,at) VALUES ($1,$2,now())", told[0], other)
	exec("INSERT INTO notification_deliveries(person_id,entry_id,provider,due_at) SELECT $1,id,'slack',now() FROM inbox_entries WHERE recipient_id=$1 AND item_activity_id=$2", other, told[0])
	want("SELECT count(*) FROM discussion_posts WHERE item_id=$1 AND sent_at IS NULL", "1", item)
	undone(owner, told)
	want("SELECT count(*) FROM notification_deliveries n JOIN inbox_entries e ON e.id=n.entry_id WHERE e.item_activity_id=$1", "0", told[0])
	want("SELECT count(*) FROM discussion_posts WHERE item_id=$1", "0", item)
	want("SELECT count(*) FROM item_activities WHERE item_id=$1 AND actor_id=$2 AND field='state' AND id>$3", "1", item, owner, told[0])
}
