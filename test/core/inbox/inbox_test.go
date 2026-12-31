//go:build e2e

// Package inbox tests the inbox end to end: one list of every kind of entry in pages, its unread count, marking entries
// read by id and all of them at once. Each person reads and marks only their own.
package inbox

import (
	"net/url"
	"testing"

	"kam/test/harness"
)

const project = "/api/v1/projects/" + harness.Project

type entry struct {
	ID     int64          `json:"id"`
	Kind   string         `json:"kind"`
	At     string         `json:"at"`
	Seen   bool           `json:"seen"`
	Title  string         `json:"title"`
	Group  string         `json:"group"`
	Detail map[string]any `json:"detail"`
}

type entries struct {
	Items []entry `json:"items"`
	Next  string  `json:"next"`
}

func TestInbox(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	var me, item struct {
		ID string `json:"id"`
	}
	people.Member.Get(t, "/api/me").Want(200).JSON(&me)
	var b struct {
		States []struct {
			ID string `json:"id"`
		} `json:"states"`
	}
	people.Admin.Get(t, project+"/board").Want(200).JSON(&b)
	list := func(c *harness.Client, query string) entries {
		t.Helper()
		var got entries
		c.Get(t, "/api/v1/inbox/entries"+query).Want(200).JSON(&got)
		return got
	}
	unread := func(c *harness.Client) int64 {
		t.Helper()
		var got struct {
			Unread int64 `json:"unread"`
		}
		c.Get(t, "/api/v1/inbox/unread").Want(200).JSON(&got)
		return got.Unread
	}
	for _, title := range []string{"One", "Two", "Three"} {
		people.Admin.Post(t, project+"/items", map[string]string{"title": title, "stateId": b.States[0].ID}).Want(201).JSON(&item)
		people.Admin.Post(t, project+"/items/"+item.ID+"/assignees", map[string]any{"personId": me.ID, "selected": true}).Want(204)
	}
	harness.Eventually(t, func() bool { return unread(people.Member) >= 3 })
	// A reminder of the member's own runs now: its run joins the same list.
	var reminder struct {
		ID string `json:"id"`
	}
	people.Member.Post(t, "/api/v1/reminders", map[string]any{"kind": "note", "title": "Stretch", "body": "Stand up", "schedule": map[string]any{"kind": "day", "at": "08:00"}}).Want(201).JSON(&reminder)
	people.Member.Post(t, "/api/v1/reminders/"+reminder.ID+"/run", nil).Want(200)
	harness.Eventually(t, func() bool { return unread(people.Member) >= 4 })

	// Page by page, one entry at a time, every entry comes once, newest first, the run first of all.
	var all []entry
	cursor := ""
	for range 10 {
		page := list(people.Member, "?limit=1&cursor="+url.QueryEscape(cursor))
		all = append(all, page.Items...)
		if cursor = page.Next; cursor == "" {
			break
		}
	}
	if len(all) != 4 || all[0].Kind != "reminder" || all[0].Title != "Stretch" || all[0].Detail["runId"] == nil {
		t.Fatalf("the inbox: %+v", all)
	}
	seen := map[int64]bool{}
	for i, one := range all {
		if seen[one.ID] || i > 0 && one.At > all[i-1].At {
			t.Fatalf("not newest first, or twice: %+v", all)
		}
		seen[one.ID] = true
		if i > 0 && (one.Kind != "item" || one.Group == "" || one.Detail["projectKey"] != harness.Project) {
			t.Fatalf("an item entry: %+v", one)
		}
	}
	people.Member.Get(t, "/api/v1/inbox/entries?cursor=bm90IG91cnM").Want(400)
	people.Member.Get(t, "/api/v1/inbox/entries?limit=0").Want(400)
	people.Member.Get(t, "/api/v1/inbox/entries?limit=101").Want(400)

	// Read and unread by entry id, the person's own only.
	ids := []int64{all[0].ID, all[1].ID}
	people.Admin.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": ids, "seen": true}).Want(404)
	people.Member.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": []int64{}, "seen": true}).Want(422)
	people.Member.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": ids, "seen": true}).Want(204)
	if n := unread(people.Member); n != 2 {
		t.Fatalf("%d unread after reading 2 of 4", n)
	}
	if got := list(people.Member, "?unread=1"); len(got.Items) != 2 || got.Items[0].Seen {
		t.Fatalf("the unread list: %+v", got.Items)
	}
	people.Member.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": ids[:1], "seen": false}).Want(204)
	if n := unread(people.Member); n != 3 {
		t.Fatalf("%d unread after marking one unread again", n)
	}

	// Someone else marking all of theirs read leaves the member's inbox alone.
	people.Outsider.Post(t, "/api/v1/inbox/entries/read-all", nil).Want(204)
	people.Viewer.Post(t, "/api/v1/inbox/entries/read-all", nil).Want(204)
	if n := unread(people.Member); n != 3 {
		t.Fatalf("another person's read-all marked the member's entries: %d left", n)
	}
	anyone := env.NewClient("anyone")
	anyone.Post(t, "/api/v1/inbox/entries/read-all", nil).Want(401)
	anyone.Get(t, "/api/v1/inbox/entries?unread=1").Want(401)
	anyone.Get(t, "/api/v1/inbox/unread").Want(401)
	anyone.Post(t, "/api/v1/inbox/entries/seen", map[string]any{"ids": ids, "seen": true}).Want(401)

	people.Member.Post(t, "/api/v1/inbox/entries/read-all", nil).Want(204)
	if n := unread(people.Member); n != 0 {
		t.Fatalf("%d entries unread after marking all read", n)
	}
	if got := list(people.Member, ""); len(got.Items) != 4 {
		t.Fatalf("the read entries are gone from the inbox: %+v", got.Items)
	} else {
		for _, one := range got.Items {
			if !one.Seen {
				t.Fatalf("an entry stayed unread: %+v", got.Items)
			}
		}
	}
	// With nothing left unread it still answers 204.
	people.Member.Post(t, "/api/v1/inbox/entries/read-all", nil).Want(204)
}
