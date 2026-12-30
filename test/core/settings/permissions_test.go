//go:build e2e

package settings

import (
	"strings"
	"testing"

	"kam/test/harness"
)

// Each settings page reads the addresses that its permission opens.
var pageReads = map[string][]string{
	"brand.manage":        nil,
	"signin.manage":       {"/api/settings/providers", "/api/settings/rules", "/api/settings/sign-in-paused"},
	"apps.manage":         {"/api/settings/external-apps"},
	"backups.manage":      {"/api/settings/backups"},
	"jobs.manage":         {"/api/settings/background-work"},
	"integrations.manage": {"/api/settings/machines"},
}

// rootReads stay with Root.
var rootReads = []string{"/api/settings/onboarding", "/api/settings/notices"}

// withOnly signs in a new person whose role has only the one permission.
func withOnly(t *testing.T, env *harness.Env, owner *harness.Client, permission string) *harness.Client {
	t.Helper()
	name := strings.ReplaceAll(permission, ".", "-")
	var role struct{ ID string }
	owner.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Only " + name, "permissions": []string{permission}}).Want(200).JSON(&role)
	var link struct {
		Link string `json:"link"`
	}
	owner.Post(t, "/api/settings/people", map[string]string{"name": "Only " + name, "email": name + "@example.test", "role": role.ID}).Want(201).JSON(&link)
	_, token, _ := strings.Cut(link.Link, "#")
	env.NewClient(name).Post(t, "/api/auth/password", map[string]string{"token": token, "password": harness.Password}).Want(204)
	return env.SignIn(t, name, name+"@example.test")
}

func TestSettingsPermissions(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	for permission, own := range pageReads {
		t.Run(permission, func(t *testing.T) {
			c := withOnly(t, env, people.Owner, permission)
			for _, path := range own {
				c.Get(t, path).Want(200)
			}
			for other, paths := range pageReads {
				if other == permission {
					continue
				}
				for _, path := range paths {
					c.Get(t, path).Want(403)
				}
			}
			for _, path := range rootReads {
				c.Get(t, path).Want(403)
			}
			if permission == "brand.manage" {
				c.Post(t, "/api/settings/name", map[string]string{"name": "Renamed by brand"}).Want(204)
			} else {
				c.Post(t, "/api/settings/name", map[string]string{"name": "Taken over"}).Want(403)
				c.Post(t, "/api/settings/logo/remove", nil).Want(403)
			}
		})
	}

	t.Run("Root reaches every page", func(t *testing.T) {
		for _, paths := range pageReads {
			for _, path := range paths {
				people.Owner.Get(t, path).Want(200)
			}
		}
		for _, path := range rootReads {
			people.Owner.Get(t, path).Want(200)
		}
		people.Owner.Post(t, "/api/settings/name", map[string]string{"name": "End to end"}).Want(204)
	})
}
