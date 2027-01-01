//go:build e2e

// Package integrations tests the integration settings over HTTP: GitHub, the other code hosts and Slack. Only people
// with integrations.manage change them, and a host that can't be reached or isn't a code host is a clean problem, never a
// 500. Real services are never contacted: code hosts are local stand-ins, and main_test.go walls off the rest.
package integrations

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kam/test/harness"
)

const (
	integrations = "/api/v1/integrations"
	github       = integrations + "/github"
	codeHosts    = integrations + "/code-hosts"
	slack        = integrations + "/slack"
)

var secret = strings.Repeat("e2e-webhook-secret-", 3)

func gitea(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/version":
			_, _ = w.Write([]byte(`{"version":"1.22.0"}`))
		case "/api/v1/user":
			_, _ = w.Write([]byte(`{"id":7,"login":"kam-bot"}`))
		case "/api/v1/user/repos":
			_, _ = w.Write([]byte(`[]`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func closed(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := "http://" + listener.Addr().String()
	listener.Close()
	return address
}

func TestIntegrations(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	anyone := env.NewClient("anyone")
	others := []*harness.Client{people.Member, people.Viewer, people.Outsider}

	t.Run("an admin reads the status of GitHub, the code hosts, their bots, Slack and email", func(t *testing.T) {
		var gh struct {
			Configured bool `json:"configured"`
		}
		people.Admin.Get(t, github).Want(200).JSON(&gh)
		if gh.Configured {
			t.Error("GitHub is configured in a new kam")
		}
		var hosts struct {
			Items []any `json:"items"`
		}
		people.Admin.Get(t, codeHosts).Want(200).JSON(&hosts)
		if len(hosts.Items) != 0 {
			t.Errorf("code hosts in a new kam: %v", hosts.Items)
		}
		var sl struct {
			Connected bool `json:"connected"`
		}
		people.Admin.Get(t, slack).Want(200).JSON(&sl)
		if sl.Connected {
			t.Error("Slack is connected in a new kam")
		}
		people.Admin.Get(t, "/api/settings/bots").Want(200)
		people.Admin.Get(t, "/api/settings/email").Want(200)
	})

	t.Run("everyone who signed in sees which providers this kam has, in their order", func(t *testing.T) {
		want := "gitlab GitLab codehost; gitea Gitea codehost; forgejo Forgejo codehost; github GitHub codehost; anthropic Anthropic ai; openai OpenAI ai; gemini Google Gemini ai; oidc OpenID Connect auth; google Google auth; github GitHub auth; slack Slack discussion,notification,pilot; linear Linear importer; jira Jira importer; github GitHub importer; trello Trello importer; csv CSV importer"
		for _, c := range append([]*harness.Client{people.Admin}, others...) {
			var got struct {
				Items []struct {
					Kind, Name string
					Points     []string
				} `json:"items"`
			}
			c.Get(t, integrations).Want(200).JSON(&got)
			var listed []string
			for _, one := range got.Items {
				listed = append(listed, one.Kind+" "+one.Name+" "+strings.Join(one.Points, ","))
			}
			if strings.Join(listed, "; ") != want {
				t.Errorf("listed %q", listed)
			}
		}
		anyone.Get(t, integrations).Want(401)
	})

	t.Run("nobody without integrations.manage reads or changes them", func(t *testing.T) {
		for _, c := range others {
			for _, path := range []string{github, codeHosts, slack, "/api/settings/bots", "/api/settings/email"} {
				c.Get(t, path).Want(403)
			}
			c.Post(t, github, map[string]any{"installationId": 42, "webhookSecret": secret}).Want(403)
			c.Post(t, codeHosts, map[string]any{"address": gitea(t), "token": "e2e-token"}).Want(403)
			c.Post(t, slack, map[string]any{"botToken": "xoxb-e2e"}).Want(403)
			c.Post(t, slack+"/disconnect", nil).Want(403)
			c.Post(t, slack+"/name", map[string]any{"name": "Bob Bot", "command": "bob"}).Want(403)
		}
		for _, path := range []string{github, codeHosts, slack} {
			anyone.Get(t, path).Want(401)
		}
		anyone.Post(t, github, map[string]any{"installationId": 42, "webhookSecret": secret}).Want(401)
	})

	t.Run("everyone sees their own account links, which start empty", func(t *testing.T) {
		for _, c := range append(others, people.Admin) {
			c.Get(t, integrations+"/github/account").Want(200)
			c.Get(t, integrations+"/slack/account").Want(200)
			c.Get(t, integrations+"/code-host-accounts").Want(200)
		}
		anyone.Get(t, integrations+"/slack/account").Want(401)
	})

	t.Run("GitHub refuses a short secret or a missing installation", func(t *testing.T) {
		people.Admin.Post(t, github, map[string]any{"installationId": 42, "webhookSecret": "too-short"}).Want(400, 422)
		people.Admin.Post(t, github, map[string]any{"installationId": 42, "webhookSecret": strings.Repeat("x", 513)}).Want(400, 422)
		people.Admin.Post(t, github, map[string]any{"webhookSecret": secret}).Want(400, 422)
		people.Admin.Post(t, github, map[string]any{"installationId": -1, "webhookSecret": secret}).Want(400, 422)
		people.Admin.Send(t, "POST", github, "application/json", []byte(`{"installationId":`), nil).Want(400)
		var gh struct {
			Configured bool `json:"configured"`
		}
		people.Admin.Get(t, github).Want(200).JSON(&gh)
		if gh.Configured {
			t.Error("a refused save configured GitHub")
		}
	})

	t.Run("an admin saves GitHub's installation, and the status shows it without the secret", func(t *testing.T) {
		people.Admin.Post(t, github, map[string]any{"installationId": 4242, "webhookSecret": secret}).Want(204)
		answer := people.Admin.Get(t, github).Want(200)
		var gh struct {
			Configured     bool  `json:"configured"`
			InstallationID int64 `json:"installationId"`
		}
		answer.JSON(&gh)
		if !gh.Configured || gh.InstallationID != 4242 {
			t.Errorf("after saving: %s", answer.Body)
		}
		if strings.Contains(string(answer.Body), secret) {
			t.Error("the status shows the webhook secret")
		}
	})

	t.Run("a code host address that isn't an address is refused", func(t *testing.T) {
		for _, address := range []string{"", "git.example.test", "ftp://git.example.test", "http://user:pw@git.example.test", "http://git.example.test/?q=1"} {
			people.Admin.Post(t, codeHosts, map[string]any{"address": address, "token": "e2e-token"}).Want(400, 422)
		}
		people.Admin.Post(t, codeHosts, map[string]any{"address": gitea(t), "token": "  "}).Want(400, 422)
	})

	t.Run("a code host where nothing listens is a clean 502", func(t *testing.T) {
		people.Admin.Post(t, codeHosts, map[string]any{"address": closed(t), "token": "e2e-token"}).Want(502)
	})

	t.Run("an address that answers but isn't a code host is refused", func(t *testing.T) {
		page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("<html>just a website</html>"))
		}))
		defer page.Close()
		people.Admin.Post(t, codeHosts, map[string]any{"address": page.URL, "token": "e2e-token"}).Want(400)
	})

	t.Run("a host that fails with 500 is a clean problem, not a 500 of kam", func(t *testing.T) {
		broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer broken.Close()
		people.Admin.Post(t, codeHosts, map[string]any{"address": broken.URL, "token": "e2e-token"}).Want(400, 502)
	})

	address := gitea(t)
	var host struct {
		ID string `json:"id"`
	}
	t.Run("an admin connects a Gitea, which is then listed with its account and gets a bot", func(t *testing.T) {
		people.Admin.Post(t, codeHosts, map[string]any{"address": address, "token": "e2e-token", "name": "Local Gitea", "kind": "gitea"}).Want(201).JSON(&host)
		var hosts struct {
			Items []struct {
				ID, Kind, Login, Name, Address string
			} `json:"items"`
		}
		answer := people.Admin.Get(t, codeHosts).Want(200).JSON(&hosts)
		if len(hosts.Items) != 1 || hosts.Items[0].ID != host.ID || hosts.Items[0].Kind != "gitea" || hosts.Items[0].Login != "kam-bot" || hosts.Items[0].Name != "Local Gitea" {
			t.Errorf("code hosts: %s", answer.Body)
		}
		if strings.Contains(string(answer.Body), "e2e-token") {
			t.Error("the list shows the token")
		}
		var bots struct {
			Items []struct {
				Kind   string `json:"kind"`
				Name   string `json:"name"`
				Access string `json:"access"`
			} `json:"items"`
		}
		people.Admin.Get(t, "/api/settings/bots").Want(200).JSON(&bots)
		found := false
		for _, one := range bots.Items {
			found = found || one.Kind == "gitea" && one.Name == "Local Gitea" && one.Access == "own"
		}
		if !found {
			t.Errorf("no bot for the new host: %+v", bots.Items)
		}
	})
	if host.ID == "" {
		t.FailNow()
	}
	path := codeHosts + "/" + host.ID

	t.Run("the same host can't be connected twice, nor as a GitLab", func(t *testing.T) {
		people.Admin.Post(t, codeHosts, map[string]any{"address": address, "token": "e2e-token"}).Want(409)
		people.Admin.Post(t, codeHosts, map[string]any{"address": address, "token": "e2e-token", "kind": "gitlab"}).Want(400)
	})

	t.Run("only an admin renames or removes a host", func(t *testing.T) {
		for _, c := range others {
			c.Post(t, path, map[string]any{"name": "Taken"}).Want(403)
			c.Post(t, path+"/remove", nil).Want(403)
		}
		people.Admin.Post(t, path, map[string]any{"name": strings.Repeat("n", 41)}).Want(400, 422)
		people.Admin.Post(t, path, map[string]any{"name": "Gitea at home"}).Want(204)
	})

	t.Run("an admin removes the host, and then it is gone", func(t *testing.T) {
		var left struct {
			HooksLeft int `json:"hooksLeft"`
		}
		people.Admin.Post(t, path+"/remove", nil).Want(200).JSON(&left)
		if left.HooksLeft != 0 {
			t.Errorf("hooks left: %d", left.HooksLeft)
		}
		people.Admin.Post(t, path+"/remove", nil).Want(404)
		people.Admin.Post(t, codeHosts+"/not-an-id/remove", nil).Want(400, 404)
		var hosts struct {
			Items []json.RawMessage `json:"items"`
		}
		people.Admin.Get(t, codeHosts).Want(200).JSON(&hosts)
		if len(hosts.Items) != 0 {
			t.Errorf("still listed: %s", hosts.Items)
		}
	})

	t.Run("Slack refuses a token that isn't a bot token, before asking Slack", func(t *testing.T) {
		_, mark := outside.Since(0)
		for _, token := range []string{"", "xoxp-user-token", "xoxb-", "xoxb-with space"} {
			people.Admin.Post(t, slack, map[string]any{"botToken": token}).Want(400, 422)
		}
		if hosts, _ := outside.Since(mark); len(hosts) > 0 {
			t.Errorf("a refused token still reached out to %v", hosts)
		}
	})

	t.Run("Slack's command is checked, saved before the app has it, and the old one named until then", func(t *testing.T) {
		for _, command := range []string{"Bob", "bob bot", "/remind", "invite"} {
			people.Admin.Post(t, slack+"/name", map[string]any{"name": "Bob Bot", "command": command}).Want(400, 422)
		}
		var answer struct {
			Slack string `json:"slack"`
		}
		people.Admin.Post(t, slack+"/name", map[string]any{"name": "Bob Bot", "command": "/bob"}).Want(200).JSON(&answer)
		if answer.Slack != "later" {
			t.Errorf("a Slack app that isn't installed was changed: %q", answer.Slack)
		}
		var sl struct {
			AppName        string `json:"appName"`
			AppCommand     string `json:"appCommand"`
			AppliedCommand string `json:"appliedCommand"`
		}
		people.Admin.Get(t, slack).Want(200).JSON(&sl)
		if sl.AppName != "Bob Bot" || sl.AppCommand != "/bob" || sl.AppliedCommand != "/kam" {
			t.Errorf("got name %q, command %q, applied %q", sl.AppName, sl.AppCommand, sl.AppliedCommand)
		}
		people.Admin.Post(t, slack+"/name", map[string]any{"name": "kam", "command": ""}).Want(200)
		sl.AppliedCommand = ""
		people.Admin.Get(t, slack).Want(200).JSON(&sl)
		if sl.AppCommand != "/kam" || sl.AppliedCommand != "" {
			t.Errorf("back to the product's name: command %q, applied %q", sl.AppCommand, sl.AppliedCommand)
		}
	})

	t.Run("disconnecting a Slack that was never connected is harmless", func(t *testing.T) {
		people.Admin.Post(t, slack+"/disconnect", nil).Want(204)
		var sl struct {
			Connected bool `json:"connected"`
		}
		people.Admin.Get(t, slack).Want(200).JSON(&sl)
		if sl.Connected {
			t.Error("Slack is connected")
		}
	})
}
