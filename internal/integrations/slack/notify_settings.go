package slack

import (
	"context"
	"errors"
	"net/http"
	"time"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s handlers) SetNotifications(c *gin.Context) {
	var input SetNotificationsInput
	if !s.bind(c, &input) {
		return
	}
	actor := s.web.Me(c)
	updated, err := s.setNotifications(c.Request.Context(), actor.ID, *input.Enabled)
	if err != nil {
		s.itemError(c, err)
		return
	}
	if updated == 0 {
		s.web.Problem(c, http.StatusConflict, "")
		return
	}
	c.Status(http.StatusNoContent)
}

// setNotifications turns a person's Slack messages on or off, and counts the accounts it changed. Core hears of it in
// the same transaction; off, it drops what waits to be sent to them.
func (h Service) setNotifications(ctx context.Context, person uuid.UUID, enabled bool) (updated int64, err error) {
	err = inTx(ctx, h.plug, func(tx pgx.Tx) error {
		updated, err = h.store.WithTx(tx).SetSlackNotifications(ctx, queries.SetSlackNotificationsParams{PersonID: person, Enabled: enabled})
		if err != nil || updated == 0 {
			return err
		}
		return notificationCore(h.plug).SetAccount(ctx, tx, person, enabled)
	})
	return updated, err
}

// A manual test goes only to the caller's linked account and never touches the notification queue.
func (s handlers) TestNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	actor := s.web.Me(c)
	account, err := s.store.GetSlackAccountStatus(ctx, actor.ID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (account.SlackUserID == nil || !account.Notify) {
		s.web.Problem(c, http.StatusConflict, "")
		return
	}
	if err != nil {
		s.itemError(c, err)
		return
	}
	connection, err := s.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		s.itemError(c, err)
		return
	}
	token, err := s.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		s.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	settings := s.plug.Origin + "/settings/notifications"
	err = kit.SendDM(ctx, kit.Client, string(token), *account.SlackUserID, support.H{
		"text":         "*" + product.Name + " · Test notification*\nSlack direct messages are working. <" + settings + "|Notification settings>",
		"unfurl_links": false, "unfurl_media": false,
	})
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case kit.RecipientGone(err):
		s.web.Problem(c, http.StatusGone, "")
	case errors.Is(err, kit.APIError("missing_scope")):
		s.plug.SaveError(ctx, "Sending a test message", err)
		s.web.Problem(c, http.StatusFailedDependency, "")
	default:
		s.plug.SaveError(ctx, "Sending a test message", err)
		s.web.Problem(c, http.StatusBadGateway, "")
	}
}

type SetNotificationsInput struct {
	Enabled *bool `json:"enabled,omitempty" check:"required"`
}
