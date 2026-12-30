//go:build e2e

package items

import (
	"strings"
	"testing"

	"kam/test/harness"
)

// TestNoEmails works with an item as its members and viewers do: assigning, mentioning, commenting and moving. None of
// the answers carries anyone's email; only those who manage members see them, in the members list.
func TestNoEmails(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	project := "/api/v1/projects/" + harness.Project
	var b board
	people.Member.Get(t, project+"/board").Want(200).JSON(&b)
	var member, admin string
	for _, p := range b.People {
		switch p.Name {
		case "Max Member":
			member = p.ID
		case "Ada Admin":
			admin = p.ID
		}
	}
	if member == "" || admin == "" {
		t.Fatalf("the board's people: %+v", b.People)
	}
	var made struct{ ID string }
	people.Member.Post(t, project+"/items", map[string]any{"title": "Who is who", "stateId": b.States[0].ID}).Want(201).JSON(&made)
	item := project + "/items/" + made.ID
	people.Member.Post(t, item+"/assignees", map[string]any{"personId": member, "selected": true}).Want(204)
	people.Member.Post(t, item+"/comments", map[string]any{"body": "Look, [@Ada Admin](person:" + admin + ")"}).Want(201)
	// A project of the member's own, to move the item to.
	people.Member.Post(t, "/api/v1/projects", map[string]string{"key": "MAIL", "name": "Mail"}).Want(201)

	noEmail := func(t *testing.T, who *harness.Client, path string) {
		t.Helper()
		if body := string(who.Get(t, path).Want(200).Body); strings.Contains(body, "@example.test") {
			t.Errorf("%s gets an email from %s: %s", who.Name, path, body)
		}
	}
	for _, who := range []*harness.Client{people.Member, people.Viewer} {
		t.Run(who.Name+" gets no emails", func(t *testing.T) {
			for _, path := range []string{project + "/board", item, item + "/comments", item + "/activities", "/api/v1/wiki", "/api/v1/pilot/mentionable-people"} {
				noEmail(t, who, path)
			}
		})
	}
	t.Run("the move dialog names the people of the target without emails", func(t *testing.T) {
		noEmail(t, people.Member, item+"/move-options?to=MAIL")
	})
	t.Run("those who manage members still see them", func(t *testing.T) {
		if body := string(people.Admin.Get(t, project+"/members").Want(200).Body); !strings.Contains(body, "member@example.test") {
			t.Errorf("the admin doesn't see the members' emails: %s", body)
		}
	})
}
