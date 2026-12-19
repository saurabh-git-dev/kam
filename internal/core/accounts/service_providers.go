package accounts

import (
	"context"
	"errors"
	"log"
	"slices"
	"strings"
	"time"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/access"
	"kam/internal/core/accounts/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// KeepsSignIn refuses a change that leaves people, or everyone with the Root role, without a way to sign in.
func KeepsSignIn(ctx context.Context, tx pgx.Tx) error {
	q := queries.New(tx)
	settings, err := shared.New(tx).InstanceSettings(ctx)
	if err != nil {
		return err
	}
	if !settings.PasswordLogin {
		providers, err := q.EnabledProviders(ctx)
		if err != nil {
			return err
		}
		if len(providers) == 0 {
			return support.Kept("One way to sign in has to stay on. Switch on passwords or another sign-in method first.")
		}
	}
	if !settings.HasRoot {
		return support.Kept("Nobody with the Root role could sign in after this. Sign in with another method once, so that your account is connected to it.")
	}
	return nil
}

// SignInPath is where signing in with a kind of provider starts and comes back, such as /api/auth/github/callback.
func SignInPath(kind string) string { return "/api/auth/" + kind }

// BackChannelPath is where a provider of OpenID Connect tells that someone signed out there. Admins gave it to their
// providers, so it stays at the address of the family oidc.
var BackChannelPath = SignInPath("oidc") + "/logout/:provider"

// BackChannelURL is that address for one provider, to enter at the provider.
func (s Service) BackChannelURL(provider uuid.UUID) string {
	return s.Origin + SignInPath("oidc") + "/logout/" + provider.String()
}

func SecretScope(provider uuid.UUID) []byte { return []byte("sign-in provider " + provider.String()) }

func (s Service) ProviderConfig(row queries.SignInProvider) (auth.Config, error) {
	config := auth.Config{Kind: row.Kind, OnlyFrom: row.OnlyFrom, Issuer: row.Issuer, ClientID: row.ClientID, RedirectURL: s.Origin + SignInPath(row.Kind) + "/callback", Scopes: row.Scopes, RolesPath: row.RolesPath}
	if len(row.SealedSecret) > 0 {
		secret, err := s.IntegrationCipher.Open(nil, nil, row.SealedSecret, SecretScope(row.ID))
		if err != nil {
			return config, err
		}
		config.ClientSecret = string(secret)
	}
	return config, nil
}

func (s Service) EnabledProvider(ctx context.Context, id uuid.UUID) (queries.SignInProvider, auth.Method, error) {
	row, err := s.Queries.SignInProvider(ctx, id)
	if err != nil {
		return row, nil, err
	}
	if !row.Enabled {
		return row, nil, errors.New("the provider is switched off")
	}
	config, err := s.ProviderConfig(row)
	if err != nil {
		return row, nil, err
	}
	method, err := s.Methods.Get(ctx, id.String(), config)
	return row, method, err
}

// A refusal is a reason that the sign-in page can explain.
type Refusal string

func (r Refusal) Error() string { return "sign-in refused: " + string(r) }

// ProviderSession is what a web session keeps of the provider's session, so that signing out can follow it.
type ProviderSession struct {
	Provider uuid.UUID
	// Session is the sid, SealedIDToken the ID token and SealedRefreshToken the refresh token, sealed. Any may be missing.
	Session                           string
	SealedIDToken, SealedRefreshToken []byte
}

func IDTokenScope(provider uuid.UUID) []byte { return []byte("ID token of " + provider.String()) }

func RefreshTokenScope(provider uuid.UUID) []byte {
	return []byte("refresh token of " + provider.String())
}

// SignInWithProvider finds the account, and says what to keep of the provider's own session.
func (s Service) SignInWithProvider(ctx context.Context, id uuid.UUID, code string, flow auth.Flow) (uuid.UUID, ProviderSession, error) {
	from := ProviderSession{Provider: id}
	provider, method, err := s.EnabledProvider(ctx, id)
	if err != nil {
		return uuid.Nil, from, err
	}
	who, err := method.Finish(ctx, code, flow.Nonce, flow.Verifier)
	if errors.Is(err, auth.ErrNotFrom) {
		return uuid.Nil, from, Refusal("from")
	}
	if err != nil {
		return uuid.Nil, from, err
	}
	from.Session = who.Session
	// Only a provider that kam may sign out at needs the token back.
	if who.IDToken != "" && provider.SignOutThere && openID(provider.Kind) {
		from.SealedIDToken = s.IntegrationCipher.Seal(nil, nil, []byte(who.IDToken), IDTokenScope(id))
	}
	if who.RefreshToken != "" && provider.FollowSession && openID(provider.Kind) {
		from.SealedRefreshToken = s.IntegrationCipher.Seal(nil, nil, []byte(who.RefreshToken), RefreshTokenScope(id))
	}
	var person uuid.UUID
	var refused Refusal
	var pending PendingLink
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		person, refused, err = admit(ctx, q, provider, who)
		if err != nil || refused != offerLink {
			return err
		}
		// The account exists already. It is linked only once that account signs in, so nothing else happens now.
		pending.Token = support.Token()
		return q.AddPendingLink(ctx, queries.AddPendingLinkParams{TokenHash: support.Digest(pending.Token), ProviderID: provider.ID, PersonID: person,
			Issuer: who.Issuer, Subject: who.Subject, Account: who.Account})
	})
	switch {
	case err != nil:
	case refused == offerLink:
		return uuid.Nil, from, pending
	case refused != "":
		err = refused
	}
	return person, from, err
}

