// Package github signs people in with an OAuth app of GitHub. It is separate from GitHub as a code host.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"kam/internal/contracts/auth"
	"kam/internal/contracts/provider"

	"golang.org/x/oauth2"
	"kam/internal/platform/product"
)

// Provider is GitHub on the sign-in extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return "github" }

func (Provider) About() provider.About {
	return provider.About{Name: "GitHub", Point: auth.Families.Name}
}

func (p Provider) Register(*provider.Plug) error {
	auth.Families.Implement(p.Kind(), Family)
	return nil
}

var organizationName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,38}$`)

// Family signs in with GitHub, which is no OpenID Connect provider. Its organizations and teams are where people are.
var Family = auth.Family{
	Word: "GitHub",
	Open: func(_ context.Context, config auth.Config) (auth.Method, error) { return open(config), nil },
	Settle: func(s *auth.Settings) string {
		from, ok := auth.Places(s.OnlyFrom, organizationName)
		s.OnlyFrom, s.RolesPath = strings.Join(from, " "), ""
		s.Issuer, s.Scopes = Issuer, "read:user user:email"
		if len(from)+s.Roles > 0 {
			s.Scopes += " read:org"
		}
		if !ok {
			return "Write the organizations as in their address on GitHub, such as acme, with a space between them."
		}
		return ""
	},
}

// Issuer stands for GitHub, which is no OpenID Connect provider and has no issuer of its own.
const Issuer = "https://github.com"

// method signs in with an OAuth app of GitHub. The token is used to read who it is and then forgotten.
type method struct {
	oauth oauth2.Config
	only  []string
}

func open(config auth.Config) auth.Method {
	return method{only: strings.Fields(config.OnlyFrom), oauth: oauth2.Config{ClientID: config.ClientID, ClientSecret: config.ClientSecret, RedirectURL: config.RedirectURL, Scopes: strings.Fields(config.Scopes),
		Endpoint: oauth2.Endpoint{AuthURL: Issuer + "/login/oauth/authorize", TokenURL: Issuer + "/login/oauth/access_token", AuthStyle: oauth2.AuthStyleInParams}}}
}

func (m method) Begin(state, _, verifier string) string {
	return m.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

func (m method) Finish(ctx context.Context, code, _, verifier string) (auth.Identity, error) {
	client := auth.Client()
	token, err := m.oauth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, client), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return auth.Identity{}, err
	}
	get := func(path string, output any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com"+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token.AccessToken)
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("GitHub answered %d for %s", res.StatusCode, path)
		}
		return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(output)
	}
	var user struct {
		ID          int64
		Login, Name string
	}
	if err := get("/user", &user); err != nil {
		return auth.Identity{}, err
	}
	if user.ID <= 0 {
		return auth.Identity{}, errors.New("GitHub did not say who this is")
	}
	// The name of an account can change and be taken by someone else. Its number cannot.
	who := auth.Identity{Issuer: Issuer, Subject: strconv.FormatInt(user.ID, 10), Name: strings.TrimSpace(user.Name), Account: user.Login}
	if who.Name == "" {
		who.Name = user.Login
	}
	if slices.Contains(m.oauth.Scopes, "read:org") {
		if who.Roles, err = places(get); err != nil {
			return auth.Identity{}, err
		}
	}
	if len(m.only) > 0 && !slices.ContainsFunc(m.only, func(name string) bool { return slices.Contains(who.Roles, name) }) {
		return auth.Identity{}, auth.ErrNotFrom
	}
	var emails []struct {
		Email             string
		Primary, Verified bool
	}
	if err := get("/user/emails?per_page=100", &emails); err != nil {
		return auth.Identity{}, err
	}
	for _, one := range emails {
		if one.Primary {
			who.Email, who.EmailVerified = strings.ToLower(strings.TrimSpace(one.Email)), one.Verified
		}
	}
	return who, nil
}

// places are the organizations of someone, such as acme, and their teams, such as acme/support.
func places(get func(string, any) error) ([]string, error) {
	var places []string
	type organization struct{ Login string }
	for page := 1; page <= 10; page++ {
		var found []struct {
			State        string
			Organization organization
		}
		if err := get(fmt.Sprintf("/user/memberships/orgs?state=active&per_page=100&page=%d", page), &found); err != nil {
			return nil, err
		}
		for _, one := range found {
			if one.State == "active" && one.Organization.Login != "" {
				places = append(places, strings.ToLower(one.Organization.Login))
			}
		}
		if len(found) < 100 {
			break
		}
	}
	for page := 1; page <= 10; page++ {
		var found []struct {
			Slug         string
			Organization organization
		}
		if err := get(fmt.Sprintf("/user/teams?per_page=100&page=%d", page), &found); err != nil {
			return nil, err
		}
		for _, one := range found {
			if one.Slug != "" && one.Organization.Login != "" {
				places = append(places, strings.ToLower(one.Organization.Login+"/"+one.Slug))
			}
		}
		if len(found) < 100 {
			break
		}
	}
	return places, nil
}

// Check asks for a token with a code that cannot exist. GitHub then says whether it knows the app and its secret.
func (m method) Check(ctx context.Context) error {
	_, err := m.oauth.Exchange(context.WithValue(ctx, oauth2.HTTPClient, auth.Client()), product.Name+"-test")
	var refused *oauth2.RetrieveError
	switch {
	case !errors.As(err, &refused):
		return err
	case refused.ErrorCode == "bad_verification_code":
		return nil
	case refused.ErrorCode == "incorrect_client_credentials" || refused.Response != nil && refused.Response.StatusCode == http.StatusNotFound:
		return auth.ErrClient
	}
	return err
}
