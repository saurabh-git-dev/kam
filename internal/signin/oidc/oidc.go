// Package oidc signs people in with any OpenID Connect provider that an admin sets up, such as Keycloak.
package oidc

import (
	"context"
	"strings"

	"kam/internal/contracts/auth"
	"kam/internal/contracts/provider"
	"kam/internal/signin/openid"
)

// Provider is OpenID Connect on the sign-in extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return "oidc" }

func (Provider) About() provider.About {
	return provider.About{Name: "OpenID Connect", Point: auth.Families.Name}
}

func (p Provider) Register(*provider.Plug) error {
	auth.Families.Implement(p.Kind(), Family)
	return nil
}

// Family signs in with a provider at the issuer an admin gives, with the scopes they choose.
var Family = auth.Family{
	Word: "OpenID",
	Open: func(ctx context.Context, config auth.Config) (auth.Method, error) {
		return openid.Open(ctx, config, openid.Hooks{SignInAgain: true})
	},
	Settle: func(s *auth.Settings) string {
		scopes := []string{"openid"}
		for scope := range strings.FieldsSeq(s.Scopes) {
			if scope != "openid" {
				scopes = append(scopes, scope)
			}
		}
		s.OnlyFrom, s.Scopes = "", strings.Join(scopes, " ")
		return ""
	},
	OpenID: true,
}