// offerLink is what admit says when the provider's verified address belongs to an account that exists already.
const offerLink Refusal = "exists"

// PendingLink means that a first sign-in through a provider found an existing account. The token goes in a cookie; the
// identity is linked once that account signs in.
type PendingLink struct{ Token string }

func (PendingLink) Error() string {
	return "the account exists already: sign in to it to link this provider"
}

// LinkPending links the identity that a pending link kept, when the person who signed in is the one it found. It is used
// once either way. It answers the provider when it linked.
func (s Service) LinkPending(ctx context.Context, token string, person uuid.UUID) (uuid.UUID, error) {
	linked := uuid.Nil
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		pending, err := q.TakePendingLink(ctx, support.Digest(token))
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (!pending.Live || pending.PersonID != person) {
			return nil
		}
		if err != nil {
			return err
		}
		provider, err := q.SignInProvider(ctx, pending.ProviderID)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && !provider.Enabled {
			return nil
		}
		if err != nil {
			return err
		}
		// Someone else may have linked this identity in the meantime. Then nothing changes.
		if _, err := q.PersonByIdentity(ctx, queries.PersonByIdentityParams{Issuer: pending.Issuer, Subject: pending.Subject}); err == nil {
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if err := q.AddOIDCIdentity(ctx, queries.AddOIDCIdentityParams{Issuer: pending.Issuer, Subject: pending.Subject, PersonID: person, Account: pending.Account}); err != nil {
			return err
		}
		linked = provider.ID
		return s.Shared().WithTx(tx).AddHistory(ctx, shared.AddHistoryParams{ActorID: support.Maybe(person), Action: "Linked " + provider.Name + " after verifying the account",
			SubjectID: support.Maybe(person)})
	})
	return linked, err
}

// ErrProviderEnded means that a web session followed the provider's session, which is over.
var ErrProviderEnded = errors.New("the session at the provider ended")

// FollowProvider keeps a web session in step with the provider's session, when it came from a provider that follows it. Someone
// who used the page since the last time renews the provider's session as well, and the renewed ID token gives the role and
// name as at sign-in. Otherwise kam only asks whether it is still on, so a page left open does not keep it alive. When it is
// over, or the provider no longer lets the person in, the web session ends. A provider that cannot be reached ends nothing.
func (s Service) FollowProvider(ctx context.Context, grant uuid.UUID, used bool) error {
	turn, err := s.Queries.ClaimProviderCheck(ctx, grant)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	refresh, err := s.IntegrationCipher.Open(nil, nil, turn.SealedRefreshToken, RefreshTokenScope(turn.ProviderID))
	if err != nil {
		return err
	}
	provider, method, err := s.EnabledProvider(ctx, turn.ProviderID)
	follow, ok := method.(auth.Follow)
	if err != nil || !ok {
		return err
	}
	ended := false
	if used {
		newRefresh, who, err := follow.Refresh(ctx, string(refresh))
		switch {
		case errors.Is(err, auth.ErrSessionEnded):
			ended = true
		case err != nil && newRefresh == "":
			log.Printf("Provider %s could not renew a session: %v", turn.ProviderID, err)
		default:
			// The provider took the old refresh token already, so the new one is kept even when its ID token was not right.
			if err != nil {
				log.Printf("Provider %s renewed a session with an ID token that was not right: %v", turn.ProviderID, err)
			}
			note := queries.NoteProviderTokensParams{ID: grant}
			if newRefresh != "" {
				note.SealedRefreshToken = s.IntegrationCipher.Seal(nil, nil, []byte(newRefresh), RefreshTokenScope(turn.ProviderID))
			}
			err = s.Tx(ctx, func(tx pgx.Tx) error {
				q := s.Queries.WithTx(tx)
				if who != nil {
					note.SealedIDToken = s.IntegrationCipher.Seal(nil, nil, []byte(who.IDToken), IDTokenScope(turn.ProviderID))
					// The same as signing in again: the role table and the switches of the provider decide.
					person, refused, err := admit(ctx, q, provider, *who)
					if err != nil {
						return err
					}
					ended = refused != "" || person != turn.PersonID
				}
				return q.NoteProviderTokens(ctx, note)
			})
			if err != nil {
				return err
			}
		}
	} else {
		active, err := follow.Active(ctx, string(refresh))
		if err != nil {
			log.Printf("Provider %s could not say whether a session is on: %v", turn.ProviderID, err)
		}
		ended = err == nil && !active
	}
	if !ended {
		return nil
	}
	if err := s.Queries.EndGrant(ctx, grant); err != nil {
		return err
	}
	return ErrProviderEnded
}

