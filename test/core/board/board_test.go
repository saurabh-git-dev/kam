//go:build e2e

// Package board tests a project's board end to end: what it shows each person, its states and labels, cycles,
// modules, custom fields, and moving and ordering items, with who may manage each and who may not.
package board

import (
	"slices"
	"strconv"
	"testing"

	"kam/test/harness"
)

const project = "/api/v1/projects/" + harness.Project

type named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// card is an item as the board shows it.
type card struct {
	ID       string  `json:"id"`
	StateID  string  `json:"stateId"`
	CycleID  *string `json:"cycleId"`
	ModuleID *string `json:"moduleId"`
}

type board struct {
	CanEdit     bool                           `json:"canEdit"`
	CanManage   bool                           `json:"canManage"`
	CanComment  bool                           `json:"canComment"`
	States      []named                        `json:"states"`
	Labels      []named                        `json:"labels"`
	Cycles      []named                        `json:"cycles"`
	Modules     []named                        `json:"modules"`
	Fields      []named                        `json:"fields"`
	Items       []card                         `json:"items"`
	FieldValues map[string]map[string][]string `json:"fieldValues"`
}

func has(list []named, id, name string) bool {
	return slices.ContainsFunc(list, func(one named) bool { return one.ID == id && (name == "" || one.Name == name) })
}

