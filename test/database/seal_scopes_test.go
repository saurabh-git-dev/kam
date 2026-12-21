package database

import (
	"kam/internal/core/app"
	"kam/internal/integrations/github"
	slackprovider "kam/internal/integrations/slack"
	"testing"

	"kam/internal/core/notifications"
	"kam/internal/core/pilot"

	"github.com/google/uuid"
)

// Secrets sealed when kam had workspaces named the workspace "default" in their scope. The scopes must stay these bytes, or
// the stored GitHub, Slack, AI and push secrets stop opening.
func TestSealScopes(t *testing.T) {
	person := uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	for _, c := range []struct{ got, want string }{
		{string(github.UserTokenScope(app.SealScope, person.String())), "github-user:default:" + person.String()},
		{string(github.PKCEScope(app.SealScope, person.String())), "github-pkce:default:" + person.String()},
		{string(github.SecretScope(app.SealScope, 12)), "github:default:12"},
		{string(github.AppScope(app.SealScope)), "github-app:default"},
		{string(slackprovider.TokenScope(app.SealScope)), "slack-bot:default"},
		{string(slackprovider.SigningScope(app.SealScope)), "slack-signing:default"},
		{string(slackprovider.SignInScope(app.SealScope)), "slack-sign-in:default"},
		{string(slackprovider.ConnectScope(app.SealScope)), "slack-connect:default"},
		{string(slackprovider.AppAccessScope(app.SealScope)), "slack-app-access:default"},
		{string(slackprovider.AppRefreshScope(app.SealScope)), "slack-app-refresh:default"},
		{string(pilot.KeyScope("anthropic")), "anthropic-key:default"},
		{string(notifications.PushKeyScope()), "push-key:default"},
		{string(notifications.PushDeviceScope(person)), "push-device:default:" + person.String()},
	} {
		if c.got != c.want {
			t.Errorf("scope %q, want %q", c.got, c.want)
		}
	}
}
