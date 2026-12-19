package oauth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"kam/internal/core/accounts/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// The OAuth layer. It follows OAuth 2.1: a one-time code with PKCE for apps that act for a person, a client ID and secret
// for machines, and refresh tokens that change at every use. Tokens are random values, and only their hashes are stored.
//
// The web app uses the same tokens, but gets them in cookies that scripts in the page cannot read. No other app can.

const (
	MCPPath      = "/mcp"
	OAuthPath    = "/api/oauth"
	ResourcePath = "/.well-known/oauth-protected-resource"
	WebApp       = "web"
)

// db is the database or the transaction of the change.
func NewTokens(ctx context.Context, db queries.DBTX, grant uuid.UUID) (access, refresh string, err error) {
	q := queries.New(db)
	access, refresh = support.Token(), support.Token()
	if err = q.AddOAuthToken(ctx, queries.AddOAuthTokenParams{TokenHash: support.Digest(access), GrantID: grant}); err == nil {
		err = q.AddOAuthToken(ctx, queries.AddOAuthTokenParams{TokenHash: support.Digest(refresh), GrantID: grant, Refresh: true})
	}
	return access, refresh, err
}

// ErrGrant is for a code or refresh token that does not work, whatever the reason is.
var ErrGrant = errors.New("invalid grant")

// Renew exchanges a refresh token for new tokens. A token that was replaced a while ago has been copied, and then nobody
// can tell which of the two is the thief. So the whole sign-in ends.
func (s Service) Renew(ctx context.Context, app, token string) (access, refresh string, write bool, err error) {
	copied := false
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		row, err := q.RefreshToken(ctx, queries.RefreshTokenParams{TokenHash: support.Digest(token), AppID: app})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrGrant
		}
		if err != nil {
			return err
		}
		if row.Copied {
			copied = true
			return q.EndGrant(ctx, row.GrantID)
		}
		if err := q.ReplaceRefreshToken(ctx, support.Digest(token)); err != nil {
			return err
		}
		write = Writes(row.Rights)
		access, refresh, err = NewTokens(ctx, tx, row.GrantID)
		return err
	})
	if err == nil && copied {
		log.Printf("A refresh token of %s was used again after it was replaced. That sign-in was ended.", app)
		err = ErrGrant
	}
	return access, refresh, write, err
}

func (s Service) MachineToken(ctx context.Context, app string, rights []string) (string, error) {
	access := support.Token()
	return access, s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		grant, err := q.MachineGrant(ctx, queries.MachineGrantParams{AppID: app, Rights: rights})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrGrant
		}
		if err != nil {
			return err
		}
		return q.AddOAuthToken(ctx, queries.AddOAuthTokenParams{TokenHash: support.Digest(access), GrantID: grant})
	})
}

var verifierFormat = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

var challengeFormat = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// UseCodeGrant exchanges the code from an approval. A code that comes a second time was stolen by one of the two, so what
// the first one got ends as well.
func (s Service) UseCodeGrant(ctx context.Context, app queries.OAuthAppRow, form url.Values) (access, refresh string, write bool, err error) {
	hash := support.Digest(form.Get("code"))
	again := false
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		row, err := q.OAuthCode(ctx, queries.OAuthCodeParams{CodeHash: hash, AppID: app.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrGrant
		}
		if err != nil {
			return err
		}
		if row.Used {
			again = true
			if row.GrantID.Valid {
				return q.EndGrant(ctx, row.GrantID.Bytes)
			}
			return nil
		}
		verifier := form.Get("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		right := subtle.ConstantTimeCompare([]byte(base64.RawURLEncoding.EncodeToString(sum[:])), []byte(row.Challenge)) == 1
		if row.Expired || !verifierFormat.MatchString(verifier) || !right || form.Has("redirect_uri") && form.Get("redirect_uri") != row.Redirect {
			return ErrGrant
		}
		grant, err := q.StartGrant(ctx, queries.StartGrantParams{AppID: app.ID, PersonID: row.PersonID, Rights: row.Rights, OnlyMcp: row.OnlyMcp})
		if err != nil {
			return err
		}
		if err := q.UseOAuthCode(ctx, queries.UseOAuthCodeParams{CodeHash: hash, GrantID: pgtype.UUID{Bytes: grant, Valid: true}}); err != nil {
			return err
		}
		write = Writes(row.Rights)
		access, refresh, err = NewTokens(ctx, tx, grant)
		return err
	})
	if err == nil && again {
		log.Printf("A code of %s was used twice. What it gave access to was ended.", app.ID)
		err = ErrGrant
	}
	return access, refresh, write, err
}

// WantsWrite reads a scope. Names that kam does not know are left out, as the standard allows.
func WantsWrite(scope string, otherwise bool) (write, known bool) {
	if strings.TrimSpace(scope) == "" {
		return otherwise, true
	}
	names := strings.Fields(scope)
	write = slices.Contains(names, "write")
	return write, write || slices.Contains(names, "read")
}

// NewSecret gives an app another secret. The earlier ones work for another day, or end now with all that they opened.
func NewSecret(ctx context.Context, db queries.DBTX, app string, now bool) (string, error) {
	q := queries.New(db)
	hours := int32(24)
	if now {
		hours = 0
	}
	if err := q.EndAppSecrets(ctx, queries.EndAppSecretsParams{AppID: app, Hours: hours}); err != nil {
		return "", err
	}
	if now {
		// Whoever has the old secret may have tokens as well.
		if err := q.EndAppGrants(ctx, app); err != nil {
			return "", err
		}
	}
	secret := support.Token()
	return secret, q.AddAppSecret(ctx, queries.AddAppSecretParams{AppID: app, Hash: support.Digest(secret)})
}

var notInSlug = regexp.MustCompile(`[^a-z0-9]+`)

// NewAppID keeps the name readable, for logs and for adding a machine to a project.
func NewAppID(name string) string {
	slug := strings.Trim(notInSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		slug = "app"
	}
	if len(slug) > 30 {
		slug = strings.Trim(slug[:30], "-")
	}
	return slug + "-" + hex.EncodeToString(support.Digest(support.Token())[:4])
}

func ScopeText(write bool) string {
	if write {
		return "read write"
	}
	return "read"
}

// Ours checks the service that a token is asked for. A token for another service must never come from here.
func (s Service) Ours(resource string) bool {
	return resource == "" || resource == s.Origin || strings.HasPrefix(resource, s.Origin+"/") && !strings.Contains(resource, "#")
}
