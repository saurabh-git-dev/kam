package slack

import (
	"context"
	"errors"
	"net/http"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The addresses of Slack's own: where sign-in and an install come back to, and the page of its settings.
const (
	callbackPath = "/api/v1/integrations/slack/account/callback"
	settingsPage = "/settings/integrations/slack"
)

// Hub is Slack as one kam connects it, with what the Plug of that kam hands it.
type Hub struct {
	plug  *provider.Plug
	store *queries.Queries
	core  chat.Core
}

// Bind gives Slack as the kam of the Plug connects it.
func Bind(p *provider.Plug) Hub {
	return Hub{plug: p, store: queries.New(p.DB), core: provider.CoreOf[chat.Core](p)}
}

// The people of kam behind Slack accounts. Which account is whose, the provider's store knows; whether the person is
// active in kam and what they may do, core.

// actor is the person whose Slack account in the connected workspace is this member, while they are active in kam.
// It is pgx.ErrNoRows for anyone else. In tx, the account and the person stay as they are until it ends; tx may be nil.
func (h Hub) actor(ctx context.Context, tx pgx.Tx, team, member string) (uuid.UUID, error) {
	sender, err := h.sender(ctx, tx, team, member)
	return sender.ID, err
}

// sender is actor with whether the person's role includes Pilot.
func (h Hub) sender(ctx context.Context, tx pgx.Tx, team, member string) (chat.Sender, error) {
	q := h.store
	if tx != nil {
		q = q.WithTx(tx)
	}
	person, err := q.LockSlackPerson(ctx, queries.LockSlackPersonParams{TeamID: team, SlackUserID: member})
	if err != nil {
		return chat.Sender{}, err
	}
	return h.core.Sender(ctx, tx, person)
}

// asker is the person whose Slack account this member is, to ask Pilot AI as. It is pgx.ErrNoRows for anyone who is
// not active in kam.
func (h Hub) asker(ctx context.Context, team, member string) (chat.Asker, error) {
	person, err := h.store.SlackPerson(ctx, queries.SlackPersonParams{TeamID: team, SlackUserID: member})
	if err != nil {
		return chat.Asker{}, err
	}
	return h.core.Asker(ctx, person)
}

// searchItems are the cards of up to five items that a member finds by key or title: none for someone kam does not
// know.
func (h Hub) searchItems(ctx context.Context, team, member, search string) ([]chat.Card, error) {
	person, err := h.store.SlackPerson(ctx, queries.SlackPersonParams{TeamID: team, SlackUserID: member})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return h.core.SearchItems(ctx, person, search)
}

// handlers answer Slack's addresses, with the helpers of every controller.
type handlers struct {
	Hub
	web provider.Web
}

// The scopes of what Slack keeps secret. Each has the seal scope of kam in it, and must stay these bytes, or what is
// sealed stops opening. Core seals and opens the bot token, the signing secret and connect links with the same scopes.

// TokenScope is the context of the workspace's bot token.
func TokenScope(seal string) []byte { return []byte("slack-bot:" + seal) }

// SigningScope is the context of the signing secret of the app, with which Slack signs what it sends.
func SigningScope(seal string) []byte { return []byte("slack-signing:" + seal) }

// SignInScope is the context of the client secret of the app, for sign-in and installing.
func SignInScope(seal string) []byte { return []byte("slack-sign-in:" + seal) }

// ConnectScope is the context of a connect link that Pilot gives someone in Slack.
func ConnectScope(seal string) []byte { return []byte("slack-connect:" + seal) }

// AppAccessScope and AppRefreshScope are the contexts of the token pair of Slack's app settings.
func AppAccessScope(seal string) []byte { return []byte("slack-app-access:" + seal) }

func AppRefreshScope(seal string) []byte { return []byte("slack-app-refresh:" + seal) }

func (h Hub) seal(plain string, scope func(string) []byte) []byte {
	return h.plug.Secrets.Seal([]byte(plain), scope(h.plug.SealScope))
}

func (h Hub) open(sealed []byte, scope func(string) []byte) ([]byte, error) {
	return h.plug.Secrets.Open(sealed, scope(h.plug.SealScope))
}

// SignInRedirect is where Slack sends the browser back after sign-in or an install.
func (h Hub) SignInRedirect() string {
	return h.core.Addresses().CallbackOrigin + callbackPath
}

// itemError answers 404 for what is not there, and 500 for the rest.
func (h handlers) itemError(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusNotFound, "")
		return
	}
	h.web.Problem(c, http.StatusInternalServerError, "")
}

// bind reads a JSON body of at most 4096 bytes and holds it to the limits its fields declare.
func (h handlers) bind(c *gin.Context, v any) bool {
	problems, ok := h.web.Read(c, v, 4096)
	return ok && !h.web.Refuse(c, problems...)
}
