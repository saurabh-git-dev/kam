//go:build e2e

// Package projects tests projects: who may create one, who sees it, who changes its settings and members, and who may
// archive and delete it. A project is open only to its members and to roles that count in every project, and someone
// taken out of it loses it at once.
package projects

import (
	"slices"
	"testing"

	"kam/test/harness"
)

func keys(t *testing.T, c *harness.Client) []string {
	t.Helper()
	var page struct {
		Items []struct {
			Key string `json:"key"`
		} `json:"items"`
	}
	c.Get(t, "/api/v1/projects").Want(200).JSON(&page)
	var out []string
	for _, one := range page.Items {
		out = append(out, one.Key)
	}
	return out
}

func project(t *testing.T, c *harness.Client, key string) (name, description string, archived bool) {
	t.Helper()
	var page struct {
		Items []struct {
			Key         string  `json:"key"`
			Name        string  `json:"name"`
			Description string  `json:"description"`
			ArchivedAt  *string `json:"archivedAt"`
		} `json:"items"`
	}
	c.Get(t, "/api/v1/projects").Want(200).JSON(&page)
	for _, one := range page.Items {
		if one.Key == key {
			return one.Name, one.Description, one.ArchivedAt != nil
		}
	}
	t.Fatalf("%s doesn't see %s", c.Name, key)
	return
}

