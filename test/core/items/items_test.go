//go:build e2e

// Package items tests work items end to end: adding one, changing its fields, comments, history, relations, links and
// archiving, and who may do each. Members write; viewers of the project read; anyone outside it must not learn that
// an item exists.
package items

import (
	"net/url"
	"slices"
	"strconv"
	"testing"

	"kam/test/harness"
)

const project = "/api/v1/projects/" + harness.Project

type board struct {
	CanEdit    bool `json:"canEdit"`
	CanComment bool `json:"canComment"`
	States     []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"states"`
	Labels []struct {
		ID string `json:"id"`
	} `json:"labels"`
	People []struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"people"`
}

// entry is one line of an item's history: a change or a comment.
type entry struct {
	ID       int64  `json:"id"`
	Field    string `json:"field"`
	NewValue string `json:"newValue"`
	Mine     bool   `json:"mine"`
}

// itemHistory is what an item's Comments and Activities tabs read from their own addresses: the comments with their
// text, then the log, where a comment is only named.
type itemHistory struct {
	Comments []comment  `json:"comments"`
	Entries  []logEntry `json:"activities"`
}

type named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// comment is one comment of the Comments answer, which carries all that belongs to it.
type comment struct {
	ID       int64   `json:"id"`
	Author   named   `json:"author"`
	Body     *string `json:"body"`
	Versions int     `json:"versions"`
	Deleted  *struct {
		By *named `json:"by"`
	} `json:"deleted"`
	Reactions []struct {
		Emoji  string  `json:"emoji"`
		Count  int     `json:"count"`
		Mine   bool    `json:"mine"`
		People []named `json:"people"`
	} `json:"reactions"`
	Can struct {
		Edit    bool `json:"edit"`
		Remove  bool `json:"remove"`
		Restore bool `json:"restore"`
		Purge   bool `json:"purge"`
	} `json:"can"`
}

// deleted is the comments read that are deleted.
func (h itemHistory) deleted() (gone []comment) {
	for _, one := range h.Comments {
		if one.Deleted != nil {
			gone = append(gone, one)
		}
	}
	return gone
}

// logEntry is a line of the Activities answer: its kind, the new value of a plain change, and the comment it names.
type logEntry struct {
	ID      int64   `json:"id"`
	Kind    string  `json:"kind"`
	To      *string `json:"to"`
	Comment *struct {
		ID      int64 `json:"id"`
		Deleted bool  `json:"deleted"`
	} `json:"comment"`
}

// history reads the first page of an item's comments and of its log, as c.
func history(t *testing.T, c *harness.Client, item string) itemHistory {
	t.Helper()
	var comments, activity itemHistory
	c.Get(t, item+"/comments").Want(200).JSON(&comments)
	c.Get(t, item+"/activities").Want(200).JSON(&activity)
	comments.Entries = activity.Entries
	return comments
}

type relation struct {
	Kind string `json:"kind"`
	Item struct {
		ID string `json:"id"`
	} `json:"item"`
}

// Item is the item's own fields, which the item answer has at its top.
type Item struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Priority   string   `json:"priority"`
	StateID    string   `json:"stateId"`
	StartDate  string   `json:"startDate"`
	DueDate    string   `json:"dueDate"`
	ArchivedAt *string  `json:"archivedAt"`
	Assignees  []named  `json:"assignees"`
	Labels     []string `json:"labels"`
}

type details struct {
	Item
	Relations   []relation `json:"relations"`
	Attachments struct {
		Links []struct {
			URL     string  `json:"url"`
			Name    *string `json:"name"`
			AddedBy named   `json:"addedBy"`
			AddedAt *string `json:"addedAt"`
		} `json:"links"`
	} `json:"attachments"`
	History []entry `json:"history"`
}

