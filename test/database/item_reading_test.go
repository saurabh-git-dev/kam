package database

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"kam/internal/core/pilot/assistant"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// longItem is an item of a project READ, which reader can read, for what the tools and the summaries read of it.
type longItem struct {
	t      *testing.T
	db     *pgxpool.Pool
	id     uuid.UUID
	author uuid.UUID
	tools  assistant.Tools
	who    assistant.Caller
}

func newLongItem(t *testing.T, db *pgxpool.Pool, tools assistant.Tools, project, author, reader uuid.UUID) longItem {
	t.Helper()
	x := longItem{t: t, db: db, id: uuid.New(), author: author, tools: tools, who: assistant.Caller{Person: reader, Projects: []string{"READ"}}}
	x.exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", project, reader)
	x.exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Long talk',id,$3 FROM project_states WHERE project_id=$2 AND state_group='started' ORDER BY position LIMIT 1", x.id, project, author)
	return x
}

func (x longItem) exec(sql string, args ...any) {
	x.t.Helper()
	if _, err := x.db.Exec(x.t.Context(), sql, args...); err != nil {
		x.t.Fatal(err)
	}
}

// comment adds a comment, in the thread of another one unless that is 0.
func (x longItem) comment(body string, thread int64) (id int64) {
	x.t.Helper()
	if err := x.db.QueryRow(x.t.Context(), addComment, x.id, x.author, body).Scan(&id); err != nil {
		x.t.Fatal(err)
	}
	if thread != 0 {
		x.exec("UPDATE item_comments SET reply_to=$2,answers=$2 WHERE id=$1", id, thread)
	}
	return id
}

func (x longItem) use(who assistant.Caller, name, input string, failed bool) string {
	x.t.Helper()
	out, bad := x.tools.Run(x.t.Context(), who, name, json.RawMessage(input))
	if bad != failed {
		x.t.Fatalf("%s %s: %s", name, input, out)
	}
	return out
}

func (x longItem) has(text string, parts ...string) {
	x.t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			x.t.Errorf("missing %q in %.3000s", part, text)
		}
	}
}

func (x longItem) hasNot(text string, parts ...string) {
	x.t.Helper()
	for _, part := range parts {
		if strings.Contains(text, part) {
			x.t.Errorf("unexpected %q in %.3000s", part, text)
		}
	}
}

// oneComment reads a shortened comment in full, and nothing that the caller may not read.
func (x longItem) oneComment(otherItem int64) {
	x.t.Helper()
	long := strings.Repeat("a", 2500) + " the end"
	root := x.comment(long, 0)
	reply := x.comment("I agree", root)
	x.comment("password=hunter2hunter2", root)
	x.comment("Another thread", 0)
	ask := func(comment int64) string { return fmt.Sprintf(`{"key":"READ-1","comment":%d}`, comment) }
	marker := fmt.Sprintf("[Shortened: get_comment %d reads it all]", root)
	for _, tool := range []string{"get_item", "list_comments"} {
		got := x.use(x.who, tool, `{"key":"READ-1"}`, false)
		x.has(got, marker, "I agree")
		x.hasNot(got, "the end")
	}
	for _, id := range []int64{root, reply} {
		got := x.use(x.who, "get_comment", ask(id), false)
		x.has(got, "the end", "  Comment "+fmt.Sprint(reply), "I agree")
		x.hasNot(got, "Another thread", "Shortened", "hunter2")
	}
	// A thread that is too long as a whole still gives the asked comment in full.
	var last int64
	for range 5 {
		last = x.comment(strings.Repeat("b", 9900)+" tail", root)
	}
	got := x.use(x.who, "get_comment", ask(last), false)
	x.has(got, marker)
	if strings.Count(got, " tail") != 1 {
		x.t.Errorf("want only the asked comment in full, got %d", strings.Count(got, " tail"))
	}

	x.exec("UPDATE item_comments SET deleted_at=now(),deleted_by=$2 WHERE id=$1", reply, x.author)
	got = x.use(x.who, "get_comment", ask(reply), false)
	x.has(got, "was deleted")
	x.hasNot(got, "I agree")

	x.use(x.who, "get_comment", ask(otherItem), true)
	x.use(x.who, "get_comment", ask(999999999), true)
	hidden, shared := x.who, x.who
	hidden.Projects = []string{"TST"}
	x.use(hidden, "get_comment", ask(root), true)
	shared.Shared, shared.Hidden = true, []string{"READ"}
	x.use(shared, "get_comment", ask(root), true)
	// The database checks the access too, whatever the caller claims.
	stranger := x.who
	stranger.Person = uuid.New()
	x.use(stranger, "get_comment", ask(root), true)
	x.exec("DELETE FROM item_activities WHERE item_id=$1 AND comment_id IS NOT NULL", x.id)
	x.exec("DELETE FROM item_comments WHERE item_id=$1", x.id)
}
