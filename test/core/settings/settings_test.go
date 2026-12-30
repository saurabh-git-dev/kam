//go:build e2e

// Package settings tests the settings of this Instance: roles, people and their invitations, the sign-in rules and the
// name. Each part is tried by who may change it and by who may not.
package settings

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"kam/test/harness"
)

type role struct {
	Kind        string   `json:"kind"`
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	About       string   `json:"about"`
	Permissions []string `json:"permissions"`
}

type person struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Active bool   `json:"active"`
}

func roles(t *testing.T, c *harness.Client) []role {
	t.Helper()
	var page struct {
		Items []role `json:"items"`
	}
	c.Get(t, "/api/settings/roles").Want(200).JSON(&page)
	return page.Items
}

func peopleList(t *testing.T, c *harness.Client) []person {
	t.Helper()
	var page struct {
		Items []person `json:"items"`
	}
	c.Get(t, "/api/settings/people").Want(200).JSON(&page)
	return page.Items
}

func find(t *testing.T, c *harness.Client, email string) person {
	t.Helper()
	for _, one := range peopleList(t, c) {
		if one.Email == email {
			return one
		}
	}
	t.Fatalf("%s is not in the people list", email)
	return person{}
}

func mustJSON(v any) []byte {
	raw, _ := json.Marshal(v)
	return raw
}

