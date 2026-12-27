//go:build e2e

package settings

import (
	"strings"
	"testing"

	"kam/test/harness"
)

func TestEmailSettings(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	const page = "/api/settings/email"
	smtp := func(kind, tls, user, password string) map[string]any {
		return map[string]any{"kind": kind, "provider": "smtp", "from": kind + "@example.test",
			"smtp": map[string]any{"addr": env.Mail.Addr, "tls": tls, "user": user, "password": password}}
	}

	t.Run("nobody without integrations.manage reads or changes them", func(t *testing.T) {
		for _, c := range []*harness.Client{people.Member, people.Viewer, people.Outsider} {
			c.Get(t, page).Want(403)
			c.Post(t, page, smtp("transactional", "none", "", "")).Want(403)
			c.Post(t, page+"/remove", map[string]any{"kind": "notifications"}).Want(403)
			c.Post(t, page+"/test", map[string]any{"to": "member@example.test"}).Want(403)
		}
		env.NewClient("anyone").Get(t, page).Want(401)
	})

	t.Run("the same checks as before refuse settings that can't work", func(t *testing.T) {
		people.Admin.Post(t, page, smtp("notifications", "none", "kam", "hunter2")).Want(409)
		people.Admin.Post(t, page, smtp("notifications", "starttls", "kam", "")).Want(409)
		bad := smtp("notifications", "", "", "")
		bad["smtp"].(map[string]any)["addr"] = "no-port"
		people.Admin.Post(t, page, bad).Want(409)
		people.Admin.Post(t, page, map[string]any{"kind": "notifications", "provider": "ses", "from": "kam@example.test", "ses": map[string]any{"region": "eu-west-1"}}).Want(409)
	})

	t.Run("a saved secret is never shown again, and an empty one keeps it", func(t *testing.T) {
		people.Admin.Post(t, page, smtp("notifications", "starttls", "kam", "hunter2")).Want(204)
		shown := people.Admin.Get(t, page).Want(200)
		if strings.Contains(string(shown.Body), "hunter2") {
			t.Fatal("the password came back")
		}
		var got struct {
			Notifications struct {
				SMTP struct {
					User        string `json:"user"`
					HasPassword bool   `json:"hasPassword"`
				} `json:"smtp"`
			} `json:"notifications"`
		}
		shown.JSON(&got)
		if got.Notifications.SMTP.User != "kam" || !got.Notifications.SMTP.HasPassword {
			t.Fatalf("shown %+v", got.Notifications)
		}
		people.Admin.Post(t, page, smtp("notifications", "starttls", "kam", "")).Want(204)
		var sealed []byte
		if err := env.DB.QueryRow(t.Context(), "SELECT sealed_email_secrets FROM instance_settings").Scan(&sealed); err != nil || len(sealed) == 0 || strings.Contains(string(sealed), "hunter2") {
			t.Fatalf("sealed %q %v", sealed, err)
		}
	})

	t.Run("notifications go their own way when they have one, else the transactional way", func(t *testing.T) {
		people.Admin.Post(t, page, smtp("notifications", "none", "", "")).Want(204)
		people.Admin.Post(t, page+"/test", map[string]any{"to": "admin@example.test", "kind": "notifications"}).Want(204)
		if from := env.Mail.To(t, "admin@example.test").From; from != "notifications@example.test" {
			t.Errorf("notifications came from %s", from)
		}
		people.Admin.Post(t, page+"/test", map[string]any{"to": "admin@example.test"}).Want(204)
		if from := env.Mail.To(t, "admin@example.test").From; from != "kam@example.test" {
			t.Errorf("account mail came from %s", from)
		}
		people.Admin.Post(t, page+"/remove", map[string]any{"kind": "notifications"}).Want(204)
		people.Admin.Post(t, page+"/test", map[string]any{"to": "admin@example.test", "kind": "notifications"}).Want(204)
		if from := env.Mail.To(t, "admin@example.test").From; from != "kam@example.test" {
			t.Errorf("notifications without their own settings came from %s", from)
		}
	})

	t.Run("without settings, no mail goes out", func(t *testing.T) {
		people.Admin.Post(t, page+"/remove", map[string]any{"kind": "transactional"}).Want(204)
		var got struct {
			On bool `json:"on"`
		}
		people.Admin.Get(t, page).Want(200).JSON(&got)
		if got.On {
			t.Error("email is on without settings")
		}
		people.Admin.Post(t, page+"/test", map[string]any{"to": "admin@example.test"}).Want(400)
	})
}
