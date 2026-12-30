package database

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"kam/internal/core/items"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMoveItemToProject(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_MOVE_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_MOVE_DATABASE_URL to an empty test database")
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
			t.Fatalf("%s: %v", sql, err)
		}
	}
	text := func(sql string, args ...any) string {
		t.Helper()
		var value string
		if err := db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return value
	}
	mover, watcher := uuid.New(), uuid.New()
	exec(`WITH x(id,email,name) AS (VALUES ($1::uuid,'mover@example.test','Mover'),($2::uuid,'watcher@example.test','Watcher')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`, mover, watcher)
	// Several statements go without parameters, so the two people are written in.
	exec(strings.NewReplacer("$1", "'"+mover.String()+"'", "$2", "'"+watcher.String()+"'").Replace(`
INSERT INTO projects(key,name) VALUES ('MVA','From'),('MVB','To'),('MVC','Read only');
INSERT INTO project_members(project_id,person_id,role) SELECT p.id,$1::uuid,CASE p.key WHEN 'MVC' THEN 'viewer' ELSE 'member' END FROM projects p WHERE p.key LIKE 'MV_';
INSERT INTO project_members(project_id,person_id,role) SELECT id,$2::uuid,'member' FROM projects WHERE key='MVA';
INSERT INTO project_states(project_id,name,state_group,position) SELECT p.id,s.name,s.grp,s.pos FROM projects p
 JOIN (VALUES ('MVA','Todo','unstarted',0),('MVA','Doing','started',1),('MVA','Review','started',2),
  ('MVB','Backlog','backlog',0),('MVB','Todo','unstarted',1),('MVB','In progress','started',2),('MVC','Todo','unstarted',0)) s(k,name,grp,pos) ON s.k=p.key;
INSERT INTO labels(project_id,name,color) SELECT p.id,l.name,'#000' FROM projects p JOIN (VALUES ('MVA','bug'),('MVA','ui'),('MVB','Bug')) l(k,name) ON l.k=p.key;
INSERT INTO project_fields(project_id,name,kind) SELECT p.id,f.name,f.kind FROM projects p
 JOIN (VALUES ('MVA','Size','number'),('MVA','Area','choice'),('MVB','size','number'),('MVB','Area','choice')) f(k,name,kind) ON f.k=p.key;
INSERT INTO project_field_options(field_id,name) SELECT f.id,o.name FROM project_fields f JOIN projects p ON p.id=f.project_id
 JOIN (VALUES ('MVA','X'),('MVA','Y'),('MVB','x')) o(k,name) ON o.k=p.key WHERE f.name='Area';
INSERT INTO cycles(project_id,name,starts_on,ends_on) SELECT id,'Sprint',current_date,current_date+7 FROM projects WHERE key='MVA';
INSERT INTO modules(project_id,name) SELECT id,'Core' FROM projects WHERE key='MVB';
INSERT INTO project_counters(project_id,last_number) SELECT id,CASE key WHEN 'MVA' THEN 6 ELSE 1 END FROM projects WHERE key IN ('MVA','MVB');
INSERT INTO work_items(project_id,number,title,state_id,created_by,rank)
 SELECT p.id,i.n,i.title,s.id,$1::uuid,i.n FROM projects p JOIN (VALUES ('MVA',1,'Parent','Review'),('MVA',2,'Child','Doing'),('MVA',3,'Blocker','Todo'),
  ('MVA',4,'Second child','Todo'),('MVA',5,'Alone','Todo'),('MVA',6,'Its child','Todo'),('MVB',1,'Already there','Todo')) i(k,n,title,st) ON i.k=p.key
 JOIN project_states s ON s.project_id=p.id AND s.name=i.st;
INSERT INTO item_relations(project_id,source_id,target_id,kind,target_project_id)
 SELECT c.project_id,c.id,t.id,r.kind,t.project_id FROM (VALUES ('Child','Parent','parent'),('Second child','Parent','parent'),('Blocker','Parent','blocks'),
  ('Its child','Alone','parent'),('Blocker','Alone','blocks')) r(c,t,kind) JOIN work_items c ON c.title=r.c JOIN work_items t ON t.title=r.t;
INSERT INTO item_labels(project_id,item_id,label_id) SELECT w.project_id,w.id,l.id FROM work_items w JOIN labels l ON l.project_id=w.project_id WHERE w.title='Parent';
UPDATE work_items SET cycle_id=(SELECT id FROM cycles WHERE name='Sprint'),priority='high' WHERE title='Parent';
INSERT INTO item_field_values(project_id,item_id,field_id,value) SELECT w.project_id,w.id,f.id,
 CASE f.kind WHEN 'number' THEN ARRAY['3'] ELSE ARRAY[(SELECT o.id::text FROM project_field_options o WHERE o.field_id=f.id AND o.name='X')] END
 FROM work_items w JOIN project_fields f ON f.project_id=w.project_id WHERE w.title='Parent';
INSERT INTO item_assignees(item_id,person_id) SELECT id,$2::uuid FROM work_items WHERE title='Parent';
INSERT INTO item_watchers(item_id,person_id,watching) SELECT id,$2::uuid,true FROM work_items WHERE title='Parent';`))
	id := func(title string) uuid.UUID {
		return uuid.MustParse(text("SELECT id::text FROM work_items WHERE title=$1", title))
	}
	parent := id("Parent")
	move := func(m items.MoveToProject) (moved items.Moved, err error) {
		err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			moved, err = items.MoveItemToProject(ctx, tx, m)
			return err
		})
		return moved, err
	}

	// What the dialog offers: the status of the same group, the label of the same name, and what does not carry over.
	choices, err := items.MoveChoices(ctx, db, items.MoveChoicesParams{Key: "MVA", ItemID: parent, Actor: mover, Target: "MVB"})
	if err != nil {
		t.Fatal(err)
	}
	picked := map[string][]string{}
	var state uuid.UUID
	var labels []uuid.UUID
	for _, row := range choices {
		if row.Picked || row.Kind == "dropped" || row.Kind == "unwatched" || row.Kind == "children" {
			picked[row.Kind] = append(picked[row.Kind], row.Name)
		}
		if row.Picked && row.Kind == "state" {
			state = row.ID
		}
		if row.Picked && row.Kind == "label" {
			labels = append(labels, row.ID)
		}
	}
	want := map[string][]string{"state": {"In progress"}, "label": {"Bug"}, "person": nil, "children": {"2"},
		"dropped": {`Cycle "Sprint"`, `Label "ui"`}, "unwatched": {"Watcher"}}
	for kind, names := range want {
		if !slices.Equal(picked[kind], names) {
			t.Fatalf("%s: want %v, got %v", kind, names, picked[kind])
		}
	}

	// Rights: the target must let the person change work, and the status must be the target's.
	if _, err := move(items.MoveToProject{Key: "MVA", ItemID: parent, Actor: mover, Target: "MVC", StateID: state}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a project the person only reads: %v", err)
	}
	if _, err := move(items.MoveToProject{Key: "MVA", ItemID: parent, Actor: watcher, Target: "MVB", StateID: state}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("someone outside the target: %v", err)
	}
	var refused items.MoveRefused
	other := uuid.MustParse(text("SELECT id::text FROM project_states WHERE name='Doing'"))
	if _, err := move(items.MoveToProject{Key: "MVA", ItemID: parent, Actor: mover, Target: "MVB", StateID: other}); !errors.As(err, &refused) {
		t.Fatalf("a status of the old project: %v", err)
	}

	moved, err := move(items.MoveToProject{Key: "MVA", ItemID: parent, Actor: mover, Target: "MVB", StateID: state, LabelIDs: labels,
		AssigneeIDs: []uuid.UUID{mover, watcher}, ModuleID: pgtype.UUID{Bytes: uuid.MustParse(text("SELECT id::text FROM modules WHERE name='Core'")), Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Key() != "MVB-2" || !slices.Equal(moved.SubItems, []string{"MVB-3", "MVB-4"}) || !slices.Equal(moved.Unwatched, []string{"Watcher"}) {
		t.Fatalf("moved: %+v", moved)
	}
	for _, check := range []struct{ sql, want string }{
		{"SELECT p.key||'-'||w.number||' '||s.name||' '||w.priority||' '||coalesce(m.name,'')||' '||(w.cycle_id IS NULL) FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.id=w.state_id LEFT JOIN modules m ON m.id=w.module_id WHERE w.title='Parent'", "MVB-2 In progress high Core true"},
		{"SELECT p.key||'-'||w.number||' '||s.name FROM work_items w JOIN projects p ON p.id=w.project_id JOIN project_states s ON s.id=w.state_id WHERE w.title='Child'", "MVB-3 In progress"},
		{"SELECT p.key||'-'||w.number FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.title='Blocker'", "MVA-3"},
		{"SELECT last_number::text FROM project_counters c JOIN projects p ON p.id=c.project_id WHERE p.key='MVB'", "4"},
		{"SELECT w.title FROM work_items w WHERE w.id=item_by_key('MVA',1)", "Parent"},
		{"SELECT w.title FROM work_items w WHERE w.id=item_by_key('MVA',4)", "Second child"},
		{"SELECT old_value||' '||new_value FROM item_activities WHERE field='moved' AND item_id=$1", "MVA-1 MVB-2"},
		{"SELECT string_agg(l.name,',') FROM item_labels x JOIN labels l ON l.id=x.label_id AND l.project_id=x.project_id WHERE x.item_id=$1", "Bug"},
		{"SELECT string_agg(f.name||'='||CASE f.kind WHEN 'choice' THEN (SELECT o.name FROM project_field_options o WHERE o.id::text=v.value[1]) ELSE v.value[1] END,',' ORDER BY f.name) FROM item_field_values v JOIN project_fields f ON f.id=v.field_id AND f.project_id=v.project_id WHERE v.item_id=$1", "Area=x,size=3"},
		{"SELECT string_agg(u.name,',') FROM item_assignees a JOIN people u ON u.id=a.person_id WHERE a.item_id=$1", "Mover"},
		{"SELECT count(*)::text FROM item_watchers WHERE item_id=$1", "0"},
		{"SELECT string_agg(s.title||'>'||r.kind||'>'||t.title,',' ORDER BY s.title) FROM item_relations r JOIN work_items s ON s.id=r.source_id AND s.project_id=r.project_id JOIN work_items t ON t.id=r.target_id AND t.project_id=r.target_project_id WHERE r.target_id=$1", "Blocker>blocks>Parent,Child>parent>Parent,Second child>parent>Parent"},
	} {
		args := []any{}
		if strings.Contains(check.sql, "$1") {
			args = append(args, parent)
		}
		if got := text(check.sql, args...); got != check.want {
			t.Fatalf("%s: want %q, got %q", check.sql, check.want, got)
		}
	}

	// Skip relations and leave the sub-items: they stay where they are without the parent, and the links go.
	alone := id("Alone")
	choices, err = items.MoveChoices(ctx, db, items.MoveChoicesParams{Key: "MVA", ItemID: alone, Actor: mover, Target: "MVB"})
	if err != nil {
		t.Fatal(err)
	}
	todo := choices[slices.IndexFunc(choices, func(row items.MoveChoicesRow) bool { return row.Kind == "state" && row.Picked })]
	moved, err = move(items.MoveToProject{Key: "MVA", ItemID: alone, Actor: mover, Target: "MVB", StateID: todo.ID, SkipRelations: true, LeaveSubItems: true})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Key() != "MVB-5" || len(moved.SubItems) != 0 || todo.Name != "Todo" {
		t.Fatalf("moved alone: %+v, status %s", moved, todo.Name)
	}
	if got := text("SELECT p.key||'-'||w.number||' '||(SELECT count(*) FROM item_relations r WHERE w.id IN (r.source_id,r.target_id)) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE w.title='Its child'"); got != "MVA-6 0" {
		t.Fatalf("the sub-item that stays: %s", got)
	}
	if got := text("SELECT count(*)::text FROM item_relations r WHERE $1 IN (r.source_id,r.target_id)", alone); got != "0" {
		t.Fatalf("relations of the moved item: %s", got)
	}
	// Moving back gives a new number again, and every old key still leads to it.
	moved, err = move(items.MoveToProject{Key: "MVB", ItemID: alone, Actor: mover, Target: "MVA", StateID: uuid.MustParse(text("SELECT id::text FROM project_states WHERE name='Todo' AND project_id=(SELECT id FROM projects WHERE key='MVA')"))})
	if err != nil || moved.Key() != "MVA-7" {
		t.Fatalf("moved back: %+v %v", moved, err)
	}
	if got := text("SELECT (item_by_key('MVA',5)=item_by_key('MVB',5) AND item_by_key('MVB',5)=item_by_key('MVA',7))::text"); got != "true" {
		t.Fatalf("old keys: %s", got)
	}

	// A sub-item that moves without its parent loses it, and the dialog says so. The parent keeps its other sub-items.
	second := id("Second child")
	choices, err = items.MoveChoices(ctx, db, items.MoveChoicesParams{Key: "MVB", ItemID: second, Actor: mover, Target: "MVA"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(choices, func(row items.MoveChoicesRow) bool { return row.Kind == "dropped" && row.Name == "Parent MVB-2" }) ||
		!slices.ContainsFunc(choices, func(row items.MoveChoicesRow) bool { return row.Kind == "relations" && row.Name == "0" }) {
		t.Fatalf("the dialog does not say that the parent goes: %+v", choices)
	}
	home := uuid.MustParse(text("SELECT id::text FROM project_states WHERE name='Todo' AND project_id=(SELECT id FROM projects WHERE key='MVA')"))
	if _, err = move(items.MoveToProject{Key: "MVB", ItemID: second, Actor: mover, Target: "MVA", StateID: home}); err != nil {
		t.Fatal(err)
	}
	parents := "SELECT coalesce(string_agg(s.title||'>'||t.title,',' ORDER BY s.title),'none') FROM item_relations r JOIN work_items s ON s.id=r.source_id JOIN work_items t ON t.id=r.target_id WHERE r.kind='parent'"
	if got := text(parents); got != "Child>Parent" {
		t.Fatalf("parents after a sub-item moved: %s", got)
	}

	// Older work can have a parent in another project. It keeps that one when it moves there.
	if _, err := db.Exec(ctx, "INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT project_id,id,$2::uuid,'parent' FROM work_items WHERE id=$1::uuid", second, parent); err != nil {
		t.Fatal(err)
	}
	choices, err = items.MoveChoices(ctx, db, items.MoveChoicesParams{Key: "MVA", ItemID: second, Actor: mover, Target: "MVB"})
	if err != nil || slices.ContainsFunc(choices, func(row items.MoveChoicesRow) bool {
		return row.Kind == "dropped" && strings.HasPrefix(row.Name, "Parent")
	}) {
		t.Fatalf("the parent there stays: %+v %v", choices, err)
	}
	if _, err = move(items.MoveToProject{Key: "MVA", ItemID: second, Actor: mover, Target: "MVB", StateID: state}); err != nil {
		t.Fatal(err)
	}
	if got := text(parents); got != "Child>Parent,Second child>Parent" {
		t.Fatalf("parents after it moved to its parent: %s", got)
	}
}
