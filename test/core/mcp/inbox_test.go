//go:build e2e

package mcp

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"kam/test/harness"
)

// TestInbox lets every connection read the person's own inbox, each kind only with its own right, and never mark it.
func TestInbox(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	allowMCP(t, people.Owner)
	var me, item struct {
		ID string `json:"id"`
	}
	people.Admin.Get(t, "/api/me").Want(200).JSON(&me)
	var b struct {
		States []struct {
			ID string `json:"id"`
		} `json:"states"`
	}
	project := "/api/v1/projects/" + harness.Project
	people.Owner.Get(t, project+"/board").Want(200).JSON(&b)
	people.Owner.Post(t, project+"/items", map[string]string{"title": "Inbox work", "stateId": b.States[0].ID}).Want(201).JSON(&item)
	people.Owner.Post(t, project+"/items/"+item.ID+"/assignees", map[string]any{"personId": me.ID, "selected": true}).Want(204)
	var reminder struct {
		ID string `json:"id"`
	}
	people.Admin.Post(t, "/api/v1/reminders", map[string]any{"kind": "note", "title": "Stretch", "body": "Stand up", "schedule": map[string]any{"kind": "day", "at": "08:00"}}).Want(201).JSON(&reminder)
	people.Admin.Post(t, "/api/v1/reminders/"+reminder.ID+"/run", nil).Want(200)
	unread := func() int64 {
		var got struct {
			Unread int64 `json:"unread"`
		}
		people.Admin.Get(t, "/api/v1/inbox/unread").Want(200).JSON(&got)
		return got.Unread
	}
	harness.Eventually(t, func() bool { return unread() >= 2 })

	both := env.NewClient("both").WithToken(connect(t, env, people.Admin, []string{"project.read", "reminders.read"}))
	work := env.NewClient("work").WithToken(connect(t, env, people.Admin, []string{"project.read"}))
	wiki := env.NewClient("wiki").WithToken(connect(t, env, people.Admin, []string{"wiki.read"}))
	for _, agent := range []*harness.Client{both, work, wiki} {
		if !slices.ContainsFunc(tools(t, agent), func(one tool) bool { return one.Name == "list_inbox" }) {
			t.Fatal("list_inbox is not offered to every connection")
		}
	}
	result, _ := call(t, both, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`).Want(200).Map()["result"].(map[string]any)
	if about, _ := result["instructions"].(string); !strings.Contains(about, "list_inbox") {
		t.Errorf("the server's text does not mention the inbox: %v", result)
	}

	// Each kind is a line, the two pages together hold both.
	got := mustUse(t, both, "list_inbox", object{"limit": 1})
	if !strings.Contains(got, "More: call again with cursor=") {
		t.Fatalf("the first page: %s", got)
	}
	cursor := regexp.MustCompile(`cursor=(\S+)\.`).FindStringSubmatch(got)[1]
	got += mustUse(t, both, "list_inbox", object{"limit": 1, "cursor": cursor})
	if !strings.Contains(got, "unread · reminder: Stretch · Stand up") || !strings.Contains(got, "unread · item: "+harness.Project+"-1 Inbox work") {
		t.Fatalf("the two pages: %s", got)
	}
	refused(t, both, "list_inbox", object{"cursor": "not ours"}, "cursor")
	if got := mustUse(t, work, "list_inbox", object{}); !strings.Contains(got, "Inbox work") || strings.Contains(got, "Stretch") {
		t.Fatalf("without reminders.read: %s", got)
	}
	if got := mustUse(t, wiki, "list_inbox", object{}); got != "Nothing here.\n" {
		t.Fatalf("without either right: %s", got)
	}
	if n := unread(); n < 2 {
		t.Fatalf("reading the inbox marked it: %d unread", n)
	}
}
