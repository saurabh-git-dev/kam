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
	x.exec("INSERT INTO item_activities(item_id,actor,field,new_value,comment_id) VALUES($1,$2,'comment edited','',$3)", x.id, x.author, root)
	x.has(x.use(x.who, "list_activities", `{"key":"READ-1"}`, false), fmt.Sprintf("edited comment %d\n", root))
	x.exec("DELETE FROM item_activities WHERE item_id=$1 AND comment_id IS NOT NULL", x.id)
	x.exec("DELETE FROM item_comments WHERE item_id=$1", x.id)
}

// newest is what get_item says of an item's comments and changes, and that it leaves the rest to the other tools.
func (x longItem) newest() {
	x.t.Helper()
	read := func() string { return x.use(x.who, "get_item", `{"key":"READ-1"}`, false) }
	got := read()
	x.has(got, "\nNo comments.\n")
	x.hasNot(got, "Comments", "change")
	for i := range 10 {
		x.comment(fmt.Sprintf("note %02d.", i), 0)
	}
	x.exec("INSERT INTO item_activities(item_id,actor,field,old_value,new_value) VALUES ($1,$2,'title','Short talk','Long talk')", x.id, x.author)
	got = read()
	x.has(got, "Comments, oldest first:", "note 00.", "note 09.", "\n1 change: list_activities reads it\n")
	x.hasNot(got, "Newest", "Short talk", "No comments")
	last := x.comment("note 10.", 0)
	reply := x.comment("note 11.", last)
	// Every kind of change counts, also one that has no words of its own.
	x.exec("INSERT INTO item_activities(item_id,actor,field,old_value,new_value) VALUES ($1,$2,'description','a','b'),($1,$2,'estimate','1','2')", x.id, x.author)
	got = read()
	x.has(got, "Newest 10 of 12, oldest first: list_comments reads the rest, and with oldest_first how it started", "\n3 changes: list_activities reads them\n", "note 02.", "note 11.")
	x.hasNot(got, "note 01.", "Short talk", fmt.Sprintf("Comment %d, reply", last))
	// A reply is one of the ten, and says which comment it answers.
	x.has(got, fmt.Sprintf("Comment %d, reply to comment %d, ", reply, last))
	if strings.Index(got, "note 02.") > strings.Index(got, "note 11.") {
		x.t.Error("the newest comments are not oldest first")
	}
	x.exec("DELETE FROM item_activities WHERE item_id=$1", x.id)
	x.exec("DELETE FROM item_comments WHERE item_id=$1", x.id)
}

// threads reads the comments in pages of 10 threads, each with all its replies.
func (x longItem) threads() {
	x.t.Helper()
	var second int64
	for i := range 11 {
		id := x.comment(fmt.Sprintf("thread %02d.", i), 0)
		if i == 1 {
			second = id
		}
	}
	x.comment("a late reply", second)
	got := x.use(x.who, "list_comments", `{"key":"READ-1"}`, false)
	x.has(got, "thread 01.", "a late reply", "thread 10.", fmt.Sprintf("[Earlier threads: call again with before %d]", second))
	x.hasNot(got, "thread 00.")
	got = x.use(x.who, "list_comments", fmt.Sprintf(`{"key":"READ-1","before":%d}`, second), false)
	x.has(got, "thread 00.")
	x.hasNot(got, "thread 01.", "a late reply", "Earlier threads")

	// The first comment is one call away, however long the discussion is.
	for i := 11; i < 160; i++ {
		x.comment(fmt.Sprintf("thread %02d.", i), 0)
	}
	got = x.use(x.who, "list_comments", `{"key":"READ-1","oldest_first":true}`, false)
	x.has(got, "thread 00.", "thread 09.")
	x.hasNot(got, "thread 10.", "Earlier threads")
	if strings.Index(got, "a late reply") > strings.Index(got, "thread 02.") {
		x.t.Error("a late reply is not under its comment")
	}
	pages := 1
	for ; strings.Contains(got, "[Later threads"); pages++ {
		_, after, _ := strings.Cut(got, "oldest_first and after ")
		after, _, _ = strings.Cut(after, "]")
		got = x.use(x.who, "list_comments", `{"key":"READ-1","oldest_first":true,"after":`+after+`}`, false)
	}
	x.has(got, "thread 150.", "thread 159.")
	x.hasNot(got, "thread 149.")
	if pages != 16 {
		x.t.Errorf("want 16 pages, got %d", pages)
	}
	x.use(x.who, "list_comments", `{"key":"READ-1","after":1}`, true)
	x.use(x.who, "list_comments", `{"key":"READ-1","oldest_first":true,"before":1}`, true)
	stranger := x.who
	stranger.Person = uuid.New()
	x.use(stranger, "list_comments", `{"key":"READ-1","oldest_first":true}`, true)
	x.exec("DELETE FROM item_activities WHERE item_id=$1", x.id)
	x.exec("DELETE FROM item_comments WHERE item_id=$1", x.id)
}

