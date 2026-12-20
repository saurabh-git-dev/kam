package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A project with 20,000 items opens with its open and recent work only, in a sensible time (ATL-223).
func TestBoardLoading(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_BOARD_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_BOARD_DATABASE_URL to an empty test database")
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
	people := map[string]uuid.UUID{}
	for _, name := range []string{"owner", "outsider"} {
		people[name] = uuid.New()
		if _, err := db.Exec(ctx, "WITH x(id,email,name) AS (VALUES ($1::uuid,$2,$3)), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,'member' FROM x", people[name], name+"@example.test", name); err != nil {
			t.Fatal(err)
		}
		if err := startTestSession(ctx, q, name, people[name]); err != nil {
			t.Fatal(err)
		}
	}
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "BIG", Name: "Years of work", CreatorID: people["owner"]})
	if err != nil {
		t.Fatal(err)
	}
	state := func(group string) string {
		var id string
		if err := db.QueryRow(ctx, "SELECT id::text FROM project_states WHERE project_id=$1 AND state_group=$2 ORDER BY position LIMIT 1", project.ID, group).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	open, done, cancelled := state("unstarted"), state("completed"), state("cancelled")
	// 2,000 open, 600 done this week, 16,900 done long ago, 400 cancelled long ago and 100 archived: 20,000.
	seed := strings.NewReplacer("$1", "'"+project.ID.String()+"'", "$2", "'"+open+"'", "$3", "'"+done+"'", "$4", "'"+cancelled+"'", "$5", "'"+people["owner"].String()+"'")
	if _, err := db.Exec(ctx, seed.Replace(`
INSERT INTO work_items(project_id,number,title,state_id,created_by,rank,completed_at,closed_at,archived_at,start_date,due_date)
SELECT $1,n,'Item '||n,
 (CASE WHEN n<=2000 OR n>19900 THEN $2 WHEN n<=19500 THEN $3 ELSE $4 END)::uuid,$5,-n,
 CASE WHEN n>2000 AND n<=19500 THEN now()-make_interval(days=>CASE WHEN n<=2600 THEN 3 ELSE 30+n/10 END) END,
 CASE WHEN n>2000 AND n<=19900 THEN now()-make_interval(days=>CASE WHEN n<=2600 THEN 3 ELSE 30+n/10 END) END,
 CASE WHEN n>19900 THEN now() END,
 CASE WHEN n%10=0 THEN current_date-(n/10) END,CASE WHEN n%10=0 THEN current_date-(n/10)+2 END
FROM generate_series(1,20000) n;
INSERT INTO item_assignees(item_id,person_id) SELECT id,$5 FROM work_items WHERE project_id=$1 AND number%3=0;
WITH n AS (SELECT nextval(pg_get_serial_sequence('item_activity','id')) AS id,w.id AS item_id FROM work_items w WHERE project_id=$1 AND number%7=0),
 c AS (INSERT INTO item_comments(id,item_id,author,body) SELECT id,item_id,$5,'Note' FROM n)
INSERT INTO item_activity(id,item_id,actor,field,new_value,comment_id) OVERRIDING SYSTEM VALUE SELECT id,item_id,$5,'comment','Note',id FROM n;
-- An open item whose parent was finished long ago.
INSERT INTO work_item_relations(project_id,source_id,target_id,kind)
 SELECT $1,c.id,p.id,'parent' FROM work_items c,work_items p WHERE c.project_id=$1 AND p.project_id=$1 AND c.number=1 AND p.number=5000;
ANALYZE work_items; ANALYZE item_assignees; ANALYZE item_activity; ANALYZE work_item_relations;`)); err != nil {
		t.Fatal(err)
	}

	handler := core.Handler(app.App{DB: db, Origin: "https://kam.example.test"})
	call := func(want int, name, path string) string {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/BIG"+path, nil)
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: name})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", name, path, res.Code, want, res.Body)
		}
		return res.Body.String()
	}
	type item struct {
		Number     int
		StateID    string
		ArchivedAt *string
		ParentID   *string
		Context    bool
	}
	type board struct {
		Items   []item
		Related []item
		Older   map[string]int
	}
	load := func(path string) board {
		t.Helper()
		var got board
		if err := json.Unmarshal([]byte(call(200, "owner", path)), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	count := func(rows []item, state string) int {
		n := 0
		for _, row := range rows {
			if row.StateID == state {
				n++
			}
		}
		return n
	}

	call(200, "owner", "/board")
	took := time.Duration(1 << 62)
	var first board
	for range 3 {
		start := time.Now()
		first = load("/board")
		took = min(took, time.Since(start))
	}
	t.Logf("board of 20,000 items answered in %v", took)
	if took > 1500*time.Millisecond {
		t.Fatalf("the board took %v", took)
	}
	if len(first.Items) != 2600 || count(first.Items, open) != 2000 || count(first.Items, done) != 600 {
		t.Fatalf("expected open work and work done this week, got %d items (%d open, %d done)", len(first.Items), count(first.Items, open), count(first.Items, done))
	}
	for _, row := range first.Items {
		if row.ArchivedAt != nil || row.Context {
			t.Fatalf("archived or context item on the board: %+v", row)
		}
	}
	if first.Older[done] != 16900 || first.Older[cancelled] != 400 || first.Older[open] != 0 {
		t.Fatalf("older counts: %+v", first.Older)
	}
	// The parent of item 1 is not on the board, but its card still knows it.
	if len(first.Related) != 1 || first.Related[0].Number != 5000 || !first.Related[0].Context {
		t.Fatalf("expected the finished parent as context: %+v", first.Related)
	}

	// Older work a page at a time, newest first.
	more := load("/board?older=" + done + ":50")
	if count(more.Items, done) != 650 || more.Older[done] != 16850 {
		t.Fatalf("one page of older work: %d done, %d left", count(more.Items, done), more.Older[done])
	}
	if !slices.ContainsFunc(more.Items, func(row item) bool { return row.Number == 2601 }) {
		t.Fatal("the newest older item comes first")
	}
	call(400, "owner", "/board?older=nonsense")

	// Filters and the search run on the server and find older work too.
	found := load("/board?search=item+19000")
	if len(found.Items) != 0 || found.Older[done] != 1 {
		t.Fatalf("search should count the old match: %+v", found)
	}
	if found = load("/board?search=item+19000&older=" + done + ":50"); len(found.Items) != 1 || found.Items[0].Number != 19000 {
		t.Fatalf("search should load the old match: %+v", found.Items)
	}
	mine := load("/board?mine=1")
	for _, row := range mine.Items {
		if row.Number%3 != 0 {
			t.Fatalf("assigned to me shows %d", row.Number)
		}
	}
	if mine.Older[done] == 0 || mine.Older[done] >= 16900 {
		t.Fatalf("filtered older count: %d", mine.Older[done])
	}

	// Calendar and Timeline fetch the dated work in a range, of any age.
	// The range is counted from the database's date, as the seed's dates are: near midnight the local date can differ.
	var from, to string
	if err := db.QueryRow(ctx, "SELECT (current_date-1500)::text, (current_date-1400)::text").Scan(&from, &to); err != nil {
		t.Fatal(err)
	}
	ranged := load("/board?from=" + from + "&to=" + to)
	for _, row := range ranged.Items {
		if row.Number%10 == 0 && (row.Number < 14000 || row.Number > 15030) {
			t.Fatalf("dated item %d is outside the range", row.Number)
		}
	}
	if !slices.ContainsFunc(ranged.Items, func(row item) bool { return row.Number == 14500 }) || len(ranged.Older) != 0 {
		t.Fatalf("expected item 14500 in the range: %d items", len(ranged.Items))
	}
	call(400, "owner", "/board?from="+to+"&to="+from)

	// An item opened by its key comes along, whatever its age, archived too.
	if got := load("/board?item=big-19950"); !slices.ContainsFunc(got.Items, func(row item) bool { return row.Number == 19950 }) {
		t.Fatal("an archived item opened by key is missing")
	}
	if got := load("/board?item=OTHER-19950"); slices.ContainsFunc(got.Items, func(row item) bool { return row.Number == 19950 }) {
		t.Fatal("a key of another project must not match")
	}

	// Moving work closes and reopens it.
	var id string
	if err := db.QueryRow(ctx, "SELECT id::text FROM work_items WHERE project_id=$1 AND number=10", project.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	closedAt := func() *time.Time {
		var at *time.Time
		if err := db.QueryRow(ctx, "SELECT closed_at FROM work_items WHERE id=$1", id).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	for _, step := range []struct {
		state  string
		closed bool
	}{{done, true}, {cancelled, true}, {open, false}} {
		if _, err := db.Exec(ctx, "UPDATE work_items SET state_id=$2 WHERE id=$1", id, step.state); err != nil {
			t.Fatal(err)
		}
		if (closedAt() != nil) != step.closed {
			t.Fatalf("closed_at after moving to %s: %v", step.state, closedAt())
		}
	}

	// Settings count every item, archived too, and list a status's items for a manager only.
	if body := call(200, "owner", "/board?usage=1"); !strings.Contains(body, `"`+open+`":2100`) {
		t.Fatal("usage should count archived items of a status")
	}
	var listed struct{ ItemIDs []string }
	if err := json.Unmarshal([]byte(call(200, "owner", "/states/"+cancelled+"/items")), &listed); err != nil || len(listed.ItemIDs) != 400 {
		t.Fatalf("items of a status: %d %v", len(listed.ItemIDs), err)
	}

	// Who is not in the project sees nothing of it.
	call(404, "outsider", "/board")
	call(404, "outsider", "/board?older="+done+":50&item=BIG-1")
	if body := call(200, "outsider", "/states/"+cancelled+"/items"); strings.Count(body, "-") > 0 {
		t.Fatalf("an outsider got items of a status: %s", body)
	}
}
