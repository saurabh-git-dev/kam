package database

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	projectsq "kam/internal/core/projects/queries"

	"github.com/google/uuid"
	"kam/internal/core/pilot"
)

// relationTest has the projects LNK and FAR, where Jordan may edit, SEE, which Jordan may only read, and HID, which
// they can't open. Each has work items whose IDs rise with their number, LNK before FAR.
type relationTest struct {
	suggestionTest
	t    *testing.T
	chat string
}

func startRelations(t *testing.T, x suggestionTest) relationTest {
	for i, p := range []struct {
		key     string
		creator uuid.UUID
		items   int
	}{{"LNK", x.member, 5}, {"FAR", x.member, 1}, {"SEE", x.owner, 1}, {"HID", x.owner, 1}} {
		if _, err := newTestQueries(x.db).CreateProject(t.Context(), projectsq.CreateProjectParams{Key: p.key, Name: "Links " + p.key, CreatorID: p.creator}); err != nil {
			t.Fatal(err)
		}
		x.exec(`INSERT INTO work_items(id,project_id,number,title,description,state_id,created_by)
			SELECT ('00000000-0000-4000-8000-0000000'||$2::text||'000'||n::text)::uuid,p.id,n,p.key||' work '||n,'',(SELECT id FROM project_states WHERE project_id=p.id AND state_group='unstarted' ORDER BY position LIMIT 1),$3
			FROM projects p,generate_series(1,$4::int) n WHERE p.key=$1`, p.key, fmt.Sprint(i+1), p.creator, p.items)
		x.exec("INSERT INTO project_counters(project_id,last_number) SELECT id,$2 FROM projects WHERE key=$1 ON CONFLICT(project_id) DO UPDATE SET last_number=$2", p.key, p.items)
	}
	x.exec("INSERT INTO project_members(project_id,person_id,role) SELECT id,$1,'viewer' FROM projects WHERE key='SEE'", x.member)
	return relationTest{x, t, x.start("member", `{"projects":["LNK","FAR","SEE"]}`)}
}

func (x relationTest) text(sql string, args ...any) (out string) {
	x.t.Helper()
	if err := x.db.QueryRow(x.t.Context(), sql, args...).Scan(&out); err != nil {
		x.t.Fatal(sql, err)
	}
	return out
}

// links are the stored relations of an item, each with its ends.
func (x relationTest) links(key string) string {
	x.t.Helper()
	return x.text(`SELECT coalesce(string_agg(a.key||'-'||s.number||' '||r.kind||' '||b.key||'-'||g.number,', ' ORDER BY r.kind,b.key,g.number,s.number),'')
		FROM item_relations r JOIN work_items s ON s.id=r.source_id JOIN projects a ON a.id=s.project_id JOIN work_items g ON g.id=r.target_id JOIN projects b ON b.id=g.project_id
		WHERE $1 IN (a.key||'-'||s.number,b.key||'-'||g.number)`, key)
}

func (x relationTest) want(what, got, want string) {
	x.t.Helper()
	if got != want {
		x.t.Fatalf("%s: got %q, want %q", what, got, want)
	}
}

func (x relationTest) actions() (all []pilot.ShownAction) {
	x.t.Helper()
	if err := json.Unmarshal(listItems(x.call("member", "GET", x.chat+"/actions", "", 200)), &all); err != nil {
		x.t.Fatal(err)
	}
	return all
}

// suggest runs a tool of Pilot and gives the cards it made.
func (x relationTest) suggest(tool, input string) []pilot.ShownAction {
	x.t.Helper()
	before := len(x.actions())
	x.ask(x.chat, block{"tool", tool, input})
	made := x.actions()[before:]
	if len(made) == 0 {
		x.t.Fatalf("no suggestion was made: %s", x.sent(-1))
	}
	return made
}

func (x relationTest) refused(tool, input, says string) {
	x.t.Helper()
	before := len(x.actions())
	x.ask(x.chat, block{"tool", tool, input})
	x.check(x.sent(-1), true, says, `"is_error":true`)
	if len(x.actions()) != before {
		x.t.Fatalf("%s left a suggestion behind", input)
	}
}

const nothingWrong = `{"problems":{},"offers":{}}`