// ErrNoSignOut means that the provider does not end sessions from its side.
var ErrNoSignOut = errors.New("the provider does not sign people out here")

// openID says whether a provider is of a family that an admin sets up for OpenID Connect.
func openID(kind string) bool {
	family, _ := auth.Lookup(kind)
	return family.OpenID
}

// EndProviderSessions ends the sessions that a provider says ended there.
func (s Service) EndProviderSessions(ctx context.Context, id uuid.UUID, token string) (int64, error) {
	row, method, err := s.EnabledProvider(ctx, id)
	if err != nil {
		return 0, err
	}
	out, ok := method.(auth.SignOut)
	if !ok || !openID(row.Kind) {
		return 0, ErrNoSignOut
	}
	subject, session, err := out.LogoutToken(ctx, token)
	if err != nil {
		return 0, err
	}
	return s.Queries.EndProviderSessions(ctx, queries.EndProviderSessionsParams{ProviderID: id, ProviderSession: session, Subject: subject})
}

// SignOutAddress is where the browser goes to sign out at the provider as well, or "" when it does not. With the sealed ID
// token of the session the provider signs out without asking again.
func (s Service) SignOutAddress(ctx context.Context, id uuid.UUID, sealedIDToken []byte) string {
	_, method, err := s.EnabledProvider(ctx, id)
	out, ok := method.(auth.SignOut)
	if !ok || err != nil {
		return ""
	}
	var hint string
	if len(sealedIDToken) > 0 {
		if token, err := s.IntegrationCipher.Open(nil, nil, sealedIDToken, IDTokenScope(id)); err == nil {
			hint = string(token)
		}
	}
	return out.EndSession(s.Origin+"/login", hint)
}

// LinkProvider adds a provider to the account of someone who is signed in. They prove the provider account is theirs by
// signing in there, so its address does not need to match.
func (s Service) LinkProvider(ctx context.Context, id uuid.UUID, code string, flow auth.Flow, person uuid.UUID) error {
	_, method, err := s.EnabledProvider(ctx, id)
	if err != nil {
		return err
	}
	who, err := method.Finish(ctx, code, flow.Nonce, flow.Verifier)
	if errors.Is(err, auth.ErrNotFrom) {
		return Refusal("from")
	}
	if err != nil {
		return err
	}
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		known, err := q.PersonByIdentity(ctx, queries.PersonByIdentityParams{Issuer: who.Issuer, Subject: who.Subject})
		switch {
		case err == nil && known.ID == person:
			return q.NoteIdentityAccount(ctx, queries.NoteIdentityAccountParams{Account: who.Account, Issuer: who.Issuer, Subject: who.Subject})
		case err == nil:
			return Refusal("taken")
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		if err := q.AddOIDCIdentity(ctx, queries.AddOIDCIdentityParams{Issuer: who.Issuer, Subject: who.Subject, PersonID: person, Account: who.Account}); err != nil {
			return err
		}
		return s.Shared().WithTx(tx).AddHistory(ctx, shared.AddHistoryParams{ActorID: support.Maybe(person), Action: "Linked a sign-in provider", SubjectID: support.Maybe(person)})
	})
}

// SignedInAgain checks a fresh sign-in at a provider that confirms it is the person: the identity linked to them, signed in
// at the provider in the last two minutes. It links and changes nothing.
func (s Service) SignedInAgain(ctx context.Context, id uuid.UUID, code string, flow auth.Flow, person uuid.UUID) error {
	_, method, err := s.EnabledProvider(ctx, id)
	if err != nil {
		return err
	}
	who, err := method.Finish(ctx, code, flow.Nonce, flow.Verifier)
	if errors.Is(err, auth.ErrNotFrom) {
		return Refusal("other")
	}
	if err != nil {
		return err
	}
	if ago := time.Since(who.SignedInAt); who.SignedInAt.IsZero() || ago > 2*time.Minute || ago < -time.Minute {
		return Refusal("stale")
	}
	known, err := s.Queries.PersonByIdentity(ctx, queries.PersonByIdentityParams{Issuer: who.Issuer, Subject: who.Subject})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && known.ID != person {
		return Refusal("other")
	}
	return err
}

