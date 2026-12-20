package integration

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	boardq "kam/internal/core/board/queries"
	"kam/internal/core/items"
	itemsq "kam/internal/core/items/queries"
	projectsq "kam/internal/core/projects/queries"

	inboxq "kam/internal/core/inbox/queries"

	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A project of 20,000 items with years of comments and a full inbox: changes, comments and lookups stay quick
// (ATL-224). The limits are several times what the queries take, so a slow machine passes and a query that reads
// everything again fails.
func TestScale(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SCALE_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SCALE_DATABASE_URL to an empty test database")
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
	q := newTestQueries(db)
	s := seedScale(ctx, t, db, q)

	t.Run("time zones need no lookup", func(t *testing.T) {
		for _, name := range []string{"today", "next_bundle", "time_zone"} {
			var body string
			if err := db.QueryRow(ctx, "SELECT pg_get_functiondef($1::regproc)", name).Scan(&body); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(body, "pg_timezone_names") {
				t.Fatalf("%s reads pg_timezone_names, which takes milliseconds for every recipient of every change", name)
			}
		}
		// A name Postgres does not know is cleared, so the functions above never meet one.
		var zone string
		if err := db.QueryRow(ctx, "UPDATE people SET time_zone='Nowhere/Atlantis' WHERE id=$1 RETURNING time_zone", s.guest).Scan(&zone); err != nil {
			t.Fatal(err)
		}
		if zone != "" {
			t.Fatalf("unknown time zone kept: %q", zone)
		}
		if err := db.QueryRow(ctx, "UPDATE people SET time_zone='Europe/Berlin' WHERE id=$1 RETURNING time_zone", s.guest).Scan(&zone); err != nil || zone != "Europe/Berlin" {
			t.Fatalf("known time zone not kept: %q %v", zone, err)
		}
	})

	t.Run("lookups by activity use an index", func(t *testing.T) {
		// Every change looks for the inbox entries it undoes, and every delete for the rows that point at it.
		for _, sql := range []string{
			"SELECT 1 FROM inbox_entries WHERE activity_id=1",
			"SELECT 1 FROM inbox_entries WHERE first_activity_id=1",
			"SELECT 1 FROM notification_deliveries WHERE person_id='" + s.member.String() + "' AND activity_id=1",
			"SELECT 1 FROM item_labels WHERE label_id='" + uuid.NewString() + "'",
		} {
			noFullScan(ctx, t, db, sql)
		}
	})

	t.Run("the board", func(t *testing.T) {
		// What a board load asks for beside the states: about 7,000 open and recent items, their links and people.
		scope := boardq.BoardPeopleParams{Key: s.key, Actor: s.member}
		quick(t, "the board's items, links and people", 600*time.Millisecond, func() {
			items, err := q.BoardItems(ctx, boardq.BoardItemsParams{Actor: s.member, Key: s.key, Older: []byte("{}")})
			if err != nil || len(items) < 6000 {
				t.Fatalf("board items %d: %v", len(items), err)
			}
			if _, err := q.BoardRelationItems(ctx, boardq.BoardRelationItemsParams{Key: s.key, Actor: s.member}); err != nil {
				t.Fatal(err)
			}
			if _, err := q.RestrictedRelationKeys(ctx, boardq.RestrictedRelationKeysParams{Key: s.key, Actor: s.member}); err != nil {
				t.Fatal(err)
			}
			if people, err := q.BoardPeople(ctx, scope); err != nil || len(people) < 3 {
				t.Fatalf("board people %d: %v", len(people), err)
			}
		})
	})

	t.Run("search", func(t *testing.T) {
		find := func(words string) []itemsq.SearchWorkItemsRow {
			rows, err := q.SearchWorkItems(ctx, itemsq.SearchWorkItemsParams{Search: words, Actor: s.member})
			if err != nil {
				t.Fatal(err)
			}
			return rows
		}
		// A word in thousands of titles and comments, a word nowhere, and an item's key.
		quick(t, "searching a common word", 300*time.Millisecond, func() {
			if rows := find("webhook"); len(rows) != 51 {
				t.Fatalf("found %d", len(rows))
			}
		})
		quick(t, "searching a missing word", 150*time.Millisecond, func() {
			if rows := find("zebra"); len(rows) != 0 {
				t.Fatalf("found %d", len(rows))
			}
		})
		if rows := find("scale-1234"); len(rows) == 0 || rows[0].Number != 1234 {
			t.Fatalf("the item named by its key should come first: %+v", rows)
		}
	})

	t.Run("the inbox", func(t *testing.T) {
		quick(t, "the inbox of 30,000 changes", 100*time.Millisecond, func() {
			rows, err := q.ListInbox(ctx, inboxq.ListInboxParams{Actor: s.member})
			if err != nil || len(rows) != 100 {
				t.Fatalf("inbox %d: %v", len(rows), err)
			}
			for i := 1; i < len(rows); i++ {
				if rows[i].At.Time.After(rows[i-1].At.Time) {
					t.Fatal("the inbox should show the newest first")
				}
			}
		})
	})

	t.Run("changes to thousands of items", func(t *testing.T) {
		count := func(sql string, args ...any) int {
			t.Helper()
			var n int
			if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		told := func(module uuid.UUID) int {
			return count(`SELECT (SELECT count(*) FROM inbox_queue q JOIN item_activities a ON a.id=q.activity_id WHERE a.field='module' AND a.old_value=$1::text)
 + (SELECT count(*) FROM inbox_entries e JOIN item_activities a ON a.id=e.activity_id WHERE a.field='module' AND a.old_value=$1::text)`, module)
		}
		// The member wants to hear of module changes, so a deleted module would tell them of each of its items.
		if _, err := db.Exec(ctx, `WITH p AS (INSERT INTO notification_places(person_id,provider) VALUES($1,'inbox')
 ON CONFLICT (person_id,provider) DO UPDATE SET provider=excluded.provider RETURNING id)
 INSERT INTO notification_rules(place_id,position,every_minutes,events) SELECT id,9,0,'{module}' FROM p ON CONFLICT DO NOTHING`, s.member); err != nil {
			t.Fatal(err)
		}
		var module, kept, label uuid.UUID
		if err := db.QueryRow(ctx, `WITH m AS (INSERT INTO modules(project_id,name) VALUES ($1,'Old work') RETURNING id),
 k AS (INSERT INTO modules(project_id,name) VALUES ($1,'Kept') RETURNING id),
 l AS (INSERT INTO labels(project_id,name,color) VALUES ($1,'Everywhere','#888') RETURNING id)
 SELECT m.id,k.id,l.id FROM m,k,l`, s.project).Scan(&module, &kept, &label); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "UPDATE work_items SET module_id=CASE WHEN number=2 THEN $3::uuid ELSE $2::uuid END WHERE project_id=$1 AND number BETWEEN 2 AND 2001", s.project, module, kept); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, "INSERT INTO item_labels(project_id,item_id,label_id) SELECT project_id,id,$2 FROM work_items WHERE project_id=$1 AND number<=4000", s.project, label); err != nil {
			t.Fatal(err)
		}
		once(t, "deleting a module of 2,000 items", 1500*time.Millisecond, func() {
			_, _ = q.DeleteModule(ctx, boardq.DeleteModuleParams{ModuleID: module, Key: s.key, Actor: s.owner})
		})
		if n := count("SELECT count(*) FROM item_activities WHERE field='module' AND old_value=$1::text", module); n != 1999 {
			t.Fatalf("each item keeps in its history that it left the module: %d", n)
		}
		if n := told(module); n != 0 {
			t.Fatalf("a deleted module should tell nobody of each item, told %d", n)
		}
		// Taking one item out of a module that stays is still news for those who follow it.
		if _, err := db.Exec(ctx, "WITH w AS (UPDATE work_items SET module_id=NULL WHERE project_id=$1 AND number=2 RETURNING id) INSERT INTO item_activities(item_id,actor,field,old_value,new_value) SELECT id,$2,'module',$3::text,'' FROM w", s.project, s.owner, kept); err != nil {
			t.Fatal(err)
		}
		if n := told(kept); n != 1 {
			t.Fatalf("leaving a module that stays should be told, told %d", n)
		}
		once(t, "removing a label from 4,000 items", 300*time.Millisecond, func() {
			_, _ = q.RemoveLabel(ctx, boardq.RemoveLabelParams{ID: label, Key: s.key, Actor: s.owner})
		})
		if n := count("SELECT count(*) FROM item_labels WHERE label_id=$1", label); n != 0 {
			t.Fatalf("the label stayed on %d items", n)
		}
	})

	t.Run("a comment", func(t *testing.T) {
		quick(t, "a comment on an item with followers", 150*time.Millisecond, func() {
			if _, err := items.CommentItem(ctx, db, items.CommentItemParams{Actor: s.owner, Body: "Checked again", Key: s.key, ItemID: s.items[100]}); err != nil {
				t.Fatal(err)
			}
		})
	})

	t.Run("moving work", func(t *testing.T) {
		states := []uuid.UUID{s.started, s.open}
		run := 0
		quick(t, "moving 20 items", 400*time.Millisecond, func() {
			run++
			if n, err := q.MoveItems(ctx, itemsq.MoveItemsParams{Key: s.key, ItemIds: s.items[200:220], StateID: states[run%2], Actor: s.owner}); err != nil || n != 20 {
				t.Fatalf("moved %d: %v", n, err)
			}
		})
	})

	t.Run("deleting a comment", func(t *testing.T) {
		item := s.items[300] // Number 301: it has three comments, one for each run.
		quick(t, "deleting a comment with inbox entries", 150*time.Millisecond, func() {
			var id int64
			if err := db.QueryRow(ctx, "SELECT min(id) FROM item_activities WHERE field='comment' AND item_id=$1", item).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if _, err := items.DeleteComment(ctx, db, id, s.owner); err != nil {
				t.Fatal(err)
			}
		})
	})
}