func (x relationTest) decide(action string, id uuid.UUID, says string) {
	x.t.Helper()
	got := x.call("member", "POST", x.chat+"/actions", `{"action":"`+action+`","ids":["`+id.String()+`"]}`, 200)
	if says == nothingWrong && got != says || !strings.Contains(got, says) {
		x.t.Fatalf("%s: got %s, want %s", action, got, says)
	}
}

func testRelations(t *testing.T, x relationTest) {
	add := func(kind, key string) string {
		return `{"changes":[{"key":"LNK-1","add_relations":[{"kind":"` + kind + `","key":"` + key + `"}]}]}`
	}
	for kind, stored := range map[string]string{"blocks": "LNK-1 blocks LNK-2", "blocked_by": "LNK-2 blocks LNK-1", "implements": "LNK-1 implements LNK-2",
		"implemented_by": "LNK-2 implements LNK-1", "related": "LNK-1 related LNK-2", "duplicate": "LNK-1 duplicate LNK-2"} {
		one := x.suggest("suggest_changes", add(kind, "lnk-2"))[0]
		if len(one.Fields) != 1 || one.Fields[0].Relation != kind || one.Fields[0].NewText != "LNK-2" || one.Kind != "update_item" {
			t.Fatalf("unexpected suggestion %+v", one)
		}
		x.want(kind+" before Apply", x.links("LNK-1"), "")
		x.decide("apply", one.ID, nothingWrong)
		x.want(kind, x.links("LNK-1"), stored)
		x.refused("suggest_changes", add(kind, "LNK-2"), "Nothing would change")
		x.decide("undo", one.ID, nothingWrong)
		x.want(kind+" undone", x.links("LNK-1"), "")
	}

	// Several on one card, also to another project, with one taken away.
	x.exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT a.project_id,b.id,a.id,'blocks' FROM work_items a JOIN work_items b ON b.project_id=a.project_id AND b.number=3 WHERE a.title='LNK work 1'")
	several := x.suggest("suggest_changes", `{"changes":[{"key":"LNK-1","priority":"high","add_relations":[{"kind":"blocked_by","key":"FAR-1"},{"kind":"related","key":"LNK-2"},{"kind":"related","key":"LNK-2"}],
		"remove_relations":[{"kind":"blocked_by","key":"LNK-3"}],"optional":["remove_relations"]}]}`)[0]
	if len(several.Fields) != 4 || !several.Fields[1].Optional || several.Fields[1].OldText != "LNK-3" || several.Fields[2].Optional {
		t.Fatalf("unexpected fields %+v", several.Fields)
	}
	x.decide("dismiss", several.ID, nothingWrong)
	several = x.suggest("suggest_changes", `{"changes":[{"key":"LNK-1","add_relations":[{"kind":"blocked_by","key":"FAR-1"},{"kind":"related","key":"LNK-2"}],"remove_relations":[{"kind":"blocked_by","key":"LNK-3"}]}]}`)[0]
	x.decide("apply", several.ID, nothingWrong)
	x.want("several", x.links("LNK-1"), "FAR-1 blocks LNK-1, LNK-1 related LNK-2")
	// What someone took away meanwhile is not in the way of the undo.
	x.exec("DELETE FROM item_relations WHERE kind='related'")
	x.decide("undo", several.ID, nothingWrong)
	x.want("several undone", x.links("LNK-1"), "LNK-3 blocks LNK-1")

	// A relation that is there by the time of Apply is not this card's to undo.
	late := x.suggest("suggest_changes", add("related", "LNK-2"))[0]
	x.exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT a.project_id,a.id,b.id,'related' FROM work_items a JOIN work_items b ON b.project_id=a.project_id AND b.number=2 WHERE a.title='LNK work 1'")
	x.decide("apply", late.ID, nothingWrong)
	x.decide("undo", late.ID, nothingWrong)
	x.want("someone else's", x.links("LNK-2"), "LNK-1 related LNK-2")
	x.exec("DELETE FROM item_relations")

	// Both ends need the right to change work, and what the person can't open is not there at all.
	x.refused("suggest_changes", add("related", "SEE-1"), "cannot be suggested in SEE")
	x.refused("suggest_changes", add("related", "HID-1"), "Not found")
	x.check(x.sent(-1), false, "HID work")
	x.refused("suggest_changes", add("related", "LNK-1"), "itself")
	x.refused("suggest_changes", add("friend", "LNK-2"), "kinds of relation")
	x.refused("suggest_changes", `{"changes":[{"key":"LNK-1","remove_relations":[{"kind":"blocks","key":"HID-1"}]}]}`, "no relation")
	testParent(t, x)
	far := x.suggest("suggest_changes", add("blocks", "FAR-1"))[0]
	x.exec("UPDATE project_members SET role='viewer' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='FAR')", x.member)
	x.decide("apply", far.ID, "The relation of LNK-1 with FAR-1 can't be changed.")
	x.want("without access", x.links("LNK-1"), "")
	x.exec("UPDATE project_members SET role='admin' WHERE person_id=$1 AND project_id=(SELECT id FROM projects WHERE key='FAR')", x.member)

	// Pilot acts by itself only where both projects let it.
	x.call("owner", "POST", "/projects/LNK/pilot", `{"mode":"act"}`, 204)
	x.ask(x.chat, block{"tool", "suggest_changes", strings.Replace(add("blocks", "FAR-1"), "{", `{"do":true,`, 1)})
	x.check(x.sent(-1), true, "FAR does not let you act")
	x.ask(x.chat, block{"tool", "suggest_changes", strings.Replace(add("blocks", "LNK-2"), "{", `{"do":true,`, 1)})
	x.check(x.sent(-1), true, "Done: LNK-1.")
	all := x.actions()
	x.want("done at once", x.links("LNK-1"), "LNK-1 blocks LNK-2")
	x.decide("undo", all[len(all)-1].ID, nothingWrong)
	x.want("undone", x.links("LNK-1"), "")
	x.call("owner", "POST", "/projects/LNK/pilot", `{"mode":"propose"}`, 204)
}

