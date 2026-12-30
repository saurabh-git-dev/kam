//go:build e2e

package mcp

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestLinks refers to work items, and sets parents and relations, as an agent does: by key alone.
func TestLinks(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	mayConnect(t, people.Owner, people.Member)
	agent := env.NewClient("agent").WithToken(connect(t, env, people.Member, []string{"project.read", "items.write", "comments.write"}))

	// add makes an item in a project and gives its key and ID.
	add := func(who *harness.Client, project, title string) (string, string) {
		t.Helper()
		var board struct {
			States []struct{ ID string }
		}
		who.Get(t, "/api/v1/projects/"+project+"/board").Want(200).JSON(&board)
		var made struct {
			ID     string
			Number int
		}
		who.Post(t, "/api/v1/projects/"+project+"/items", object{"title": title, "stateId": board.States[0].ID}).Want(201).JSON(&made)
		return fmt.Sprintf("%s-%d", project, made.Number), made.ID
	}
	key, id := add(people.Member, harness.Project, "Talk")
	other, otherID := add(people.Member, harness.Project, "Slides")
	third, _ := add(people.Member, harness.Project, "Room")
	people.Owner.Post(t, "/api/v1/projects", object{"key": "HID", "name": "Hidden"}).Want(201)
	hidden, _ := add(people.Owner, "HID", "Not for the agent")
	people.Member.Get(t, "/api/v1/projects/HID").Want(404)

	stored := func() string {
		t.Helper()
		return people.Member.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+id).Want(200).Map()["description"].(map[string]any)["text"].(string)
	}
	links := func(of string) string {
		t.Helper()
		_, after, _ := strings.Cut(mustUse(t, agent, "get_item", object{"key": of}), "Linked work:\n")
		before, _, _ := strings.Cut(after, "\n\n")
		return before
	}
	change := func(fields object) object {
		fields["key"] = key
		return object{"changes": []object{fields}}
	}

	t.Run("a key after a # becomes a reference", func(t *testing.T) {
		link := "[#" + other + "](item:" + otherID + ")"
		mustUse(t, agent, "update_items", change(object{"description": "After #" + other + "."}))
		if got := stored(); got != "After "+link+"." {
			t.Error(got)
		}
		// What the agent reads can be written again without losing the reference.
		mustUse(t, agent, "update_items", change(object{"description": "Right after #" + other + "."}))
		refused(t, agent, "update_items", change(object{"description": "Without it."}), "would lose them")
		mustUse(t, agent, "update_items", change(object{"add_to_description": "`#" + other + "` https://example.test/#" + other + " " + other + " #" + hidden + " #" + harness.Project + "-9999 " + link}))
		if got, want := stored(), "Right after "+link+".\n\n`#"+other+"` https://example.test/#"+other+" "+other+" #"+hidden+" #"+harness.Project+"-9999 "+link; got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "See #" + other})
		if got := string(people.Member.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+id+"/comments").Want(200).Body); !strings.Contains(got, "See "+link) {
			t.Error(got)
		}
		made := mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Notes", "description": "For #" + other}}})
		if got := mustUse(t, agent, "get_item", object{"key": regexp.MustCompile(harness.Project + `-\d+`).FindString(made)}); !strings.Contains(got, "For #"+other) {
			t.Error(got)
		}
	})

	t.Run("a parent is set, changed and removed", func(t *testing.T) {
		mustUse(t, agent, "update_items", change(object{"parent": other}))
		if got := links(key); !strings.HasPrefix(got, "Parent "+other) {
			t.Error(got)
		}
		refused(t, agent, "update_items", object{"changes": []object{{"key": other, "parent": key}}}, "can't be the parent")
		refused(t, agent, "update_items", change(object{"parent": key}), "can't be the parent")
		mustUse(t, agent, "update_items", change(object{"parent": third}))
		if got := links(key); !strings.HasPrefix(got, "Parent "+third) || strings.Contains(got, other) {
			t.Error(got)
		}
		refused(t, agent, "update_items", change(object{"parent": third}), "Nothing would change")
		mustUse(t, agent, "update_items", change(object{"parent": ""}))
		if got := links(key); got != "" {
			t.Error(got)
		}
	})

	t.Run("relations are added and removed", func(t *testing.T) {
		relation := func(kind, key string) []object { return []object{{"kind": kind, "key": key}} }
		for kind, seen := range map[string][2]string{"blocks": {"Blocks", "Blocked by"}, "blocked_by": {"Blocked by", "Blocks"},
			"implements": {"Implements", "Implemented by"}, "implemented_by": {"Implemented by", "Implements"},
			"related": {"Related to", "Related to"}, "duplicate": {"Duplicate link with", "Duplicate link with"}} {
			mustUse(t, agent, "update_items", change(object{"add_relations": relation(kind, other)}))
			if got := links(key); !strings.HasPrefix(got, seen[0]+" "+other) {
				t.Errorf("%s: %s", kind, got)
			}
			if got := links(other); !strings.HasPrefix(got, seen[1]+" "+key) {
				t.Errorf("%s, from the other side: %s", kind, got)
			}
			refused(t, agent, "update_items", change(object{"add_relations": relation(kind, other)}), "Nothing would change")
			mustUse(t, agent, "update_items", change(object{"remove_relations": relation(kind, other)}))
			if got := links(key); got != "" {
				t.Errorf("%s stayed: %s", kind, got)
			}
		}
		mustUse(t, agent, "update_items", change(object{"add_relations": []object{{"kind": "blocks", "key": other}, {"kind": "related", "key": third}}, "parent": third, "priority": "high"}))
		if got := links(key); strings.Count(got, "\n") != 2 {
			t.Error(got)
		}
	})

	t.Run("new work items are created with their relations", func(t *testing.T) {
		made := mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "First", "relations": []object{{"kind": "blocks", "key": third}}},
			{"title": "Second"}, {"title": "Third", "relations": []object{{"kind": "related", "key": "item 2"}, {"kind": "blocked_by", "key": "item 1"}}}}})
		keys := regexp.MustCompile(`(?m)^`+harness.Project+`-\d+`).FindAllString(made, -1)
		if len(keys) != 3 {
			t.Fatal(made)
		}
		if got := links(keys[0]); !strings.Contains(got, "Blocks "+third) || !strings.Contains(got, "Blocks "+keys[2]) {
			t.Error(got)
		}
		if got := links(keys[2]); !strings.Contains(got, "Related to "+keys[1]) || !strings.Contains(got, "Blocked by "+keys[0]) {
			t.Error(got)
		}
		refused(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "No", "relations": []object{{"kind": "blocks", "key": hidden}}}}}, "Not found")
	})

	t.Run("a duplicate is closed with its link and label", func(t *testing.T) {
		made := mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Again"}, {"title": "Original"}}})
		keys := regexp.MustCompile(`(?m)^`+harness.Project+`-\d+`).FindAllString(made, -1)
		of := func(key, original string) object {
			return object{"changes": []object{{"key": key, "add_relations": []object{{"kind": "duplicate_of", "key": original}}}}}
		}
		mustUse(t, agent, "update_items", of(keys[0], keys[1]))
		if got := mustUse(t, agent, "get_item", object{"key": keys[0]}); !strings.Contains(got, "Duplicate of "+keys[1]) || !strings.Contains(got, "Labels: Duplicate") || !strings.Contains(got, "Cancelled") {
			t.Error(got)
		}
		if got := links(keys[1]); !strings.HasPrefix(got, "Has duplicate "+keys[0]) {
			t.Error(got)
		}
		refused(t, agent, "update_items", of(keys[0], keys[1]), "Nothing would change")
		refused(t, agent, "update_items", of(other, keys[0]), "itself closed as a duplicate of "+keys[1])
		refused(t, agent, "update_items", of(other, hidden), "Not found")
		refused(t, agent, "update_items", object{"changes": []object{{"key": keys[0], "remove_relations": []object{{"kind": "duplicate_of", "key": keys[1]}}}}}, "stays while")
		// Reopened, the link can go, and either side names it.
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": keys[0], "status": "Backlog"}}})
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": keys[0], "remove_relations": []object{{"kind": "duplicate_of", "key": keys[1]}}}}})
		if got := links(keys[0]); got != "" {
			t.Error(got)
		}
	})

	t.Run("what is not possible saves nothing", func(t *testing.T) {
		before := mustUse(t, agent, "get_item", object{"key": key})
		for _, one := range []struct {
			fields object
			says   string
		}{
			{object{"parent": hidden}, "Not found"},
			{object{"add_relations": []object{{"kind": "blocks", "key": hidden}}}, "Not found"},
			{object{"remove_relations": []object{{"kind": "blocks", "key": hidden}}}, "no relation"},
			{object{"remove_relations": []object{{"kind": "blocked_by", "key": other}}}, "no relation"},
			{object{"add_relations": []object{{"kind": "related", "key": key}}}, "itself"},
			{object{"add_relations": []object{{"kind": "parent", "key": other}}}, "kinds of relation"},
		} {
			one.fields["priority"] = "low"
			refused(t, agent, "update_items", change(one.fields), one.says)
		}
		if after := mustUse(t, agent, "get_item", object{"key": key}); after != before {
			t.Errorf("something was saved: %s", after)
		}
	})

	t.Run("another project: links and relations, but no parent", func(t *testing.T) {
		for project, role := range map[string]string{"OTH": "member", "SEE": "viewer"} {
			people.Owner.Post(t, "/api/v1/projects", object{"key": project, "name": project}).Want(201)
			people.Owner.Post(t, "/api/v1/projects/"+project+"/members", object{"email": "member@example.test", "role": role}).Want(204)
		}
		far, farID := add(people.Owner, "OTH", "Elsewhere")
		seen, seenID := add(people.Owner, "SEE", "Only to read")
		mustUse(t, agent, "comment_on_item", object{"key": key, "comment": "#" + far + " #" + seen})
		if got := string(people.Member.Get(t, "/api/v1/projects/"+harness.Project+"/items/"+id+"/comments").Want(200).Body); !strings.Contains(got, "[#"+far+"](item:"+farID+") [#"+seen+"](item:"+seenID+")") {
			t.Error(got)
		}
		mustUse(t, agent, "update_items", change(object{"add_relations": []object{{"kind": "blocked_by", "key": far}}}))
		if got := links(key); !strings.Contains(got, "Blocked by "+far) {
			t.Error(got)
		}
		mustUse(t, agent, "update_items", change(object{"remove_relations": []object{{"kind": "blocked_by", "key": far}}}))
		refused(t, agent, "update_items", change(object{"add_relations": []object{{"kind": "blocked_by", "key": seen}}}), "cannot change work in SEE")

		before := links(key)
		refused(t, agent, "update_items", change(object{"parent": far}), "same project")
		refused(t, agent, "update_items", change(object{"parent": seen}), "cannot change work in SEE")
		refused(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "No", "parent": far}}}, "same project")
		people.Member.Post(t, "/api/v1/projects/"+harness.Project+"/items/"+id+"/parent", object{"parentId": farID}).Want(404)
		people.Member.Post(t, "/api/v1/projects/OTH/items/"+farID+"/parent", object{"parentId": id}).Want(404)
		if after := links(key); after != before {
			t.Errorf("the parent changed: %s", after)
		}

		// An item that moves away leaves its parent behind, and takes its own sub-items along.
		made := regexp.MustCompile(harness.Project + `-\d+`).FindString(mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Moves", "parent": key}}}))
		mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Moves along", "parent": made}}})
		moved := regexp.MustCompile(`OTH-\d+`).FindString(mustUse(t, agent, "move_item", object{"key": made, "project": "OTH"}))
		if got := links(moved); !strings.HasPrefix(got, "Sub-item OTH-") || strings.Contains(got, "Parent") {
			t.Error(got)
		}
		refused(t, agent, "update_items", object{"changes": []object{{"key": moved, "parent": key}}}, "same project")
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": moved, "parent": far}}})
	})
}
