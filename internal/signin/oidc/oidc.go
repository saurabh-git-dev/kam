// Package oidc signs people in with any OpenID Connect provider that an admin sets up, such as Keycloak.
package oidc

import (
	"context"
	"strings"

	"kam/internal/contracts/points/auth"
	"kam/internal/contracts/provider"
	"kam/internal/signin/openid"
)

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Driver.ID }

func (Provider) About() provider.About {
	return provider.About{Name: Driver.Name, Points: []string{auth.Drivers.Name}}
}

func (Provider) Register(*provider.Plug) error {
	auth.Implement(Driver)
	return nil
}

var Driver = auth.Driver{
	ID:   "oidc",
	Name: "OpenID Connect",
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