// testNewRelations links new work to existing work and to other new work of the same list.
func testNewRelations(t *testing.T, x relationTest) {
	x.exec("DELETE FROM item_relations")
	key := func(one uuid.UUID) string {
		t.Helper()
		all := x.actions()
		return all[slices.IndexFunc(all, func(a pilot.ShownAction) bool { return a.ID == one })].Item
	}
	list := `{"project":"LNK","items":[{"title":"Groundwork"},{"title":"Walls","relations":[{"kind":"blocked_by","key":"item 1"},{"kind":"related","key":"FAR-1"}]},
		{"title":"Roof","parent":"item 1","relations":[{"kind":"blocked_by","key":"item 2"},{"kind":"implements","key":"LNK-5"}]}]}`
	made := x.suggest("suggest_new_items", list)
	first, second, third := made[0], made[1], made[2]
	if first.Status != "open" || second.Status != "waiting" || !slices.Equal(second.Needs, []uuid.UUID{first.ID}) || !slices.Equal(third.Needs, []uuid.UUID{first.ID, second.ID}) {
		t.Fatalf("unexpected plan %+v", made)
	}
	x.decide("apply", first.ID, nothingWrong)
	x.decide("apply", third.ID, "waits for an earlier one")
	x.decide("apply", second.ID, nothingWrong)
	x.want("the second", x.links(key(second.ID)), key(first.ID)+" blocks "+key(second.ID)+", "+x.ordered(key(second.ID), "FAR-1"))
	x.decide("apply", third.ID, nothingWrong)
	x.want("the third", x.links(key(third.ID)), key(second.ID)+" blocks "+key(third.ID)+", "+key(third.ID)+" implements LNK-5, "+key(third.ID)+" parent "+key(first.ID))
	x.decide("undo", third.ID, nothingWrong)

	// Dismissing a step cancels every step that is linked to it.
	made = x.suggest("suggest_new_items", list)
	x.decide("dismiss", made[0].ID, nothingWrong)
	for _, one := range x.actions()[len(x.actions())-2:] {
		x.want("after the dismissal", one.Status, "cancelled")
	}

	for given, says := range map[string]string{`{"kind":"blocks","key":"item 2"}`: "not an earlier work item", `{"kind":"blocks","key":"item 1"}`: "not an earlier work item",
		`{"kind":"blocks","key":"SEE-1"}`: "cannot be suggested in SEE", `{"kind":"blocks","key":"HID-1"}`: "Not found", `{"kind":"friend","key":"LNK-1"}`: "kinds of relation"} {
		x.refused("suggest_new_items", `{"project":"LNK","items":[{"title":"No","relations":[`+given+`]}]}`, says)
	}
}

