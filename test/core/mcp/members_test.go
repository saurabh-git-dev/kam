//go:build e2e

package mcp

import (
	"regexp"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestMembers mentions and assigns people as an agent does, also when two members have the same name.
func TestMembers(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	mayConnect(t, people.Owner, people.Member, people.Outsider)
	token := connect(t, env, people.Member, []string{"project.read", "items.write", "comments.write"})
	agent := env.NewClient("agent").WithToken(token)
	members := "/api/v1/projects/" + harness.Project + "/members"
	for _, email := range []string{"alex@example.test", "alex.two@example.test"} {
		people.Admin.Post(t, "/api/settings/people", map[string]string{"name": "Alex Ri", "email": email, "role": "member"}).Want(201)
		people.Admin.Post(t, members, map[string]string{"email": email, "role": "member"}).Want(204)
	}

	list := mustUse(t, agent, "list_members", object{"project": harness.Project})
	ids := func(name string) []string {
		var found []string
		for _, one := range regexp.MustCompile(`(?m)^`+name+` · ID (\S+)$`).FindAllStringSubmatch(list, -1) {
			found = append(found, one[1])
		}
		return found
	}
	alex, ada, vic := ids("Alex Ri"), ids("Ada Admin")[0], ids("Vic Viewer")[0]
	if len(alex) != 2 || alex[0] == alex[1] || strings.Contains(list, "@") || strings.Contains(list, "Oz Outsider") {
		t.Fatal(list)
	}
	// Someone with another project only.
	people.Admin.Post(t, "/api/v1/projects", map[string]string{"key": "OUT", "name": "Outside"}).Want(201)
	people.Admin.Post(t, "/api/v1/projects/OUT/members", map[string]string{"email": "outsider@example.test", "role": "member"}).Want(204)
	stranger := env.NewClient("stranger").WithToken(connect(t, env, people.Outsider, []string{"project.read"}))
	refused(t, stranger, "list_members", object{"project": harness.Project}, "Not found")
	var outsider struct{ ID string }
	people.Outsider.Get(t, "/api/me").Want(200).JSON(&outsider)

	key := regexp.MustCompile(harness.Project + `-\d+`).FindString(mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Talk", "description": "Ask @Vic Viewer"}}}))
	var id string
	for _, item := range people.Member.Get(t, "/api/v1/projects/"+harness.Project+"/board").Want(200).Map()["items"].([]any) {
		id = item.(map[string]any)["id"].(string)
	}
	item := "/api/v1/projects/" + harness.Project + "/items/" + id
	link := func(name, id string) string { return "[@" + name + "](person:" + id + ")" }
	comments := func() string { return string(people.Member.Get(t, item+"/comments").Want(200).Body) }

	t.Run("what becomes a mention, and what stays text", func(t *testing.T) {
		for _, one := range [][2]string{
			{link("Ada Admin", ada), ""},
			{link("Alex Ri", alex[1]), ""},
			{"Hello @Ada Admin, look", "Hello " + link("Ada Admin", ada) + ", look"},
			{"Hello @ada admin", "Hello " + link("Ada Admin", ada)},
			{"Alex Ri from Acme", ""},
			{"max@Ada Admin.test and name@example.com", ""},
			{"`@Alex Ri` and `" + link("Nobody", "5") + "`", ""},
		} {
			if one[1] == "" {
				one[1] = one[0]
			}
			mustUse(t, agent, "comment_on_item", object{"key": key, "comment": one[0]})
			if got := comments(); !strings.Contains(got, `"`+one[1]+`"`) {
				t.Errorf("%q should be saved as %q: %s", one[0], one[1], got)
			}
		}
		var inbox string
		harness.Eventually(t, func() bool {
			inbox = string(people.Admin.Get(t, "/api/v1/inbox/entries").Want(200).Body)
			return strings.Contains(inbox, "Hello @Ada Admin, look")
		})
		if !strings.Contains(inbox, "Hello @Ada Admin, look") {
			t.Errorf("nobody was told: %s", inbox)
		}
	})

	t.Run("what is refused, and saves nothing", func(t *testing.T) {
		before := comments()
		for text, says := range map[string]string{
			"@Alex Ri please":                        "2 members of " + harness.Project,
			link("Ada Admin", vic):                   "belongs to another member",
			link("Oz Outsider", outsider.ID):         "no member with the ID",
			link("Ada Admin", "5"):                   "no member with the ID",
			link("Ada Admin", ada) + " and @alex ri": "list_members",
			"@Priya from Acme":                       "No member of " + harness.Project + " is called `@Priya`",
			"Ask @ada.":                              "`@ada` mentions no one: it isn't a member's full name. In " + harness.Project + ", Ada Admin matches. To mention them, write [@Ada Admin](person:" + ada + ")",
			"@Alex, look":                            "it could be Alex Ri (ID ",
			"@ada and @zz":                           "2 names mention no one. Nothing was saved.",
		} {
			refused(t, agent, "comment_on_item", object{"key": key, "comment": text}, says)
			refused(t, agent, "update_items", object{"changes": []object{{"key": key, "add_to_description": text}}}, says)
			refused(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "No", "description": text}}}, says)
		}
		if after := comments(); after != before {
			t.Error("a refused comment was saved")
		}
	})

	t.Run("a mention that is there already stays", func(t *testing.T) {
		people.Admin.Post(t, members+"/remove", map[string]string{"email": "viewer@example.test"}).Want(204)
		text := "Ask " + link("Vic Viewer", vic) + " today"
		mustUse(t, agent, "update_items", object{"changes": []object{{"key": key, "description": text}}})
		if got := people.Member.Get(t, item).Want(200).Map()["description"].(map[string]any)["text"]; got != text {
			t.Error(got)
		}
		refused(t, agent, "comment_on_item", object{"key": key, "comment": link("Vic Viewer", vic)}, "no member with the ID")
	})

	t.Run("assignees by ID, or by a name that one member has", func(t *testing.T) {
		assign := func(field string, who ...string) object {
			return object{"changes": []object{{"key": key, field: who}}}
		}
		mustUse(t, agent, "update_items", assign("add_assignees", alex[1], "Ada Admin"))
		assigned := func() string { return string(people.Member.Get(t, item).Want(200).Body) }
		if got := assigned(); !strings.Contains(got, alex[1]) || strings.Contains(got, alex[0]) || !strings.Contains(got, ada) {
			t.Error(got)
		}
		mustUse(t, agent, "update_items", assign("remove_assignees", alex[1]))
		if got := assigned(); strings.Contains(got, alex[1]) || !strings.Contains(got, ada) {
			t.Error(got)
		}
		mustUse(t, agent, "create_items", object{"project": harness.Project, "items": []object{{"title": "Slides", "assignees": []string{alex[0]}}}})
		refused(t, agent, "update_items", assign("add_assignees", "Alex Ri"), "list_members")
		refused(t, agent, "update_items", assign("add_assignees", "Priya"), "is called")
		refused(t, agent, "update_items", assign("add_assignees", outsider.ID), "is called")
	})
}