func TestItems(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	var b board
	people.Member.Get(t, project+"/board").Want(200).JSON(&b)
	if len(b.States) < 2 || len(b.Labels) == 0 {
		t.Fatalf("the board needs two states and a label to test with: %+v", b)
	}

	add := func(t *testing.T, c *harness.Client, title string) string {
		t.Helper()
		var made struct {
			ID string `json:"id"`
		}
		c.Post(t, project+"/items", map[string]any{"title": title, "stateId": b.States[0].ID}).Want(201).JSON(&made)
		return made.ID
	}
	read := func(t *testing.T, c *harness.Client, id string) details {
		t.Helper()
		var d details
		c.Get(t, project+"/items/"+id).Want(200).JSON(&d)
		read := history(t, c, project+"/items/"+id)
		d.History = nil
		for _, one := range read.Comments {
			if one.Body != nil {
				d.History = append(d.History, entry{ID: one.ID, Field: "comment", NewValue: *one.Body, Mine: one.Can.Edit})
			}
		}
		for _, one := range read.Entries {
			to := ""
			if one.To != nil {
				to = *one.To
			}
			d.History = append(d.History, entry{ID: one.ID, Field: one.Kind, NewValue: to})
		}
		return d
	}
	edit := map[string]any{"title": "Kestrel migration plan", "priority": "high", "startDate": "2026-12-01", "dueDate": "2026-12-20"}

	id := add(t, people.Member, "Kestrel migration")
	item := project + "/items/" + id

	t.Run("a member adds an item and reads it back", func(t *testing.T) {
		d := read(t, people.Member, id)
		if d.Item.Title != "Kestrel migration" || d.Item.StateID != b.States[0].ID {
			t.Errorf("got %+v", d.Item)
		}
	})

	t.Run("a member changes the title, priority and dates", func(t *testing.T) {
		people.Member.Post(t, item, edit).Want(204)
		d := read(t, people.Member, id)
		if d.Item.Title != "Kestrel migration plan" || d.Item.Priority != "high" || d.Item.StartDate != "2026-12-01" || d.Item.DueDate != "2026-12-20" {
			t.Errorf("got %+v", d.Item)
		}
	})

	t.Run("a due date before the start date is refused and names the field", func(t *testing.T) {
		answer := people.Member.Post(t, item, map[string]any{"title": "Kestrel migration plan", "priority": "high", "startDate": "2026-12-20", "dueDate": "2026-12-01"}).Want(422)
		var problem struct {
			Errors []struct {
				Pointer string `json:"pointer"`
			} `json:"errors"`
		}
		answer.JSON(&problem)
		if len(problem.Errors) == 0 || problem.Errors[0].Pointer != "#/dueDate" {
			t.Errorf("the problem doesn't point at the due date: %s", answer.Body)
		}
	})

	t.Run("moving the item to another state shows in its history", func(t *testing.T) {
		people.Member.Post(t, item+"/move", map[string]any{"stateId": b.States[1].ID}).Want(204)
		d := read(t, people.Member, id)
		if d.Item.StateID != b.States[1].ID {
			t.Errorf("state %s, want %s", d.Item.StateID, b.States[1].ID)
		}
		if !slices.ContainsFunc(d.History, func(h entry) bool {
			return h.Field == "state" && h.NewValue == b.States[1].Name
		}) {
			t.Errorf("no state change to %q in the history: %+v", b.States[1].Name, d.History)
		}
	})

	t.Run("a member assigns someone and sets a label", func(t *testing.T) {
		member := ""
		for _, p := range b.People {
			if p.Email == "member@example.test" {
				member = p.ID
			}
		}
		if member == "" {
			t.Fatalf("the member isn't among the board's people: %+v", b.People)
		}
		people.Member.Post(t, item+"/assignees", map[string]any{"personId": member, "selected": true}).Want(204)
		people.Member.Post(t, item+"/labels", map[string]any{"labelId": b.Labels[0].ID, "selected": true}).Want(204)
		d := read(t, people.Member, id)
		if !slices.ContainsFunc(d.Item.Assignees, func(one named) bool { return one.ID == member }) || !slices.Contains(d.Item.Labels, b.Labels[0].ID) {
			t.Errorf("assignees %v, labels %v", d.Item.Assignees, d.Item.Labels)
		}
	})

	var comment int64
	t.Run("a member comments, and the comment is in the history", func(t *testing.T) {
		people.Member.Post(t, item+"/comments", map[string]any{"body": "First thoughts on the kestrel"}).Want(201)
		for _, h := range read(t, people.Member, id).History {
			if h.Field == "comment" && h.NewValue == "First thoughts on the kestrel" && h.Mine {
				comment = h.ID
			}
		}
		if comment == 0 {
			t.Fatal("the comment is not in the history")
		}
	})

	t.Run("a member edits their own comment", func(t *testing.T) {
		if comment == 0 {
			t.Skip("no comment")
		}
		people.Member.Post(t, item+"/comments/"+strconv.FormatInt(comment, 10), map[string]any{"body": "Second thoughts"}).Want(204)
		found := false
		for _, h := range read(t, people.Member, id).History {
			found = found || h.ID == comment && h.NewValue == "Second thoughts"
		}
		if !found {
			t.Error("the edited comment doesn't read back")
		}
	})

	t.Run("nobody else edits someone's comment, not even an admin", func(t *testing.T) {
		if comment == 0 {
			t.Skip("no comment")
		}
		people.Admin.Post(t, item+"/comments/"+strconv.FormatInt(comment, 10), map[string]any{"body": "Overwritten"}).Want(403, 404)
	})

	t.Run("a member relates two items and adds a link", func(t *testing.T) {
		other := add(t, people.Member, "Kestrel prerequisite")
		people.Member.Post(t, item+"/relations", map[string]any{"otherId": other, "kind": "blocks"}).Want(201)
		people.Member.Post(t, item+"/links", map[string]any{"title": "Spec", "url": "https://example.test/spec"}).Want(200)
		// A link without a name shows its address.
		people.Member.Post(t, item+"/links", map[string]any{"url": "https://example.test/notes"}).Want(200)
		d := read(t, people.Member, id)
		if !slices.ContainsFunc(d.Relations, func(r relation) bool {
			return r.Item.ID == other && r.Kind == "blocks"
		}) {
			t.Errorf("relations %+v", d.Relations)
		}
		links := d.Attachments.Links
		if len(links) != 2 || links[0].URL != "https://example.test/notes" || links[0].Name != nil ||
			links[1].Name == nil || *links[1].Name != "Spec" || links[0].AddedBy.Name != "Max Member" || links[0].AddedAt == nil {
			t.Errorf("links %+v", links)
		}
	})

	t.Run("a member archives an item and brings it back", func(t *testing.T) {
		other := add(t, people.Member, "Kestrel leftovers")
		people.Member.Post(t, project+"/archive", map[string]any{"itemIds": []string{other}, "archived": true}).Want(204)
		if d := read(t, people.Member, other); d.Item.ArchivedAt == nil {
			t.Error("the archived item has no archivedAt")
		}
		people.Member.Post(t, project+"/archive", map[string]any{"itemIds": []string{other}, "archived": false}).Want(204)
		if d := read(t, people.Member, other); d.Item.ArchivedAt != nil {
			t.Error("the item is still archived")
		}
	})

	t.Run("the viewer reads the item but can't change, add or comment", func(t *testing.T) {
		read(t, people.Viewer, id)
		var vb board
		people.Viewer.Get(t, project+"/board").Want(200).JSON(&vb)
		if vb.CanEdit || vb.CanComment {
			t.Errorf("the viewer's board says canEdit %v, canComment %v", vb.CanEdit, vb.CanComment)
		}
		// A project viewer has project.read only (role_permissions), so every write is refused.
		people.Viewer.Post(t, item, edit).Want(403, 404)
		people.Viewer.Post(t, item+"/comments", map[string]any{"body": "Viewer was here"}).Want(403, 404)
		people.Viewer.Post(t, item+"/move", map[string]any{"stateId": b.States[0].ID}).Want(403, 404)
		people.Viewer.Post(t, project+"/items", map[string]any{"title": "From a viewer", "stateId": b.States[0].ID}).Want(403, 404)
		people.Viewer.Post(t, project+"/archive", map[string]any{"itemIds": []string{id}, "archived": true}).Want(403, 404)
		d := read(t, people.Viewer, id)
		if d.Item.Title != "Kestrel migration plan" || d.Item.ArchivedAt != nil || slices.ContainsFunc(d.History, func(h entry) bool {
			return h.Mine
		}) {
			t.Errorf("a refused write by the viewer changed the item: %+v", d.Item)
		}
	})

	t.Run("the outsider gets the same 404 as for an item that doesn't exist", func(t *testing.T) {
		// Answering 403 would tell the outsider the item exists.
		missing := people.Member.Get(t, project+"/items/00000000-0000-4000-8000-000000000000").Want(404)
		hidden := people.Outsider.Get(t, item).Want(404)
		if missing.Map()["title"] != hidden.Map()["title"] {
			t.Errorf("a hidden item answers differently from a missing one: %s vs %s", hidden.Body, missing.Body)
		}
		people.Outsider.Post(t, item, edit).Want(404)
		people.Outsider.Post(t, item+"/comments", map[string]any{"body": "Hello?"}).Want(404)
	})

	t.Run("without a session nothing about the item answers", func(t *testing.T) {
		anyone := env.NewClient("anyone")
		anyone.Get(t, item).Want(401)
		anyone.Post(t, item+"/comments", map[string]any{"body": "Hello?"}).Want(401)
	})

	t.Run("search finds the item for members and viewers, never for the outsider", func(t *testing.T) {
		found := func(c *harness.Client) bool {
			var answer struct {
				Items []struct {
					ID string `json:"id"`
				} `json:"items"`
			}
			c.Get(t, "/api/v1/search?q="+url.QueryEscape("kestrel")).Want(200).JSON(&answer)
			return slices.ContainsFunc(answer.Items, func(one struct {
				ID string `json:"id"`
			}) bool {
				return one.ID == id
			})
		}
		if !found(people.Member) || !found(people.Viewer) {
			t.Error("a member of the project doesn't find the item")
		}
		if found(people.Outsider) {
			t.Error("the outsider finds the item")
		}
	})

	t.Run("references give the outsider no title, and nothing by key alone", func(t *testing.T) {
		// ATL-216: a saved reference (by ID) shows only key and status, marked restricted; a key they never saw mentioned
		// gives nothing, so keys can't be tried one by one.
		var byID, byKey, typed struct {
			Items []struct {
				Title      string `json:"title"`
				Restricted bool   `json:"restricted"`
			} `json:"items"`
		}
		people.Outsider.Get(t, "/api/v1/item-references?id="+id).Want(200).JSON(&byID)
		if len(byID.Items) != 1 || !byID.Items[0].Restricted || byID.Items[0].Title != "" {
			t.Errorf("by ID the outsider gets %+v", byID.Items)
		}
		people.Outsider.Get(t, "/api/v1/item-references?key="+harness.Project+"-1").Want(200).JSON(&byKey)
		people.Outsider.Get(t, "/api/v1/item-references?q=kestrel").Want(200).JSON(&typed)
		if len(byKey.Items)+len(typed.Items) != 0 {
			t.Errorf("by key the outsider gets %+v, by typing %+v", byKey.Items, typed.Items)
		}
	})
}