// ordered is how a relation without a direction is stored: the lower ID first.
func (x relationTest) ordered(one, other string) string {
	x.t.Helper()
	return x.text(`SELECT string_agg(p.key||'-'||w.number,' related ' ORDER BY w.id) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key||'-'||w.number IN ($1,$2)`, one, other)
}

// testDuplicateOf closes work as a duplicate: the link, the label and the status change together, and so does the undo.
func testDuplicateOf(t *testing.T, x relationTest) {
	x.exec("DELETE FROM item_relations")
	seen := func(number int) string {
		t.Helper()
		return x.text(`SELECT s.state_group||' '||coalesce((SELECT string_agg(l.name,',') FROM item_labels i JOIN labels l ON l.id=i.label_id WHERE i.item_id=w.id),'none')||' '||
			coalesce((SELECT string_agg(r.kind||CASE WHEN r.duplicate_item_id=w.id THEN ' of' WHEN r.duplicate_item_id IS NOT NULL THEN ' has' ELSE '' END,',') FROM item_relations r WHERE w.id IN (r.source_id,r.target_id)),'alone')
			FROM work_items w JOIN project_states s ON s.id=w.state_id JOIN projects p ON p.id=w.project_id WHERE p.key='LNK' AND w.number=$1`, number)
	}
	of := func(key, original string) string {
		return `{"changes":[{"key":"` + key + `","add_relations":[{"kind":"duplicate_of","key":"` + original + `"}]}]}`
	}
	x.exec("UPDATE work_items SET state_id=(SELECT id FROM project_states s WHERE s.project_id=work_items.project_id AND state_group='started' ORDER BY position LIMIT 1) WHERE title='LNK work 2'")
	x.want("before", seen(2), "started none alone")
	one := x.suggest("suggest_changes", of("LNK-2", "LNK-1"))[0]
	x.want("before Apply", seen(2), "started none alone")
	x.decide("apply", one.ID, nothingWrong)
	x.want("the duplicate", seen(2), "cancelled Duplicate duplicate of")
	x.want("the original", seen(1), "unstarted none duplicate has")
	if all := x.actions(); len(all[len(all)-1].Fields) != 3 {
		t.Fatalf("the card does not show all that changed: %+v", all[len(all)-1].Fields)
	}

	// The refusals say what stands in the way.
	for given, says := range map[string]string{of("LNK-3", "LNK-2"): "LNK-2 is itself closed as a duplicate of LNK-1", of("LNK-1", "LNK-3"): "LNK-2 is closed as a duplicate of LNK-1, so LNK-1",
		of("LNK-2", "LNK-3"): "LNK-2 is already a duplicate of LNK-1", of("LNK-2", "LNK-1"): "Nothing would change", of("LNK-3", "FAR-1"): "different projects",
		of("LNK-3", "HID-1"): "Not found", of("LNK-3", "LNK-3"): "itself",
		`{"changes":[{"key":"LNK-3","status":"Backlog","add_relations":[{"kind":"duplicate_of","key":"LNK-1"}]}]}`:                 "Leave status out",
		`{"changes":[{"key":"LNK-3","add_relations":[{"kind":"duplicate_of","key":"LNK-1"},{"kind":"duplicate","key":"LNK-1"}]}]}`: "duplicate_of alone",
		`{"changes":[{"key":"LNK-2","remove_relations":[{"kind":"duplicate_of","key":"LNK-1"}]}]}`:                                 "stays while"} {
		x.refused("suggest_changes", given, says)
	}
	x.refused("suggest_new_items", `{"project":"LNK","items":[{"title":"No","relations":[{"kind":"duplicate_of","key":"LNK-1"}]}]}`, "kinds of relation")

	x.decide("undo", one.ID, nothingWrong)
	x.want("undone", seen(2), "started none alone")
	x.want("the original, undone", seen(1), "unstarted none alone")

	// What was there before stays: the label, a plain link and a cancelled status.
	x.exec("INSERT INTO item_labels(project_id,item_id,label_id) SELECT w.project_id,w.id,l.id FROM work_items w JOIN labels l ON l.project_id=w.project_id AND l.default_key='duplicate' WHERE w.title='LNK work 2'")
	x.exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT a.project_id,a.id,b.id,'duplicate' FROM work_items a JOIN work_items b ON b.project_id=a.project_id AND b.number=2 WHERE a.title='LNK work 1'")
	for _, group := range []string{"started", "cancelled"} {
		x.exec("UPDATE work_items SET state_id=(SELECT id FROM project_states s WHERE s.project_id=work_items.project_id AND state_group=$1 ORDER BY position LIMIT 1) WHERE title='LNK work 2'", group)
		one = x.suggest("suggest_changes", of("LNK-2", "LNK-1"))[0]
		x.decide("apply", one.ID, nothingWrong)
		x.want("marked", seen(2), "cancelled Duplicate duplicate of")
		x.decide("undo", one.ID, nothingWrong)
		x.want("what it had", seen(2), group+" Duplicate duplicate")
	}

	// Someone who reopened it since is asked about before the undo, and nothing is half undone.
	x.exec("DELETE FROM item_relations")
	one = x.suggest("suggest_changes", of("LNK-4", "LNK-1"))[0]
	x.decide("apply", one.ID, nothingWrong)
	x.exec("UPDATE work_items SET state_id=(SELECT id FROM project_states s WHERE s.project_id=work_items.project_id AND state_group='completed' ORDER BY position LIMIT 1) WHERE title='LNK work 4'")
	x.decide("undo", one.ID, "has been changed since")
	x.want("not undone", seen(4), "completed Duplicate duplicate of")
	x.decide("undo_anyway", one.ID, nothingWrong)
	x.want("undone anyway", seen(4), "unstarted none alone")
}

