//go:build e2e

package mcp

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestReminders keeps an agent to the person's own reminders, and to what the connection allows.
func TestReminders(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	reader := env.NewClient("reader").WithToken(connect(t, env, people.Admin, []string{"project.read", "reminders.read"}))
	agent := env.NewClient("agent").WithToken(connect(t, env, people.Admin, []string{"reminders.read", "reminders.write"}))

	names := func(agent *harness.Client) (out []string) {
		for _, one := range tools(t, agent) {
			out = append(out, one.Name)
		}
		return out
	}
	if got := names(reader); !slices.Contains(got, "list_reminders") || slices.Contains(got, "create_reminder") {
		t.Fatalf("a reading connection has %v", got)
	}
	if got := names(agent); !slices.Contains(got, "create_reminder") || slices.Contains(got, "search_items") {
		t.Fatalf("a reminders connection has %v", got)
	}
	result, _ := call(t, agent, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`).Want(200).Map()["result"].(map[string]any)
	if about, _ := result["instructions"].(string); !strings.Contains(about, "undone for 90 days") {
		t.Errorf("the server's text does not say that removing can be undone: %v", result)
	}
	if code := errorCode(t, call(t, reader, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_reminder","arguments":{}}}`)); code != -32602 {
		t.Errorf("a reading connection created a reminder: %v", code)
	}

	made := mustUse(t, agent, "create_reminder", object{"kind": "note", "title": "Stand-up notes", "body": "Write them",
		"schedule": object{"kind": "week", "days": []int{1, 2, 3, 4, 5}, "at": "09:00"}})
	if !strings.Contains(made, "Weekdays at 09:00") || !strings.Contains(made, "Next run:") {
		t.Fatalf("the answer does not say what was made: %s", made)
	}
	id := regexp.MustCompile(`[0-9a-f-]{36}`).FindString(made)
	refused(t, agent, "create_reminder", object{"kind": "note", "title": "Bad", "body": "x", "schedule": object{"kind": "week", "days": []int{7}, "at": "09:00"}}, "day")
	refused(t, agent, "edit_reminder", object{"id": id, "kind": "pilot"}, "kind")
	// An agent asks from nowhere a reminder can be posted for everyone.
	refused(t, agent, "edit_reminder", object{"id": id, "post_here": true}, "Nothing can be posted")

	// Another person's reminder is not found, whatever the agent does with it.
	var theirs struct{ ID string }
	people.Owner.Post(t, "/api/v1/reminders", object{"kind": "note", "title": "Owner's own", "body": "Private", "schedule": object{"kind": "day", "at": "08:00"}}).Want(201).JSON(&theirs)
	refused(t, agent, "edit_reminder", object{"id": theirs.ID, "title": "Mine now"}, "Not found")
	refused(t, agent, "remove_reminder", object{"id": theirs.ID}, "Not found")
	refused(t, agent, "restore_reminder", object{"id": theirs.ID}, "Not found")
	if got := mustUse(t, agent, "list_reminders", object{}); strings.Contains(got, "Owner's own") || !strings.Contains(got, "Stand-up notes") {
		t.Fatalf("the list: %s", got)
	}

	if got := mustUse(t, agent, "edit_reminder", object{"id": id, "paused": true}); !strings.Contains(got, "Paused") {
		t.Errorf("not paused: %s", got)
	}
	if got := mustUse(t, agent, "remove_reminder", object{"id": id}); !strings.Contains(got, "restored for 90 days") {
		t.Errorf("removing: %s", got)
	}
	if got := mustUse(t, agent, "list_reminders", object{"removed": true}); !strings.Contains(got, "Stand-up notes") {
		t.Errorf("the removed list: %s", got)
	}
	mustUse(t, agent, "restore_reminder", object{"id": id})
	if got := mustUse(t, reader, "list_reminders", object{}); !strings.Contains(got, "Stand-up notes") {
		t.Errorf("not restored: %s", got)
	}
}