// summaryStub answers as the model does, and keeps what it was asked. Answer gives the status and the text for a prompt.
type summaryStub struct {
	call   func(as, method, path, body string, want int) string
	asked  func() []string
	answer func(func(prompt string) (int, string))
}

const partNotes = `{"decided":[{"text":"Use the old queue","who":"Casey","date":"2026-12-01"}],"open":[],"promised":[]}`

// summaries reads every comment: in one call when they fit, and in parts when they do not.
func (x longItem) summaries(stub summaryStub, secret uuid.UUID) {
	x.t.Helper()
	path := "/projects/READ/items/" + x.id.String() + "/summary"
	final := `{"now":"all read","decided":[],"blocking":[],"next":[]}`
	ok := func(prompt string) (int, string) {
		if strings.Contains(prompt, "Take notes for a colleague") {
			return 200, partNotes
		}
		return 200, final
	}
	write := func(want int) (answer string, prompts []string) {
		before := len(stub.asked())
		answer = stub.call("member", "POST", path, `{"again":true}`, want)
		return answer, stub.asked()[before:]
	}
	stub.answer(ok)
	// The summary models' window sets how much one call reads: 84,000 tokens is 180,000 characters, in parts of 60,000.
	var windows string
	if err := x.db.QueryRow(x.t.Context(), "SELECT coalesce(json_agg(json_build_object('id',id,'w',context_window)),'[]')::text FROM ai_models WHERE id IN (SELECT model_id FROM pilot_task_models WHERE task='general' AND rank=1)").Scan(&windows); err != nil {
		x.t.Fatal(err)
	}
	x.exec("UPDATE ai_models SET context_window=84000 WHERE id IN (SELECT model_id FROM pilot_task_models WHERE task='general' AND rank=1)")
	defer x.exec("UPDATE ai_models m SET context_window=(j->>'w')::int FROM json_array_elements($1::json) j WHERE m.id=(j->>'id')::uuid", windows)
	x.exec("UPDATE work_items SET description=$2 WHERE id=$1", x.id, strings.Repeat("d", 9000)+" description end")
	x.exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT project_id,id,$2,'blocks' FROM work_items WHERE id=$1", secret, x.id)
	root := x.comment("first of all "+strings.Repeat("a", 5000)+" first end", 0)
	for i := range 60 {
		x.comment(fmt.Sprintf("talk %02d.", i), 0)
	}
	reply := x.comment("late reply", root)
	got, prompts := write(200)
	x.has(got, "all read", `"changed":false`)
	x.hasNot(got, "since")
	if len(prompts) != 1 {
		x.t.Fatalf("want one call, got %d", len(prompts))
	}
	x.has(prompts[0], "description end", "first end", "Reply, ", "talk 00.", "talk 59.")
	x.hasNot(prompts[0], "Shortened", "SEC-1", "Confidential")
	if strings.Index(prompts[0], "late reply") > strings.Index(prompts[0], "talk 00.") {
		x.t.Error("the reply is not under its comment")
	}
	// An edit of an old comment, behind the first 2,000 characters, makes the summary out of date.
	x.exec("UPDATE item_comments SET body=body||' more' WHERE id=$1", root)
	x.has(stub.call("member", "GET", path, "", 200), "all read", `"changed":true`)
	// A deleted comment is not read.
	x.exec("UPDATE item_comments SET deleted_at=now(),deleted_by=$2 WHERE id=$1", reply, x.author)
	x.exec("DELETE FROM item_activities WHERE comment_id=$1", reply)
	_, prompts = write(200)
	x.hasNot(prompts[0], "late reply")

	// Refused as too long, it is read in parts. Here everything is one part, so there is nothing to divide.
	refuse := func(string) (int, string) {
		return 400, `{"type":"error","error":{"type":"invalid_request_error","message":"prompt is too long"}}`
	}
	stub.answer(refuse)
	got, prompts = write(502)
	x.has(got, "too long for the AI")
	if len(prompts) != 1 {
		x.t.Errorf("want no second try, got %d calls", len(prompts))
	}
	for i := range 10 {
		x.comment(fmt.Sprintf("large %02d. ", i)+strings.Repeat("b", 9000), 0)
	}
	stub.answer(func(prompt string) (int, string) {
		if strings.Contains(prompt, "large 00.") && strings.Contains(prompt, "large 09.") {
			return refuse(prompt)
		}
		return ok(prompt)
	})
	got, prompts = write(200)
	x.has(got, "all read")
	if len(prompts) != 3 {
		x.t.Fatalf("want a refusal, notes and the summary, got %d calls", len(prompts))
	}
	x.has(prompts[1], "Part 1 of 2", "talk 00.", "large 00.")
	x.has(prompts[2], "description end", "Decided, 2026-12-01, Casey: Use the old queue", "large 09.")
	x.hasNot(prompts[2], "talk 00.")

	// Over 180,000 characters it is read in parts at once, and a part that fails keeps the last summary.
	for i := range 15 {
		x.comment(fmt.Sprintf("huge %02d. ", i)+strings.Repeat("c", 9000), 0)
	}
	calls := 0
	stub.answer(func(prompt string) (int, string) {
		if calls++; calls == 2 {
			return 200, "not JSON"
		}
		return ok(prompt)
	})
	_, prompts = write(502)
	if len(prompts) != 2 {
		x.t.Errorf("want to stop at the part that failed, got %d calls", len(prompts))
	}
	x.has(stub.call("member", "GET", path, "", 200), "all read", `"changed":true`)
	stub.answer(ok)
	count := func() (rows int) {
		if err := x.db.QueryRow(x.t.Context(), "SELECT count(*) FROM pilot_requests WHERE kind='summary'").Scan(&rows); err != nil {
			x.t.Fatal(err)
		}
		return rows
	}
	used := count()
	got, prompts = write(200)
	x.has(got, "all read", `"changed":false`)
	x.hasNot(got, "since")
	if len(prompts) < 4 || count()-used != len(prompts) {
		x.t.Errorf("%d calls, %d counted", len(prompts), count()-used)
	}

	// Beyond ten parts the oldest threads are left out, and the summary says from when it starts.
	x.exec(addComments("SELECT $1::uuid AS item_id,$2::uuid AS author,'flood '||repeat('e',9000) AS body,now()+n*interval '1 day' AS at FROM generate_series(1,80) n"), x.id, x.author)
	got, prompts = write(200)
	x.has(got, `"since":"`)
	if len(prompts) != 10 {
		x.t.Errorf("want ten calls, got %d", len(prompts))
	}
	x.has(prompts[9], "are left out")
	x.has(stub.call("member", "GET", path, "", 200), `"since":"`, `"changed":false`)
}