// testParent makes a work item a part of a larger one: the parent is suggested, changed, undone and taken away, in the
// same project only. It asks in a chat of its own.
func testParent(t *testing.T, x relationTest) {
	x.chat = x.start("member", `{"projects":["LNK","FAR","SEE"]}`)
	parentOf := func(key string) string {
		return x.text(`SELECT coalesce((SELECT a.key||'-'||g.number FROM item_relations r JOIN work_items s ON s.id=r.source_id JOIN projects a ON a.id=s.project_id
			JOIN work_items g ON g.id=r.target_id WHERE r.kind='parent' AND a.key||'-'||s.number=$1),'')`, key)
	}
	part := func(key, parent string) pilot.ShownAction {
		return x.suggest("suggest_changes", `{"changes":[{"key":"`+key+`","parent":"`+parent+`"}]}`)[0]
	}
	first := part("LNK-1", "lnk-2")
	if len(first.Fields) != 1 || first.Fields[0].Name != "parent" || first.Fields[0].OldText != "" || first.Fields[0].NewText != "LNK-2" || first.Kind != "update_item" {
		t.Fatalf("unexpected suggestion %+v", first)
	}
	x.want("a parent before Apply", parentOf("LNK-1"), "")
	x.decide("apply", first.ID, nothingWrong)
	x.want("a parent", parentOf("LNK-1"), "LNK-2")
	x.refused("suggest_changes", `{"changes":[{"key":"LNK-1","parent":"LNK-2"}]}`, "Nothing would change")
	x.refused("suggest_changes", `{"changes":[{"key":"LNK-1","parent":"FAR-1"}]}`, "same project")
	x.decide("apply", part("LNK-2", "LNK-1").ID, "can't be the parent")
	x.want("a parent that is a part of it", parentOf("LNK-2"), "")
	other := part("LNK-1", "LNK-3")
	if other.Fields[0].OldText != "LNK-2" || other.Fields[0].NewText != "LNK-3" {
		t.Fatalf("unexpected suggestion %+v", other)
	}
	x.decide("apply", other.ID, nothingWrong)
	x.want("another parent", parentOf("LNK-1"), "LNK-3")
	x.decide("undo", other.ID, nothingWrong)
	x.want("the parent before", parentOf("LNK-1"), "LNK-2")
	none := part("LNK-1", "")
	if none.Fields[0].OldText != "LNK-2" || none.Fields[0].New != "" {
		t.Fatalf("unexpected suggestion %+v", none)
	}
	x.decide("apply", none.ID, nothingWrong)
	x.want("no parent", parentOf("LNK-1"), "")
}