func TestBoard(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	read := func(t *testing.T, c *harness.Client) board {
		t.Helper()
		var b board
		c.Get(t, project+"/board?planned=1").Want(200).JSON(&b)
		return b
	}
	made := func(t *testing.T, r *harness.Response) string {
		t.Helper()
		var answer struct {
			ID string `json:"id"`
		}
		r.Want(201).JSON(&answer)
		return answer.ID
	}
	// column is where an item is among the board's items in a state, or -1.
	column := func(t *testing.T, c *harness.Client, state, id string) int {
		t.Helper()
		var shown []string
		for _, one := range read(t, c).Items {
			if one.StateID == state {
				shown = append(shown, one.ID)
			}
		}
		return slices.Index(shown, id)
	}
	first := read(t, people.Member)
	if len(first.States) < 2 {
		t.Fatalf("the board needs two states to test with: %+v", first.States)
	}
	todo, next := first.States[0].ID, first.States[1].ID
	add := func(t *testing.T, title string) string {
		t.Helper()
		return made(t, people.Member.Post(t, project+"/items", map[string]any{"title": title, "stateId": todo}))
	}
	// Every write that changes how the board is set up, to try as those who may not.
	label := map[string]any{"name": "Nope", "color": "#123456"}
	state := map[string]any{"name": "Nope", "group": "started"}
	cycle := map[string]any{"name": "Nope", "startDate": "2027-01-04", "endDate": "2027-01-15"}

	t.Run("the board tells each person what they may do", func(t *testing.T) {
		// The project's admin manages it; a member edits and comments; a viewer only reads.
		for _, want := range []struct {
			c                         *harness.Client
			edit, manage, commentable bool
		}{{people.Admin, true, true, true}, {people.Member, true, false, true}, {people.Viewer, false, false, false}} {
			b := read(t, want.c)
			if b.CanEdit != want.edit || b.CanManage != want.manage || b.CanComment != want.commentable {
				t.Errorf("%s: canEdit %v, canManage %v, canComment %v", want.c.Name, b.CanEdit, b.CanManage, b.CanComment)
			}
		}
	})

	t.Run("the outsider gets 404 for the board and no session gets 401", func(t *testing.T) {
		people.Outsider.Get(t, project+"/board").Want(404)
		env.NewClient("anyone").Get(t, project+"/board").Want(401)
	})

	t.Run("a project admin adds, renames and removes a label", func(t *testing.T) {
		id := made(t, people.Admin.Post(t, project+"/labels", map[string]any{"name": "Kestrel", "color": "#ff8800"}))
		if !has(read(t, people.Member).Labels, id, "Kestrel") {
			t.Fatal("the new label is not on the board")
		}
		people.Admin.Post(t, project+"/labels/"+id, map[string]any{"name": "Falcon", "color": "#ff8800"}).Want(204)
		if !has(read(t, people.Member).Labels, id, "Falcon") {
			t.Error("the label wasn't renamed")
		}
		people.Admin.Post(t, project+"/labels/"+id+"/remove", map[string]any{"name": "Falcon"}).Want(204)
		if has(read(t, people.Member).Labels, id, "") {
			t.Error("the removed label is still on the board")
		}
	})

	t.Run("a project admin adds and renames a state", func(t *testing.T) {
		id := made(t, people.Admin.Post(t, project+"/states", map[string]any{"name": "Checking", "group": "started"}))
		people.Admin.Post(t, project+"/states/"+id, map[string]any{"name": "In review"}).Want(204)
		if !has(read(t, people.Viewer).States, id, "In review") {
			t.Error("the renamed state is not on the board")
		}
	})

	t.Run("a bad label color is refused and names the field", func(t *testing.T) {
		answer := people.Admin.Post(t, project+"/labels", map[string]any{"name": "Bad", "color": "red"}).Want(400, 422)
		if !slices.ContainsFunc(answer.Map()["errors"].([]any), func(e any) bool { return e.(map[string]any)["pointer"] == "#/color" }) {
			t.Errorf("the problem doesn't point at the color: %s", answer.Body)
		}
	})

	t.Run("members and viewers can't change states or labels, and the outsider can't find them", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Member, people.Viewer} {
			c.Post(t, project+"/labels", label).Want(403, 404)
			c.Post(t, project+"/states", state).Want(403, 404)
			c.Post(t, project+"/states/"+todo, map[string]any{"name": "Renamed"}).Want(403, 404)
		}
		people.Outsider.Post(t, project+"/labels", label).Want(404)
		people.Outsider.Post(t, project+"/states/"+todo, map[string]any{"name": "Renamed"}).Want(404)
		if has(read(t, people.Admin).States, todo, "Renamed") {
			t.Error("a refused rename went through")
		}
	})

	t.Run("a member plans a cycle, puts an item in it and deletes it", func(t *testing.T) {
		item := add(t, "Cycle work")
		id := made(t, people.Member.Post(t, project+"/cycles", map[string]any{"name": "Sprint 1", "startDate": "2027-01-04", "endDate": "2027-01-15"}))
		people.Member.Post(t, project+"/cycles/"+id, map[string]any{"name": "Sprint one", "startDate": "2027-01-04", "endDate": "2027-01-15"}).Want(204)
		people.Member.Post(t, project+"/cycle-items", map[string]any{"itemIds": []string{item}, "destinationId": id}).Want(204)
		b := read(t, people.Member)
		if !has(b.Cycles, id, "Sprint one") {
			t.Errorf("cycles %+v", b.Cycles)
		}
		if !slices.ContainsFunc(b.Items, func(one card) bool {
			return one.ID == item && one.CycleID != nil && *one.CycleID == id
		}) {
			t.Error("the item is not in the cycle")
		}
		people.Member.Post(t, project+"/cycles/"+id+"/remove", nil).Want(204)
		if has(read(t, people.Member).Cycles, id, "") {
			t.Error("the deleted cycle is still on the board")
		}
	})

	t.Run("an end date before the start date is refused", func(t *testing.T) {
		people.Member.Post(t, project+"/cycles", map[string]any{"name": "Backwards", "startDate": "2027-01-15", "endDate": "2027-01-04"}).Want(400, 422)
	})

	t.Run("a member groups items in a module", func(t *testing.T) {
		item := add(t, "Module work")
		id := made(t, people.Member.Post(t, project+"/modules", map[string]any{"name": "Payments"}))
		people.Member.Post(t, project+"/modules/"+id+"/items", map[string]any{"itemIds": []string{item}, "linked": true}).Want(204)
		b := read(t, people.Member)
		if !has(b.Modules, id, "Payments") {
			t.Errorf("modules %+v", b.Modules)
		}
		if !slices.ContainsFunc(b.Items, func(one card) bool {
			return one.ID == item && one.ModuleID != nil && *one.ModuleID == id
		}) {
			t.Error("the item is not in the module")
		}
	})

	t.Run("the viewer and the outsider can't plan cycles or modules", func(t *testing.T) {
		people.Viewer.Post(t, project+"/cycles", cycle).Want(403, 404)
		people.Viewer.Post(t, project+"/modules", map[string]any{"name": "Nope"}).Want(403, 404)
		people.Outsider.Post(t, project+"/cycles", cycle).Want(404)
		people.Outsider.Post(t, project+"/modules", map[string]any{"name": "Nope"}).Want(404)
		b := read(t, people.Admin)
		if slices.ContainsFunc(append(b.Cycles, b.Modules...), func(one named) bool { return one.Name == "Nope" }) {
			t.Error("a refused cycle or module was made")
		}
	})

	t.Run("a project admin adds a custom field and a member sets it on an item", func(t *testing.T) {
		item := add(t, "Field work")
		field := made(t, people.Admin.Post(t, project+"/fields", map[string]any{"name": "Customer", "kind": "text"}))
		people.Member.Post(t, project+"/items/"+item+"/fields/"+field, map[string]any{"value": []string{"Acme"}}).Want(204)
		b := read(t, people.Viewer)
		if !has(b.Fields, field, "Customer") {
			t.Errorf("fields %+v", b.Fields)
		}
		if got := b.FieldValues[item][field]; !slices.Equal(got, []string{"Acme"}) {
			t.Errorf("the item's value is %v", got)
		}
		people.Viewer.Post(t, project+"/items/"+item+"/fields/"+field, map[string]any{"value": []string{"Viewer"}}).Want(403, 404)
		people.Member.Post(t, project+"/fields", map[string]any{"name": "Nope", "kind": "text"}).Want(403, 404)
	})

	t.Run("a member places an item before another in its state", func(t *testing.T) {
		a, b := add(t, "Order A"), add(t, "Order B")
		people.Member.Post(t, project+"/items/"+b+"/place", map[string]any{"beforeId": a}).Want(204)
		// The board lists items in their order.
		ia, ib := column(t, people.Viewer, todo, a), column(t, people.Viewer, todo, b)
		if ia < 0 || ib < 0 || ib > ia {
			t.Errorf("B (at %d) is not before A (at %d)", ib, ia)
		}
		people.Member.Post(t, project+"/items/"+a+"/place", map[string]any{"beforeId": a}).Want(400, 422)
	})

	t.Run("a member moves several items to another state at once", func(t *testing.T) {
		a, b := add(t, "Bulk A"), add(t, "Bulk B")
		people.Member.Post(t, project+"/bulk-move", map[string]any{"itemIds": []string{a, b}, "stateId": next}).Want(204)
		if column(t, people.Viewer, next, a) < 0 || column(t, people.Viewer, next, b) < 0 {
			t.Error("the moved items are not in the state")
		}
	})

	t.Run("the number, the highlights and the inbox tell the same, and only notifications count", func(t *testing.T) {
		var me struct {
			ID string `json:"id"`
		}
		people.Member.Get(t, "/api/me").Want(200).JSON(&me)
		counted := func(c *harness.Client) int {
			var answer struct {
				Projects []struct {
					Key    string `json:"key"`
					Unread int    `json:"unread"`
				} `json:"projects"`
			}
			c.Get(t, "/api/v1/projects/changes/counts").Want(200).JSON(&answer)
			for _, one := range answer.Projects {
				if one.Key == harness.Project {
					return one.Unread
				}
			}
			return 0
		}
		type changes struct {
			Newest  int64 `json:"newest"`
			Changes []struct {
				ID     int64  `json:"id"`
				ItemID string `json:"itemId"`
			} `json:"changes"`
		}
		read := func(c *harness.Client, path string) (out changes) {
			c.Get(t, project+"/changes"+path).Want(200).JSON(&out)
			return out
		}
		start, before := read(people.Member, "/recent"), counted(people.Member)
		if len(start.Changes) != 0 || start.Newest == 0 {
			t.Fatalf("a board that was just loaded has changes: %+v", start)
		}
		var item, other struct {
			ID string `json:"id"`
		}
		people.Admin.Post(t, project+"/items", map[string]string{"title": "Unread and archived", "stateId": todo}).Want(201).JSON(&item)
		people.Admin.Post(t, project+"/items", map[string]string{"title": "Not followed", "stateId": todo}).Want(201).JSON(&other)
		people.Admin.Post(t, project+"/items/"+item.ID+"/assignees", map[string]any{"personId": me.ID, "selected": true}).Want(204)
		people.Admin.Post(t, project+"/items/"+other.ID+"/comments", map[string]any{"body": "Nobody follows this"}).Want(200, 201, 204)
		people.Admin.Post(t, project+"/archive", map[string]any{"itemIds": []string{item.ID}, "archived": true}).Want(200, 204)
		after := read(people.Member, "/recent?after="+strconv.FormatInt(start.Newest, 10))
		if !slices.ContainsFunc(after.Changes, func(one struct {
			ID     int64  `json:"id"`
			ItemID string `json:"itemId"`
		}) bool {
			return one.ItemID == other.ID
		}) {
			t.Error("the change of an item that is not followed is not among the recent ones")
		}
		unread := read(people.Member, "").Changes
		if n := counted(people.Member); n != len(unread) || n <= before {
			t.Errorf("the project counts %d (before: %d), its board highlights %d", n, before, len(unread))
		}
		for _, one := range unread {
			if one.ItemID == other.ID {
				t.Error("an item that is not followed is highlighted")
			}
		}
		// The Unread filter reaches the archived item past a search that hides it, for that person only.
		shows := func(c *harness.Client, query string) bool {
			var b board
			c.Get(t, project+"/board?search=nothing-like-it"+query).Want(200).JSON(&b)
			return slices.ContainsFunc(b.Items, func(one card) bool { return one.ID == item.ID })
		}
		if shows(people.Member, "") || !shows(people.Member, "&unread=1") || shows(people.Viewer, "&unread=1") {
			t.Error("the Unread filter does not show exactly the person's own unread items")
		}
		people.Member.Post(t, project+"/items/"+item.ID+"/viewed", nil).Want(204)
		if n := counted(people.Member); n != before {
			t.Errorf("after opening the item the project counts %d, want %d", n, before)
		}
		people.Outsider.Get(t, project+"/changes/recent").Want(404)
		if got := counted(people.Outsider) + len(read(people.Outsider, "").Changes); got != 0 {
			t.Errorf("the outsider is told of %d changes", got)
		}
	})

	t.Run("only a project manager lists every item of a state, and others get none", func(t *testing.T) {
		// This list is for removing a state, which needs project.manage; for anyone else it is empty, so it tells the
		// outsider nothing.
		item := add(t, "Listed")
		ids := func(c *harness.Client) []string {
			var answer struct {
				ItemIDs []string `json:"itemIds"`
			}
			c.Get(t, project+"/states/"+todo+"/items").Want(200, 404).JSON(&answer)
			return answer.ItemIDs
		}
		if !slices.Contains(ids(people.Admin), item) {
			t.Error("the admin doesn't get the state's items")
		}
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			if got := ids(c); len(got) > 0 {
				t.Errorf("%s gets %v", c.Name, got)
			}
		}
	})

	t.Run("the viewer and the outsider can't move or order items", func(t *testing.T) {
		item := add(t, "Stays put")
		people.Viewer.Post(t, project+"/bulk-move", map[string]any{"itemIds": []string{item}, "stateId": next}).Want(403, 404)
		people.Viewer.Post(t, project+"/items/"+item+"/place", map[string]any{"stateId": next}).Want(403, 404)
		people.Outsider.Post(t, project+"/bulk-move", map[string]any{"itemIds": []string{item}, "stateId": next}).Want(404)
		if column(t, people.Member, todo, item) < 0 {
			t.Error("a refused move went through")
		}
	})
}
