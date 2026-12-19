// Package google signs people in with Google: OpenID Connect with settings that are the same for everyone. Only what
// differs is here.
package google

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"kam/internal/contracts/auth"
	"kam/internal/contracts/provider"
	"kam/internal/signin/openid"

	"golang.org/x/oauth2"
)

// Provider is Google on the sign-in extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return "google" }

func (Provider) About() provider.About {
	return provider.About{Name: "Google", Point: auth.Families.Name}
}

func (p Provider) Register(*provider.Plug) error {
	auth.Families.Implement(p.Kind(), Family)
	return nil
}

var domainName = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{1,62}$`)

// Family signs in with Google. The domains of Google Workspace are where people are.
var Family = auth.Family{
	Word: "Google",
	Open: func(ctx context.Context, config auth.Config) (auth.Method, error) {
		only := strings.Fields(config.OnlyFrom)
		return openid.Open(ctx, config, openid.Hooks{Begin: begin(only), Identity: func(who auth.Identity, claim func(string) string) (auth.Identity, error) {
			return identity(who, claim("hd"), only)
		}})
	},
	Settle: func(s *auth.Settings) string {
		from, ok := auth.Places(s.OnlyFrom, domainName)
		s.OnlyFrom, s.RolesPath = strings.Join(from, " "), ""
		s.Issuer, s.Scopes = Issuer, "openid profile email"
		if !ok {
			return "Write the domains like example.com, with a space between them."
		}
		return ""
	},
}

// Issuer is the same for everyone.
const Issuer = "https://accounts.google.com"

// begin asks Google to show only the accounts of the one allowed domain. What counts is the check when they come back.
func begin(only []string) []oauth2.AuthCodeOption {
	if len(only) != 1 {
		return nil
	}
	return []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("hd", only[0])}
}

// identity uses the hd claim, because only it says which company an account belongs to. The address does not.
func identity(who auth.Identity, domain string, only []string) (auth.Identity, error) {
	domain = strings.ToLower(domain)
	if len(only) > 0 && !slices.Contains(only, domain) {
		return auth.Identity{}, auth.ErrNotFrom
	}
	if domain != "" {
		who.Roles = []string{domain}
	}
	// Google confirms an address of its own or of a Workspace domain. Others were checked once, but can belong to someone else now.
	who.EmailWeak = domain == "" && !strings.HasSuffix(who.Email, "@gmail.com")
	return who, nil
}