type scaleData struct {
	key                  string
	project              uuid.UUID
	owner, member, guest uuid.UUID
	open, started, done  uuid.UUID
	items                []uuid.UUID
}

// seedScale makes project SCALE: 20,000 items, half with three comments, every change in the member's inbox.
func seedScale(ctx context.Context, t *testing.T, db *pgxpool.Pool, q testQueries) scaleData {
	t.Helper()
	s := scaleData{key: "SCALE", owner: uuid.New(), member: uuid.New(), guest: uuid.New()}
	for name, id := range map[string]uuid.UUID{"owner": s.owner, "member": s.member, "guest": s.guest} {
		role := "member"
		if name == "guest" {
			role = "viewer"
		}
		if _, err := db.Exec(ctx, "WITH x(id,email,name) AS (VALUES ($1::uuid,$2,$3)), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,$4 FROM x", id, name+"@scale.test", "Scale "+name, role); err != nil {
			t.Fatal(err)
		}
		if err := startTestSession(ctx, q, "scale-"+name, id); err != nil {
			t.Fatal(err)
		}
	}
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: s.key, Name: "Scale", CreatorID: s.owner})
	if err != nil {
		t.Fatal(err)
	}
	s.project = project.ID
	if _, err := db.Exec(ctx, "INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'viewer')", s.project, s.member, s.guest); err != nil {
		t.Fatal(err)
	}
	state := func(group string) uuid.UUID {
		var id uuid.UUID
		if err := db.QueryRow(ctx, "SELECT id FROM project_states WHERE project_id=$1 AND state_group=$2 ORDER BY position LIMIT 1", s.project, group).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	s.open, s.started, s.done = state("unstarted"), state("started"), state("completed")
	// Loaded without triggers, as years of use would have left it: items, comments, followers and their inbox.
	seed := strings.NewReplacer("$project", "'"+s.project.String()+"'", "$open", "'"+s.open.String()+"'", "$done", "'"+s.done.String()+"'",
		"$owner", "'"+s.owner.String()+"'", "$member", "'"+s.member.String()+"'")
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, seed.Replace(`
SET LOCAL session_replication_role=replica;
INSERT INTO work_items(project_id,number,title,description,state_id,created_by,rank,completed_at,closed_at)
SELECT $project,n,'Item '||n||' '||(ARRAY['login','board','export','webhook','search'])[1+n%5],
 'Work on the '||(ARRAY['release','import','sync','calendar'])[1+n%4]||' flow, step '||n,
 (CASE WHEN n%3=0 THEN $open ELSE $done END)::uuid,$owner,n,
 CASE WHEN n%3<>0 THEN now()-make_interval(days=>n%700) END,CASE WHEN n%3<>0 THEN now()-make_interval(days=>n%700) END
FROM generate_series(1,20000) n;
INSERT INTO project_counters(project_id,last_number) VALUES ($project,20000) ON CONFLICT (project_id) DO UPDATE SET last_number=20000;
INSERT INTO item_assignees(item_id,person_id) SELECT id,$member FROM work_items WHERE project_id=$project AND number%2=0;
INSERT INTO item_watchers(item_id,person_id,watching) SELECT id,$member,true FROM work_items WHERE project_id=$project;
WITH n AS (SELECT nextval(pg_get_serial_sequence('item_activities','id')) AS id,w.id AS item_id,'Comment '||k||' about the webhook and the release' AS body,w.created_at+make_interval(days=>k) AS at
  FROM work_items w,generate_series(1,3) k WHERE w.project_id=$project AND w.number%2=1),
 c AS (INSERT INTO item_comments(id,item_id,author,body,created_at) SELECT id,item_id,$owner,body,at FROM n)
INSERT INTO item_activities(id,item_id,actor,field,new_value,comment_id,at) OVERRIDING SYSTEM VALUE SELECT id,item_id,$owner,'comment',body,id,at FROM n;
INSERT INTO item_activities(item_id,actor,field,old_value,new_value,at)
 SELECT w.id,$owner,'state',$open::text,w.state_id::text,w.created_at FROM work_items w WHERE w.project_id=$project;
INSERT INTO inbox_entries(activity_id,recipient,read_at,first_activity_id,alerted,shown_at)
 SELECT a.id,$member,CASE WHEN a.id%5<>0 THEN a.at END,a.id,true,a.at
 FROM item_activities a JOIN work_items w ON w.id=a.item_id WHERE w.project_id=$project;
ANALYZE work_items; ANALYZE item_activities; ANALYZE inbox_entries; ANALYZE item_assignees; ANALYZE item_watchers;`)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(ctx, "SELECT id FROM work_items WHERE project_id=$1 ORDER BY number", s.project)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		s.items = append(s.items, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return s
}

// noFullScan fails when Postgres would read a whole table to answer sql, even with sequential scans made costly.
func noFullScan(ctx context.Context, t *testing.T, db *pgxpool.Pool, sql string) {
	t.Helper()
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL enable_seqscan=off"); err != nil {
		t.Fatal(err)
	}
	rows, err := tx.Query(ctx, "EXPLAIN "+sql)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
	}
	if strings.Contains(strings.Join(lines, "\n"), "Seq Scan") {
		t.Fatalf("%s reads the whole table:\n%s", sql, strings.Join(lines, "\n"))
	}
}

// once runs fn a single time, for changes that cannot be made twice, and fails when it took longer than limit.
func once(t *testing.T, what string, limit time.Duration, fn func()) {
	t.Helper()
	start := time.Now()
	fn()
	took := time.Since(start)
	t.Logf("%s: %v", what, took)
	if took > limit {
		t.Fatalf("%s took %v, more than %v", what, took, limit)
	}
}

// quick runs fn three times and fails when even the fastest run took longer than limit.
func quick(t *testing.T, what string, limit time.Duration, fn func()) {
	t.Helper()
	best := time.Duration(1 << 62)
	for range 3 {
		start := time.Now()
		fn()
		best = min(best, time.Since(start))
	}
	t.Logf("%s: %v", what, best)
	if best > limit {
		t.Fatalf("%s took %v, more than %v", what, best, limit)
	}
}
