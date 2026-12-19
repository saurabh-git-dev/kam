package slack

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func TestVerifySlackSignInIdentity(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	verifier := oidc.NewVerifier(OIDCIssuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}},
		&oidc.Config{ClientID: "123.456"})
	for _, test := range []struct {
		name, audience, nonce, team string
		wantError                   bool
	}{
		{"same workspace", "123.456", "test-nonce", "T123", false},
		{"other workspace", "123.456", "test-nonce", "T456", true},
		{"wrong nonce", "123.456", "other-nonce", "T123", true},
		{"wrong audience", "456.789", "test-nonce", "T123", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT"))
			if err != nil {
				t.Fatal(err)
			}
			claims := jwt.Claims{Issuer: OIDCIssuer, Audience: jwt.Audience{test.audience}, Subject: "U123", Expiry: jwt.NewNumericDate(time.Now().Add(time.Minute))}
			slack := map[string]any{"nonce": test.nonce, "https://slack.com/team_id": test.team, "https://slack.com/user_id": "U123"}
			raw, err := jwt.Signed(signer).Claims(claims).Claims(slack).Serialize()
			if err != nil {
				t.Fatal(err)
			}
			member, err := VerifySignInIdentity(t.Context(), verifier, raw, "test-nonce", "T123")
			if (err != nil) != test.wantError || (err == nil && member != "U123") {
				t.Fatalf("unexpected identity verification: %v", err)
			}
		})
	}
}
