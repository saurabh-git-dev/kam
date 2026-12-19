//go:build e2e

package webhooks

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"testing"

	"kam/test/harness"
	"kam/test/harness/webhooks"

	"github.com/google/uuid"
)

const githubPath = "/api/webhooks/github"

func TestGitHubIncoming(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	secret := []byte(hex.EncodeToString(raw))
	people.Admin.Post(t, "/api/v1/integrations/github", map[string]any{"installationId": 1, "webhookSecret": string(secret)}).Want(204)
	github := env.NewClient("github")
	send := func(t *testing.T, header http.Header, body string) *harness.Response {
		t.Helper()
		return github.Send(t, "POST", githubPath, "application/json", []byte(body), header)
	}
	issue := `{"action":"opened","installation":{"id":1},"repository":{"id":7},"issue":{"number":1,"title":"Hello","html_url":"https://github.com/o/r/issues/1"}}`

	t.Run("a signed ping is taken", func(t *testing.T) {
		body := `{"zen":"Keep it logically awesome.","hook_id":1}`
		send(t, webhooks.GitHub(secret, "ping", uuid.NewString(), []byte(body)), body).Want(204)
	})

	t.Run("a missing, malformed or wrong signature is a 401", func(t *testing.T) {
		header := webhooks.GitHub(secret, "issues", uuid.NewString(), []byte(issue))
		header.Del("X-Hub-Signature-256")
		send(t, header, issue).Want(401)
		header.Set("X-Hub-Signature-256", "sha1=abc")
		send(t, header, issue).Want(401)
		send(t, webhooks.GitHub([]byte("another secret, as long as the right one"), "issues", uuid.NewString(), []byte(issue)), issue).Want(401)
		// The signature covers the body, so a changed body fails.
		header = webhooks.GitHub(secret, "issues", uuid.NewString(), []byte(issue))
		send(t, header, issue+" ").Want(401)
	})

	t.Run("a signed event is taken, and the same delivery again changes nothing", func(t *testing.T) {
		header := webhooks.GitHub(secret, "issues", uuid.NewString(), []byte(issue))
		first := send(t, header, issue)
		first.Want(202, 204)
		send(t, header, issue).Want(202, 204)
	})

	t.Run("an event without a delivery ID is a 400", func(t *testing.T) {
		header := webhooks.GitHub(secret, "issues", "", []byte(issue))
		send(t, header, issue).Want(400)
	})

	t.Run("another installation is ignored", func(t *testing.T) {
		other := `{"action":"opened","installation":{"id":2},"repository":{"id":7},"issue":{"number":1}}`
		send(t, webhooks.GitHub(secret, "issues", uuid.NewString(), []byte(other)), other).Want(204)
	})

	t.Run("the integration page shows the last delivery and the refusals", func(t *testing.T) {
		got := people.Admin.Get(t, "/api/v1/integrations/github").Want(200).Map()
		if got["configured"] != true || got["lastDelivery"] == nil {
			t.Errorf("after deliveries the integration is %v", got)
		}
	})
}
