//go:build e2e

package mcp

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestMemories keeps an agent to what Pilot remembers for the connected person, and to the switches.
func TestMemories(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	reader := env.NewClient("reader").WithToken(connect(t, env, people.Admin, []string{"project.read", "memories.read"}))
	agent := env.NewClient("agent").WithToken(connect(t, env, people.Admin, []string{"memories.read", "memories.write"}))

	var names []string
	for _, one := range tools(t, reader) {
		names = append(names, one.Name)
	}
	if !slices.Contains(names, "list_memories") || slices.Contains(names, "save_memory") {
		t.Fatalf("a reading connection has %v", names)
	}
	made := mustUse(t, agent, "save_memory", object{"text": "Write release notes in British English", "project": "nope"})
	id := regexp.MustCompile(`[0-9a-f-]{36}`).FindString(made)
	if id == "" {
		t.Fatalf("no ID: %s", made)
	}
	refused(t, agent, "save_memory", object{"text": strings.Repeat("x", 501)}, "1 to 500")
	if got := mustUse(t, reader, "list_memories", object{"query": "british"}); !strings.Contains(got, id) || !strings.Contains(got, "release notes") {
		t.Fatalf("the list: %s", got)
	}

	// The Memory page shows it as learned from a connected app, and keeps another person's apart.
	var page struct {
		On    bool
		Count int
		Items []struct{ ID, Text, Learned string }
	}
	people.Admin.Get(t, "/api/v1/pilot/memories").Want(200).JSON(&page)
	if !page.On || page.Count != 1 || page.Items[0].Learned != "A connected app" {
		t.Fatalf("the page: %+v", page)
	}
	var theirs struct{ ID string }
	people.Owner.Post(t, "/api/v1/pilot/memories", object{"text": "Owner's own"}).Want(201).JSON(&theirs)
	refused(t, agent, "remove_memory", object{"id": theirs.ID}, "Not found")
	people.Admin.Post(t, "/api/v1/pilot/memories/"+theirs.ID, object{"text": "Mine now"}).Want(404)
	if got := mustUse(t, reader, "list_memories", object{}); strings.Contains(got, "Owner's own") {
		t.Fatalf("another person's memory: %s", got)
	}

	// The person's own switch stops the tools; what is remembered stays.
	people.Admin.Post(t, "/api/v1/pilot/memories/switch", object{"on": false}).Want(204)
	refused(t, agent, "save_memory", object{"text": "More"}, "turned off")
	people.Admin.Post(t, "/api/v1/pilot/memories/switch", object{"on": true}).Want(204)
	if got := mustUse(t, agent, "remove_memory", object{"id": id}); !strings.Contains(got, "Forgotten") {
		t.Fatalf("removing: %s", got)
	}
	people.Admin.Get(t, "/api/v1/pilot/memories").Want(200).JSON(&page)
	if page.Count != 0 {
		t.Fatalf("still remembered: %+v", page)
	}
}
