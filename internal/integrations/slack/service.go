package slack

import (
	"context"
	"errors"
	"net/http"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	callbackPath = "/api/v1/integrations/slack/account/callback"
	settingsPage = "/settings/integrations/slack"
)

// Service is the Slack provider bound to the Plug of this kam.
type Service struct {
	plug   *provider.Plug
	store  *queries.Queries
	pilot  pilot.Core
	people host.People
	items  host.Items
	files  host.Files
	brand  host.Brand
	// threads are the Slack threads linked to work items, which core keeps.
	threads host.ExternalConversations
}

func NewService(p *provider.Plug) Service {
	return Service{plug: p, store: queries.New(p.DB), pilot: provider.CoreOf[pilot.Core](p), people: p.Host.People, items: p.Host.Items,
		files: p.Host.Files, brand: p.Host.Brand, threads: p.Host.ExternalConversations}
}

// as gives the host services bound to person, the person of kam whose rights apply to every call of them.
func (h Service) as(person uuid.UUID) host.PersonServices {
	return h.plug.Host.As(person)
}

// The people of kam behind Slack accounts. Which account is whose, the provider's store knows; whether the person is
// active in kam and what they may do, core.

// actor is the person whose Slack account in the connected workspace is this member, while they are active in kam.
// It is pgx.ErrNoRows for anyone else. In tx, the account and the person stay as they are until it ends; tx may be nil.
func (h Service) actor(ctx context.Context, team, member string) (uuid.UUID, error) {
	sender, err := h.sender(ctx, team, member)
	return sender.ID, err
}

func (h Service) sender(ctx context.Context, team, member string) (host.Sender, error) {
	person, err := h.store.LockSlackPerson(ctx, queries.LockSlackPersonParams{TeamID: team, SlackUserID: member})
	if err != nil {
		return host.Sender{}, err
	}
	return h.people.Sender(ctx, person)
}

// actorInTx is actor, with the member's link and the person kept as they are until the unit of work ends.
func (h Service) actorInTx(ctx context.Context, work host.Tx, team, member string) (uuid.UUID, error) {
	sender, err := h.senderInTx(ctx, work, team, member)
	return sender.ID, err
}

// senderInTx is sender, with the member's link and the person kept as they are until the unit of work ends.
func (h Service) senderInTx(ctx context.Context, work host.Tx, team, member string) (host.Sender, error) {
	person, err := h.store.WithTx(work.Tx()).LockSlackPerson(ctx, queries.LockSlackPersonParams{TeamID: team, SlackUserID: member})
	if err != nil {
		return host.Sender{}, err
	}
	return work.People().Sender(ctx, person)
}

// asker is the person whose Slack account this member is, to ask Pilot AI as. It is pgx.ErrNoRows for anyone who is
// not active in kam.
func (h Service) asker(ctx context.Context, team, member string) (pilot.Asker, error) {
	person, err := h.store.SlackPerson(ctx, queries.SlackPersonParams{TeamID: team, SlackUserID: member})
	if err != nil {
		return pilot.Asker{}, err
	}
	return h.pilot.Asker(ctx, person)
}

// searchItems are the cards of up to five items that a member finds by key or title: none for someone kam does not
// know.
func (h Service) searchItems(ctx context.Context, team, member, search string) ([]host.Card, error) {
	person, err := h.store.SlackPerson(ctx, queries.SlackPersonParams{TeamID: team, SlackUserID: member})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return h.as(person).Items.SearchItems(ctx, search)
}

type handlers struct {
	Service
	web provider.Web
}

// The scopes of what Slack keeps secret. Each has the seal scope of kam in it, and must stay these bytes, or what is
// sealed stops opening. Core seals and opens the bot token, the signing secret and connect links with the same scopes.

func TokenScope(seal string) []byte { return []byte("slack-bot:" + seal) }

func SigningScope(seal string) []byte { return []byte("slack-signing:" + seal) }

func SignInScope(seal string) []byte { return []byte("slack-sign-in:" + seal) }

func ConnectScope(seal string) []byte { return []byte("slack-connect:" + seal) }

func AppAccessScope(seal string) []byte { return []byte("slack-app-access:" + seal) }

func AppRefreshScope(seal string) []byte { return []byte("slack-app-refresh:" + seal) }

func (h Service) seal(plain string, scope func(string) []byte) []byte {
	return h.plug.Secrets.Seal([]byte(plain), scope(h.plug.SealScope))
}

func (h Service) open(sealed []byte, scope func(string) []byte) ([]byte, error) {
	return h.plug.Secrets.Open(sealed, scope(h.plug.SealScope))
}

func (h Service) SignInRedirect() string {
	return h.addresses().callback + callbackPath
}

func (h handlers) itemError(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusNotFound, "")
		return
	}
	if refusal, ok := errors.AsType[support.Refusal](err); ok {
		h.web.Problem(c, http.StatusConflict, string(refusal))
		return
	}
	h.web.Problem(c, http.StatusInternalServerError, "")
}

func (h handlers) bind(c *gin.Context, v any) bool {
	problems, ok := h.web.Read(c, v, 4096)
	return ok && !h.web.Refuse(c, problems...)
}

// Sealed are the saved secrets of the Slack app.
func (Provider) Sealed(ctx context.Context, p *provider.Plug) ([]provider.Sealed, error) {
	about := map[string]struct {
		what  string
		scope func(string) []byte
	}{
		"bot":         {"The bot token of the Slack app", TokenScope},
		"signing":     {"The signing secret of the Slack app", SigningScope},
		"sign-in":     {"The client secret of the Slack app", SignInScope},
		"app-refresh": {"The configuration token of the Slack app", AppRefreshScope},
	}
	rows, err := NewService(p).store.SealedSecrets(ctx)
	sealed := make([]provider.Sealed, len(rows))
	for i, row := range rows {
		one := about[row.Scope]
		sealed[i] = provider.Sealed{What: one.what, Value: row.Value, Scope: one.scope(p.SealScope)}
	}
	return sealed, err
}