func roles(t *testing.T, c *harness.Client, key string) map[string]string {
	t.Helper()
	var answer struct {
		Members []struct {
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"members"`
	}
	c.Get(t, "/api/v1/projects/"+key+"/members").Want(200).JSON(&answer)
	out := map[string]string{}
	for _, one := range answer.Members {
		out[one.Email] = one.Role
	}
	return out
}

func TestProjects(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	ete := "/api/v1/projects/" + harness.Project

	t.Run("without a session projects answer 401", func(t *testing.T) {
		anyone := env.NewClient("anyone")
		anyone.Get(t, "/api/v1/projects").Want(401)
		anyone.Post(t, "/api/v1/projects", map[string]string{"key": "NOPE", "name": "Nope"}).Want(401)
		anyone.Get(t, ete+"/members").Want(401)
	})

	t.Run("a viewer may not create a project", func(t *testing.T) {
		// The Viewer role lacks projects.create.
		people.Viewer.Post(t, "/api/v1/projects", map[string]string{"key": "VIEW", "name": "Viewer's"}).Want(403)
		if slices.Contains(keys(t, people.Admin), "VIEW") {
			t.Error("the viewer's project was made")
		}
	})

	t.Run("a member creates a project and is its admin, and nobody outside it sees it", func(t *testing.T) {
		people.Member.Post(t, "/api/v1/projects", map[string]string{"key": "mine", "name": "Max's project"}).Want(201)
		if got := roles(t, people.Member, "MINE"); got["member@example.test"] != "admin" {
			t.Errorf("the creator's role is %v", got)
		}
		if got := keys(t, people.Outsider); slices.Contains(got, "MINE") {
			t.Errorf("the outsider sees MINE: %v", got)
		}
		if got := keys(t, people.Viewer); slices.Contains(got, "MINE") {
			t.Errorf("the viewer sees MINE: %v", got)
		}
		// Admin's role counts in every project.
		if got := keys(t, people.Admin); !slices.Contains(got, "MINE") {
			t.Errorf("the admin doesn't see MINE: %v", got)
		}
	})

	t.Run("a key is two to six letters and not taken", func(t *testing.T) {
		for _, key := range []string{"A", "AB1", "TOOLONGX"} {
			people.Member.Post(t, "/api/v1/projects", map[string]string{"key": key, "name": "Bad key"}).Want(422)
		}
		people.Member.Post(t, "/api/v1/projects", map[string]string{"key": harness.Project, "name": "Again"}).Want(409)
	})

	t.Run("only those who manage a project copy its settings to a new one", func(t *testing.T) {
		ask := func(key, from string, parts ...string) map[string]any {
			return map[string]any{"key": key, "name": "Copy", "copyFrom": from, "parts": parts}
		}
		people.Viewer.Post(t, "/api/v1/projects", ask("COPY", harness.Project)).Want(403)
		// The member only works in the project, so it answers as one that does not exist.
		for _, from := range []string{harness.Project, "GONE"} {
			people.Member.Post(t, "/api/v1/projects", ask("COPY", from)).Want(404)
		}
		people.Admin.Post(t, "/api/v1/projects", ask("COPY", harness.Project, "everything")).Want(422)
		if slices.Contains(keys(t, people.Admin), "COPY") {
			t.Error("a refused copy was made")
		}
		people.Admin.Post(t, "/api/v1/projects", ask("COPY", harness.Project, "statuses", "members")).Want(201)
		got := roles(t, people.Admin, "COPY")
		if got["member@example.test"] != "member" || got["viewer@example.test"] != "viewer" || got["admin@example.test"] != "admin" {
			t.Errorf("the members of the copy are %v", got)
		}
	})

	t.Run("the outsider can't read the project or its members", func(t *testing.T) {
		if got := keys(t, people.Outsider); slices.Contains(got, harness.Project) {
			t.Errorf("the outsider sees %s", harness.Project)
		}
		people.Outsider.Get(t, ete+"/board").Want(404)
		if got := roles(t, people.Outsider, harness.Project); len(got) != 0 {
			t.Errorf("the outsider sees the members: %v", got)
		}
	})

	t.Run("only those who manage the project change its name and description", func(t *testing.T) {
		// A project member and a guest have no project.manage; the outsider isn't in it.
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			c.Post(t, ete, map[string]string{"name": "Renamed by " + c.Name}).Want(404)
		}
		people.Admin.Post(t, ete, map[string]string{"name": "End to end, renamed", "description": "Where the e2e suites work"}).Want(204)
		name, description, _ := project(t, people.Viewer, harness.Project)
		if name != "End to end, renamed" || description != "Where the e2e suites work" {
			t.Errorf("the project is %q, %q", name, description)
		}
		people.Admin.Post(t, ete, map[string]string{"name": " "}).Want(422)
	})

	t.Run("a project member or guest can't add, change or remove members", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			c.Post(t, ete+"/members", map[string]string{"email": "outsider@example.test", "role": "member"}).Want(403, 404)
			c.Post(t, ete+"/members/remove", map[string]string{"email": "viewer@example.test"}).Want(403, 404)
		}
		people.Viewer.Post(t, ete+"/members", map[string]string{"email": "viewer@example.test", "role": "admin"}).Want(403, 404)
		got := roles(t, people.Admin, harness.Project)
		if _, in := got["outsider@example.test"]; in || got["viewer@example.test"] != "viewer" || got["member@example.test"] != "member" {
			t.Errorf("the members changed: %v", got)
		}
	})

	t.Run("only those who manage members see their emails", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Member, people.Viewer} {
			if got := roles(t, c, harness.Project); len(got) != 1 || got[""] == "" {
				t.Errorf("%s sees the members' emails: %v", c.Name, got)
			}
		}
		if got := roles(t, people.Admin, harness.Project); got["viewer@example.test"] != "viewer" {
			t.Errorf("the admin doesn't see the emails: %v", got)
		}
	})

	t.Run("an added member sees the project at once, and their role decides what they may do", func(t *testing.T) {
		people.Member.Post(t, "/api/v1/projects/MINE/members", map[string]string{"email": "outsider@example.test", "role": "viewer"}).Want(204)
		if !slices.Contains(keys(t, people.Outsider), "MINE") {
			t.Fatal("the outsider doesn't see MINE after being added")
		}
		people.Outsider.Get(t, "/api/v1/projects/MINE/board").Want(200)
		// A guest only reads.
		people.Outsider.Post(t, "/api/v1/projects/MINE", map[string]string{"name": "Guest's"}).Want(404)
		people.Outsider.Post(t, "/api/v1/projects/MINE/members", map[string]string{"email": "viewer@example.test", "role": "viewer"}).Want(403, 404)

		people.Member.Post(t, "/api/v1/projects/MINE/members", map[string]string{"email": "outsider@example.test", "role": "member"}).Want(204)
		if got := roles(t, people.Member, "MINE"); got["outsider@example.test"] != "member" {
			t.Errorf("the outsider's role is %v", got)
		}
	})

	t.Run("nobody changes their own role or that of someone with more", func(t *testing.T) {
		// The project admin can't be changed or removed by a plain member, and nobody promotes themselves.
		people.Outsider.Post(t, "/api/v1/projects/MINE/members", map[string]string{"email": "outsider@example.test", "role": "admin"}).Want(403, 404)
		people.Outsider.Post(t, "/api/v1/projects/MINE/members/remove", map[string]string{"email": "member@example.test"}).Want(403, 404)
		people.Member.Post(t, "/api/v1/projects/MINE/members/remove", map[string]string{"email": "member@example.test"}).Want(403, 404)
		if got := roles(t, people.Member, "MINE"); got["member@example.test"] != "admin" || got["outsider@example.test"] != "member" {
			t.Errorf("roles changed: %v", got)
		}
	})

	t.Run("a removed member loses the project right away", func(t *testing.T) {
		people.Member.Post(t, "/api/v1/projects/MINE/members/remove", map[string]string{"email": "outsider@example.test"}).Want(204)
		if slices.Contains(keys(t, people.Outsider), "MINE") {
			t.Error("the removed outsider still sees MINE")
		}
		people.Outsider.Get(t, "/api/v1/projects/MINE/board").Want(404)
		if got := roles(t, people.Outsider, "MINE"); len(got) != 0 {
			t.Errorf("the removed outsider sees the members: %v", got)
		}
	})

	t.Run("a project member can't archive it, its admin can, and then nothing in it changes", func(t *testing.T) {
		people.Viewer.Post(t, ete+"/archived", map[string]bool{"archived": true}).Want(404)
		people.Member.Post(t, ete+"/archived", map[string]bool{"archived": true}).Want(404)
		people.Member.Post(t, "/api/v1/projects/MINE/archived", map[string]bool{"archived": true}).Want(204)
		if _, _, archived := project(t, people.Member, "MINE"); !archived {
			t.Error("MINE isn't archived")
		}
		people.Member.Post(t, "/api/v1/projects/MINE", map[string]string{"name": "Changed while archived"}).Want(409)
		people.Member.Post(t, "/api/v1/projects/MINE/members", map[string]string{"email": "viewer@example.test", "role": "viewer"}).Want(409)
	})

	t.Run("only root deletes a project, only an archived one, and only with its name", func(t *testing.T) {
		// projects.delete is root's alone: neither the project's admin nor kam's Admin has it.
		people.Member.Post(t, "/api/v1/projects/MINE/delete", map[string]string{"name": "Max's project"}).Want(403)
		people.Admin.Post(t, "/api/v1/projects/MINE/delete", map[string]string{"name": "Max's project"}).Want(403)
		people.Owner.Post(t, "/api/v1/projects/MINE/delete", map[string]string{"name": "Wrong name"}).Want(409)
		people.Owner.Post(t, ete+"/delete", map[string]string{"name": "End to end, renamed"}).Want(404)
		people.Owner.Post(t, "/api/v1/projects/MINE/delete", map[string]string{"name": "Max's project"}).Want(204)
		for _, c := range []*harness.Client{people.Owner, people.Member} {
			if slices.Contains(keys(t, c), "MINE") {
				t.Errorf("%s still sees the deleted project", c.Name)
			}
		}
		people.Member.Get(t, "/api/v1/projects/MINE/board").Want(404)
	})
}