// admit finds or creates the account for someone a provider vouches for, and gives them the role from its table. A refusal
// is apart from errors, because a role that the provider took away is removed either way.
func admit(ctx context.Context, q *queries.Queries, provider queries.SignInProvider, who auth.Identity) (uuid.UUID, Refusal, error) {
	rows, err := q.ProviderRoles(ctx, provider.ID)
	if err != nil {
		return uuid.Nil, "", err
	}
	role := roleFor(rows, who.Roles)
	known, err := q.PersonByIdentity(ctx, queries.PersonByIdentityParams{Issuer: who.Issuer, Subject: who.Subject})
	person := known.ID
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		var refused Refusal
		if person, refused, err = join(ctx, q, provider, who, role, len(rows) == 0 || role != ""); err != nil || refused != "" {
			return person, refused, err
		}
	case err != nil:
		return uuid.Nil, "", err
	case !known.Active:
		return uuid.Nil, "account", nil
	default:
		if err := q.NoteIdentityAccount(ctx, queries.NoteIdentityAccountParams{Account: who.Account, Issuer: who.Issuer, Subject: who.Subject}); err != nil {
			return uuid.Nil, "", err
		}
		// A new account already has the name from the provider.
		if name := strings.TrimSpace(who.Name); provider.SyncName && name != "" {
			if err := q.SyncPersonName(ctx, queries.SyncPersonNameParams{Name: name, ID: person}); err != nil {
				return uuid.Nil, "", err
			}
		}
	}
	now, err := q.AccountRole(ctx, person)
	if err != nil {
		return uuid.Nil, "", err
	}
	// Without a table, roles are managed in kam. Root always is. Without sync, the table only gives a first role.
	if len(rows) > 0 && now != access.RootRole && (provider.SyncRoles || now == "") {
		if now = role; role == "" {
			err = q.DropProviderRole(ctx, queries.DropProviderRoleParams{PersonID: person, ProviderID: provider.ID})
		} else {
			err = q.GiveProviderRole(ctx, queries.GiveProviderRoleParams{PersonID: person, Role: role, ProviderID: provider.ID})
		}
		if err != nil {
			return uuid.Nil, "", err
		}
	}
	if now == "" {
		return uuid.Nil, "role", nil
	}
	return person, "", nil
}

func ignoreMissing(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}

// join connects a provider account to kam for the first time. An existing account is never joined here: the person is
// asked to sign in to that account first (offerLink, with that account). Otherwise a provider could take over accounts by
// claiming someone's address.
func join(ctx context.Context, q *queries.Queries, provider queries.SignInProvider, who auth.Identity, role string, welcome bool) (uuid.UUID, Refusal, error) {
	if who.Email == "" || !who.EmailVerified {
		return uuid.Nil, "email", nil
	}
	person := uuid.Nil
	existing, err := q.PersonByEmail(ctx, who.Email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, "", err
	}
	if !welcome {
		now, err := "", err
		if existing.ID != uuid.Nil {
			now, err = q.AccountRole(ctx, existing.ID)
		}
		// Someone who is Root already needs no role from the table, and nor does someone with a role when roles are not synced.
		if now != access.RootRole && (provider.SyncRoles || now == "") {
			return uuid.Nil, "role", ignoreMissing(err)
		}
	}
	switch {
	case err == nil:
		if who.EmailWeak || !existing.Active {
			return uuid.Nil, "account", nil
		}
		return existing.ID, offerLink, nil
	case !provider.CreatePeople:
		return uuid.Nil, "account", nil
	case role == "":
		// Nobody is added without a role, also when an older provider has no role table.
		return uuid.Nil, "role", nil
	default:
		name := who.Name
		if !support.ValidName(name) {
			name, _, _ = strings.Cut(who.Email, "@")
		}
		if person, err = q.CreatePerson(ctx, queries.CreatePersonParams{Name: name, Email: who.Email}); err != nil {
			return uuid.Nil, "", err
		}
		// An account from a provider signs in through providers, until someone who manages accounts allows a password.
		if err = q.AllowPassword(ctx, queries.AllowPasswordParams{ID: person, Allowed: false}); err != nil {
			return uuid.Nil, "", err
		}
	}
	return person, "", q.AddOIDCIdentity(ctx, queries.AddOIDCIdentityParams{Issuer: who.Issuer, Subject: who.Subject, PersonID: person, Account: who.Account})
}

// roleFor reads the role table from the top. The first row that matches counts, and an empty value matches everyone.
func roleFor(rows []queries.ProviderRolesRow, values []string) string {
	for _, row := range rows {
		if row.Value == "" || slices.Contains(values, row.Value) {
			return row.Role
		}
	}
	return ""
}
