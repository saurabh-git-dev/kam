//go:build e2e

// Package smoke checks that the harness itself works: kam starts, each kind of person signs in, and each sees only
// what they may.
package smoke

import (
	"slices"
	"testing"

	"kam/test/harness"
)

func TestSmoke(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	t.Run("health", func(t *testing.T) {
		env.NewClient("anyone").Get(t, "/api/health").Want(204)
	})

	t.Run("each person is who they signed in as", func(t *testing.T) {
		for want, c := range map[string]*harness.Client{
			"owner@example.test": people.Owner, "admin@example.test": people.Admin, "member@example.test": people.Member,
			"viewer@example.test": people.Viewer, "outsider@example.test": people.Outsider,
		} {
			var me struct {
				Email string `json:"email"`
			}
			c.Get(t, "/api/me").Want(200).JSON(&me)
			if me.Email != want {
				t.Errorf("%s is signed in as %q", want, me.Email)
			}
		}
	})

	t.Run("no session, no data", func(t *testing.T) {
		env.NewClient("anyone").Get(t, "/api/v1/projects").Want(401)
	})

	t.Run("the outsider doesn't see the project", func(t *testing.T) {
		keys := func(c *harness.Client) []string {
			var page struct {
				Items []struct {
					Key string `json:"key"`
				} `json:"items"`
			}
			c.Get(t, "/api/v1/projects").Want(200).JSON(&page)
			var keys []string
			for _, one := range page.Items {
				keys = append(keys, one.Key)
			}
			return keys
		}
		for _, c := range []*harness.Client{people.Member, people.Viewer} {
			if got := keys(c); !slices.Contains(got, harness.Project) {
				t.Errorf("%s doesn't see %s: %v", c.Name, harness.Project, got)
			}
		}
		if got := keys(people.Outsider); slices.Contains(got, harness.Project) {
			t.Errorf("the outsider sees %s", harness.Project)
		}
		var members struct {
			Members []any `json:"members"`
		}
		people.Outsider.Get(t, "/api/v1/projects/"+harness.Project+"/members").Want(200, 404).JSON(&members)
		if len(members.Members) > 0 {
			t.Errorf("the outsider sees the project's members")
		}
	})

	t.Run("a viewer can't change the project", func(t *testing.T) {
		people.Viewer.Post(t, "/api/v1/projects/"+harness.Project+"/members", map[string]string{"email": "outsider@example.test", "role": "member"}).Want(403, 404)
	})
}
