//go:build e2e

// Package inbox tests the inbox end to end: reading its unread entries on their own, and marking all of them read at
// once. Each person reads and marks only their own.
package inbox

import (
	"testing"

	"kam/test/harness"
)

const project = "/api/v1/projects/" + harness.Project

type entries struct {
	Items []struct {
		ActivityID int64 `json:"activityId"`
		Seen       bool  `json:"seen"`
	} `json:"items"`
}

func TestReadAll(t *testing.T) {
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
	unread := func(c *harness.Client) int {
		t.Helper()
		var got entries
		c.Get(t, "/api/v1/inbox?unread=1").Want(200).JSON(&got)
		for _, one := range got.Items {
			if one.Seen {
				t.Fatalf("the unread list holds a read entry: %+v", got.Items)
			}
		}
		return len(got.Items)
	}
	for _, title := range []string{"One", "Two", "Three"} {
		people.Admin.Post(t, project+"/items", map[string]string{"title": title, "stateId": b.States[0].ID}).Want(201).JSON(&item)
		people.Admin.Post(t, project+"/items/"+item.ID+"/assignees", map[string]any{"personId": me.ID, "selected": true}).Want(204)
	}
	harness.Eventually(t, func() bool { return unread(people.Member) >= 3 })
	if n := unread(people.Member); n < 3 {
		t.Fatalf("%d unread entries, want the 3 assignments", n)
	}

	// Someone else marking all of theirs read leaves the member's inbox alone.
	people.Outsider.Post(t, "/api/v1/inbox/read-all", nil).Want(204)
	people.Viewer.Post(t, "/api/v1/inbox/read-all", nil).Want(204)
	if n := unread(people.Member); n < 3 {
		t.Fatalf("another person's read-all marked the member's entries: %d left", n)
	}
	env.NewClient("anyone").Post(t, "/api/v1/inbox/read-all", nil).Want(401)
	env.NewClient("anyone").Get(t, "/api/v1/inbox?unread=1").Want(401)

	people.Member.Post(t, "/api/v1/inbox/read-all", nil).Want(204)
	if n := unread(people.Member); n != 0 {
		t.Fatalf("%d entries unread after marking all read", n)
	}
	var all entries
	people.Member.Get(t, "/api/v1/inbox").Want(200).JSON(&all)
	if len(all.Items) < 3 {
		t.Fatalf("the read entries are gone from the inbox: %+v", all.Items)
	}
	for _, one := range all.Items {
		if !one.Seen {
			t.Fatalf("an entry stayed unread: %+v", all.Items)
		}
	}
	// With nothing left unread it still answers 204.
	people.Member.Post(t, "/api/v1/inbox/read-all", nil).Want(204)
}
