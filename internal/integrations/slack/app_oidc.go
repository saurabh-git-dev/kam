package slack

import (
	"context"
	"crypto/subtle"
	"errors"
	"regexp"

	kit "kam/internal/libs/slack"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

const OIDCIssuer = "https://slack.com"

var ClientID = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)

var OIDCKeys = oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), kit.Client), OIDCIssuer+"/openid/connect/keys")

func OAuthConfig(clientID, secret, redirect string) oauth2.Config {
	return oauth2.Config{
		ClientID: clientID, ClientSecret: secret, RedirectURL: redirect,
		Scopes: []string{oidc.ScopeOpenID, "profile"},
		Endpoint: oauth2.Endpoint{
			AuthURL: OIDCIssuer + "/openid/connect/authorize", TokenURL: OIDCIssuer + "/api/openid.connect.token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}
}

func VerifySignInIdentity(ctx context.Context, verifier *oidc.IDTokenVerifier, raw, nonce, team string) (string, error) {
	id, err := verifier.Verify(ctx, raw)
	if err != nil {
		return "", err
	}
	var claims struct {
		TeamID string `json:"https://slack.com/team_id"`
		UserID string `json:"https://slack.com/user_id"`
	}
	if id.Claims(&claims) != nil || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(nonce)) != 1 ||
		claims.TeamID != team || !kit.MemberID.MatchString(id.Subject) || (claims.UserID != "" && claims.UserID != id.Subject) {
		return "", errors.New("Slack ID token did not match this linking session")
	}
	return id.Subject, nil
}
