package core

import (
	"kam/internal/contracts/auth"
	"kam/internal/core/base"
	"slices"
	"testing"

	"kam/internal/core/accounts"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/codehosts"
	"kam/internal/core/mcp"
	"kam/internal/integrations/github"
	slackprovider "kam/internal/integrations/slack"
)

func TestFlags(t *testing.T) {
	want := map[base.Flag][]string{
		base.OpenWhenArchived: {"/api/v1/projects/:key/archived", "/api/v1/projects/:key/delete", "/api/v1/projects/:key/items/:item/viewed", "/api/v1/projects/:key/items/:item/watch"},
		base.Personal:         {"/api/v1/projects/:key/views", "/api/v1/projects/:key/views/:id", "/api/v1/projects/:key/views/:id/remove", "/api/v1/projects/:key/views/chosen", "/api/v1/projects/:key/items/:item/viewed"},
		base.BeforeLinking:    {"/api/me", "/api/sign-in-providers", "/api/sign-in-providers/:provider/link"},
		base.AnyOrigin:        {oauth.OAuthPath + "/token", oauth.OAuthPath + "/revoke", oauth.MCPPath, mcp.UploadPath + ":token", mcp.DownloadPath + ":token"},
		base.Signed:           {github.WebhookPath, codehosts.CodeHostWebhookPath, codehosts.CodeHostRepositoryWebhookPath, slackprovider.CommandPath, slackprovider.InteractionPath, slackprovider.EventsPath},
	}
	all := Describe().Routes
	// The families of sign-in are known once Describe registered the providers.
	for _, kind := range auth.Kinds() {
		if family, _ := auth.Lookup(kind); family.OpenID {
			want[base.Signed] = append(want[base.Signed], accounts.BackChannelPath(kind))
		}
	}
	for flag, paths := range want {
		var got []string
		for _, route := range all {
			if route.Has(flag) && !slices.Contains(got, route.Path) {
				got = append(got, route.Path)
			}
		}
		// Every route at a listed path has the flag, whatever its method, as the lists matched paths alone.
		for _, route := range all {
			if slices.Contains(paths, route.Path) && !route.Has(flag) {
				t.Errorf("flag %d: %s %s is not marked", flag, route.Method, route.Path)
			}
		}
		slices.Sort(got)
		slices.Sort(paths)
		if !slices.Equal(got, paths) {
			t.Errorf("flag %d marks %v, want %v", flag, got, paths)
		}
	}
}