func TestSettings(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	readers := map[string]*harness.Client{"member": people.Member, "viewer": people.Viewer, "outsider": people.Outsider}

	t.Run("everyone signed in reads the roles, and nobody else does", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Admin, people.Viewer} {
			got := roles(t, c)
			if !slices.ContainsFunc(got, func(r role) bool { return r.Kind == "instance" && r.ID == "member" }) {
				t.Errorf("%s doesn't see the Member role: %+v", c.Name, got)
			}
		}
		env.NewClient("anyone").Get(t, "/api/settings/roles").Want(401)
	})

	var custom string
	t.Run("an admin adds a role with rights they have themselves", func(t *testing.T) {
		var made struct {
			ID string `json:"id"`
		}
		people.Admin.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Historian", "about": "Reads the history", "permissions": []string{"wiki.read", "history.read"}}).Want(200).JSON(&made)
		custom = made.ID
		i := slices.IndexFunc(roles(t, people.Member), func(r role) bool { return r.ID == custom })
		if i < 0 {
			t.Fatalf("the new role %q is not listed", custom)
		}
	})

	t.Run("an admin can't make a role that allows more than they may", func(t *testing.T) {
		// The admin role lacks people.delete, and nobody may hand out what they can't do.
		people.Admin.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Deleter", "permissions": []string{"people.delete"}}).Want(409)
	})

	t.Run("a role with a permission that doesn't exist is refused by field", func(t *testing.T) {
		problem := people.Admin.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Odd", "permissions": []string{"everything.please"}}).Want(422).Map()
		if !strings.Contains(string(mustJSON(problem["errors"])), "#/permissions/0") {
			t.Errorf("the problem doesn't point at the permission: %v", problem["errors"])
		}
	})

	t.Run("the Admin role as seeded saves under a new name, with the retired apps.manage it still holds", func(t *testing.T) {
		admin := func() role {
			i := slices.IndexFunc(roles(t, people.Owner), func(r role) bool { return r.Kind == "instance" && r.ID == "admin" })
			if i < 0 {
				t.Fatal("the Admin role is not listed")
			}
			return roles(t, people.Owner)[i]
		}
		seeded := admin()
		if !slices.Contains(seeded.Permissions, "apps.manage") {
			t.Fatalf("the seeded Admin role doesn't hold apps.manage: %v", seeded.Permissions)
		}
		// What the web app's role editor sends: the role's own permissions, also those it doesn't show.
		save := func(name string) {
			people.Owner.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "id": "admin", "name": name, "about": seeded.About, "permissions": seeded.Permissions}).Want(200)
		}
		save("Administrators")
		if saved := admin(); saved.Name != "Administrators" || !slices.Equal(slices.Sorted(slices.Values(saved.Permissions)), slices.Sorted(slices.Values(seeded.Permissions))) {
			t.Errorf("the Admin role was saved as %q with %v", saved.Name, saved.Permissions)
		}
		save(seeded.Name)
	})

	t.Run("members, viewers and outsiders can't add roles", func(t *testing.T) {
		for name, c := range readers {
			if answer := c.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Mine " + name, "permissions": []string{"wiki.read"}}); answer.Status != 403 {
				t.Errorf("%s adding a role answered %d", name, answer.Status)
			}
		}
	})

	t.Run("an admin lists the people, and others may not", func(t *testing.T) {
		list := peopleList(t, people.Admin)
		for _, email := range []string{"owner@example.test", "admin@example.test", "member@example.test", "viewer@example.test", "outsider@example.test"} {
			if !slices.ContainsFunc(list, func(p person) bool { return p.Email == email }) {
				t.Errorf("%s is missing from the people list", email)
			}
		}
		for name, c := range readers {
			if answer := c.Get(t, "/api/settings/people"); answer.Status != 403 {
				t.Errorf("%s listing people answered %d", name, answer.Status)
			}
		}
		env.NewClient("anyone").Get(t, "/api/settings/people").Want(401)
	})

	var newcomer *harness.Client
	t.Run("an admin invites someone, who chooses a password with the link", func(t *testing.T) {
		var link struct {
			Link string `json:"link"`
		}
		// 201's Location is followed by the harness and must answer 200.
		people.Admin.Post(t, "/api/settings/people", map[string]string{"name": "Nia Newcomer", "email": "newcomer@example.test", "role": "member"}).Want(201).JSON(&link)
		_, token, ok := strings.Cut(link.Link, "#")
		if !ok || !strings.HasPrefix(link.Link, env.URL+"/password#") {
			t.Fatalf("the link is %q", link.Link)
		}
		env.NewClient("newcomer").Post(t, "/api/auth/password", map[string]string{"token": token, "password": harness.Password}).Want(204)
		newcomer = env.SignIn(t, "newcomer", "newcomer@example.test")
		if got := find(t, people.Admin, "newcomer@example.test"); got.Role != "member" || !got.Active {
			t.Errorf("the newcomer is %+v", got)
		}
	})

	t.Run("an invitation to a taken or broken address is refused", func(t *testing.T) {
		people.Admin.Post(t, "/api/settings/people", map[string]string{"name": "Twin", "email": "member@example.test"}).Want(409)
		problem := people.Admin.Post(t, "/api/settings/people", map[string]string{"name": "Broken", "email": "not an address"}).Want(422).Map()
		if !strings.Contains(string(mustJSON(problem["errors"])), "#/email") {
			t.Errorf("the problem doesn't point at the email: %v", problem["errors"])
		}
	})

	t.Run("members, viewers and outsiders can't invite anyone", func(t *testing.T) {
		for name, c := range readers {
			if answer := c.Post(t, "/api/settings/people", map[string]string{"name": "Friend", "email": name + "-friend@example.test"}); answer.Status != 403 {
				t.Errorf("%s inviting answered %d", name, answer.Status)
			}
		}
	})

	t.Run("an admin gives the new role, which counts at once", func(t *testing.T) {
		if newcomer == nil || custom == "" {
			t.Skip("needs the invitation and the role")
		}
		id := find(t, people.Admin, "newcomer@example.test").ID
		people.Admin.Post(t, "/api/settings/people/"+id+"/role", map[string]string{"role": custom}).Want(204)
		var me struct {
			Role        string   `json:"role"`
			Permissions []string `json:"permissions"`
		}
		newcomer.Get(t, "/api/me").Want(200).JSON(&me)
		if me.Role != custom || !slices.Contains(me.Permissions, "history.read") {
			t.Errorf("after the change the newcomer is %+v", me)
		}
		newcomer.Get(t, "/api/settings/history").Want(200)
		// A role someone has can't be removed.
		people.Admin.Post(t, "/api/settings/roles/remove", map[string]string{"kind": "instance", "id": custom}).Want(409)
	})

	t.Run("an admin can't make anyone Root, nor change Root's account", func(t *testing.T) {
		member := find(t, people.Admin, "member@example.test").ID
		people.Admin.Post(t, "/api/settings/people/"+member+"/role", map[string]string{"role": "root"}).Want(409)
		owner := find(t, people.Admin, "owner@example.test").ID
		people.Admin.Post(t, "/api/settings/people/"+owner+"/deactivate", map[string]any{}).Want(409)
		people.Admin.Post(t, "/api/settings/people/"+owner+"/role", map[string]string{"role": "member"}).Want(409)
	})

	t.Run("a member can't change anyone's role, not even their own", func(t *testing.T) {
		member := find(t, people.Admin, "member@example.test").ID
		people.Member.Post(t, "/api/settings/people/"+member+"/role", map[string]string{"role": "admin"}).Want(403)
		people.Viewer.Post(t, "/api/settings/people/"+member+"/role", map[string]string{"role": "viewer"}).Want(403)
	})

	t.Run("deactivating someone signs them out and keeps them out until activated", func(t *testing.T) {
		if newcomer == nil {
			t.Skip("needs the invitation")
		}
		id := find(t, people.Admin, "newcomer@example.test").ID
		people.Member.Post(t, "/api/settings/people/"+id+"/deactivate", map[string]any{}).Want(403)
		people.Admin.Post(t, "/api/settings/people/"+id+"/deactivate", map[string]any{}).Want(200)
		people.Admin.Post(t, "/api/settings/people/"+id+"/deactivate", map[string]any{}).Want(409)
		// A POST, because a GET with an old cookie is sent to renew it first.
		newcomer.Post(t, "/api/two-step/prefer", map[string]string{"kind": "app"}).Want(401)
		env.NewClient("newcomer").Post(t, "/api/auth/login", map[string]string{"login": "newcomer@example.test", "password": harness.Password}).Want(401)
		people.Admin.Post(t, "/api/settings/people/"+id+"/activate", nil).Want(204)
		env.SignIn(t, "newcomer", "newcomer@example.test")
	})

	t.Run("nobody deactivates their own account", func(t *testing.T) {
		id := find(t, people.Admin, "admin@example.test").ID
		people.Admin.Post(t, "/api/settings/people/"+id+"/deactivate", map[string]any{}).Want(409)
	})

	t.Run("an unused role is removed, and members may not remove one", func(t *testing.T) {
		var made struct {
			ID string `json:"id"`
		}
		people.Admin.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Short-lived", "permissions": []string{"wiki.read"}}).Want(200).JSON(&made)
		people.Member.Post(t, "/api/settings/roles/remove", map[string]string{"kind": "instance", "id": made.ID}).Want(403)
		people.Admin.Post(t, "/api/settings/roles/remove", map[string]string{"kind": "instance", "id": made.ID}).Want(204)
		if slices.ContainsFunc(roles(t, people.Admin), func(r role) bool { return r.ID == made.ID }) {
			t.Error("the removed role is still listed")
		}
	})

	t.Run("Root reads and saves the sign-in rules, re-sending every one", func(t *testing.T) {
		rules := people.Owner.Get(t, "/api/settings/rules").Want(200).Map()
		if rules["passwordLogin"] != true {
			t.Fatalf("password sign-in is off from the start: %v", rules)
		}
		// POST saves the whole set: a field left out is off.
		delete(rules, "emailWorks")
		delete(rules, "passkeysWork")
		people.Owner.Post(t, "/api/settings/rules", rules).Want(204)
		after := people.Owner.Get(t, "/api/settings/rules").Want(200).Map()
		if after["passwordLogin"] != true || after["stepApp"] != rules["stepApp"] {
			t.Errorf("after saving, the rules are %v", after)
		}
	})

	t.Run("Root switches external apps one at a time", func(t *testing.T) {
		apps := people.Owner.Get(t, "/api/settings/external-apps").Want(200).Map()
		was := apps["calendarLinks"] == true
		people.Owner.Post(t, "/api/settings/external-apps", map[string]bool{"calendarLinks": !was}).Want(204)
		after := people.Owner.Get(t, "/api/settings/external-apps").Want(200).Map()
		if after["calendarLinks"] != !was || after["mcp"] != apps["mcp"] || after["ownApps"] != apps["ownApps"] {
			t.Errorf("after switching calendar links, the external apps are %v", after)
		}
		people.Owner.Post(t, "/api/settings/external-apps", map[string]bool{"calendarLinks": was}).Want(204)
	})

	t.Run("the rules keep at least one second step", func(t *testing.T) {
		rules := people.Owner.Get(t, "/api/settings/rules").Want(200).Map()
		delete(rules, "emailWorks")
		delete(rules, "passkeysWork")
		rules["stepApp"], rules["stepPasskey"], rules["stepEmail"] = false, false, false
		people.Owner.Post(t, "/api/settings/rules", rules).Want(409)
		if got := people.Owner.Get(t, "/api/settings/rules").Want(200).Map(); got["stepApp"] != true {
			t.Errorf("a refused save changed the rules: %v", got)
		}
	})

	t.Run("the rules, the name and the sign-in providers are Root's alone", func(t *testing.T) {
		for name, c := range map[string]*harness.Client{"admin": people.Admin, "member": people.Member, "viewer": people.Viewer, "outsider": people.Outsider} {
			for _, path := range []string{"/api/settings/rules", "/api/settings/providers"} {
				if answer := c.Get(t, path); answer.Status != 403 {
					t.Errorf("%s reading %s answered %d", name, path, answer.Status)
				}
			}
			if answer := c.Post(t, "/api/settings/rules", map[string]bool{"passwordLogin": false}); answer.Status != 403 {
				t.Errorf("%s saving the rules answered %d", name, answer.Status)
			}
			if answer := c.Post(t, "/api/settings/name", map[string]string{"name": "Taken over"}); answer.Status != 403 {
				t.Errorf("%s renaming answered %d", name, answer.Status)
			}
		}
		// Password sign-in is still on after all those refusals.
		env.SignIn(t, "check", "member@example.test")
	})

	t.Run("Root renames this kam, and everyone sees the name", func(t *testing.T) {
		people.Owner.Post(t, "/api/settings/name", map[string]string{"name": "   "}).Want(422)
		people.Owner.Post(t, "/api/settings/name", map[string]string{"name": "E2E kam"}).Want(204)
		var me struct {
			Instance string `json:"instance"`
		}
		people.Viewer.Get(t, "/api/me").Want(200).JSON(&me)
		if me.Instance != "E2E kam" {
			t.Errorf("the viewer sees the name %q", me.Instance)
		}
	})

	t.Run("the history records the changes, for those who may read it", func(t *testing.T) {
		var page struct {
			Items []struct {
				Action string `json:"action"`
			} `json:"items"`
		}
		people.Admin.Get(t, "/api/settings/history").Want(200).JSON(&page)
		var actions []string
		for _, one := range page.Items {
			actions = append(actions, one.Action)
		}
		for _, want := range []string{"Added a role", "Added a person", "Deactivated an account", "Changed the rules", "Changed the name of this kam"} {
			if !slices.Contains(actions, want) {
				t.Errorf("the history has no %q: %v", want, actions)
			}
		}
		for name, c := range readers {
			if answer := c.Get(t, "/api/settings/history"); answer.Status != 403 {
				t.Errorf("%s reading the history answered %d", name, answer.Status)
			}
		}
	})
}
