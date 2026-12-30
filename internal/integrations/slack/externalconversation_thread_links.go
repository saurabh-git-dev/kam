package slack

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// threadLink is the link of the address's thread, or false after answering a request with a wrong one.
func (h handlers) threadLink(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("thread"), 10, 64)
	if err != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
	}
	return id, err == nil
}

// slackThreadForPosting finds a linked thread the caller may post to: they can edit the item, they are in the
// channel, and the bot is too. It answers the request when any of that is missing.
func (h handlers) slackThreadForPosting(c *gin.Context, ctx context.Context, scope itemScope) (int64, bool) {
	id, ok := h.threadLink(c)
	if !ok {
		return id, false
	}
	place, err := h.as(scope.Actor).ExternalConversations.WritableLink(ctx, scope.Key, scope.Item, id)
	var member queries.SlackMemberRow
	if err == nil {
		member, err = h.store.SlackMember(ctx, scope.Actor)
	}
	if err != nil {
		h.itemError(c, err)
		return id, false
	}
	token, err := h.open(member.EncryptedToken, TokenScope)
	if err != nil {
		h.itemError(c, err)
		return id, false
	}
	if !ChannelMember(ctx, kit.Client, string(token), place.Channel, member.SlackUserID) {
		h.web.Problem(c, http.StatusNotFound, "")
		return id, false
	}
	var info struct {
		Channel struct {
			IsMember bool `json:"is_member"`
		} `json:"channel"`
	}
	if err := kit.Call(ctx, kit.Client, string(token), http.MethodGet, "conversations.info?channel="+url.QueryEscape(place.Channel), nil, &info); err != nil {
		h.web.Problem(c, http.StatusBadGateway, "Slack is unavailable. Try again shortly.")
		return id, false
	}
	if !info.Channel.IsMember {
		h.web.Problem(c, http.StatusConflict, "Add the "+product.Name+" app to this Slack channel first: type /invite there and pick the app.")
		return id, false
	}
	return id, true
}

func (h handlers) SetThreadUpdates(c *gin.Context) {
	scope, ok := h.itemScope(c)
	if !ok {
		return
	}
	var input SetThreadUpdatesInput
	if !h.bind(c, &input) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	thread, ok := h.slackThreadForPosting(c, ctx, scope)
	if !ok {
		return
	}
	err := h.plug.Host.InTx(ctx, func(work host.Work) error {
		return work.As(scope.Actor).ExternalConversations.SetUpdates(ctx, scope.Key, scope.Item, thread, *input.Updates)
	})
	if err != nil {
		h.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// UnlinkThread needs only edit access to the item, so a link can be removed after the bot or the person has left
// the channel.
func (h handlers) UnlinkThread(c *gin.Context) {
	scope, ok := h.itemScope(c)
	if !ok {
		return
	}
	id, ok := h.threadLink(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	removed := false
	err := h.plug.Host.InTx(ctx, func(work host.Work) error {
		conversations := work.As(scope.Actor).ExternalConversations
		place, err := conversations.WritableLink(ctx, scope.Key, scope.Item, id)
		if err == nil {
			removed, err = conversations.Unlink(ctx, scope.Item, place)
		}
		return err
	})
	if err == nil && !removed {
		err = pgx.ErrNoRows
	}
	if err != nil {
		h.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) ShareComment(c *gin.Context) {
	scope, ok := h.itemScope(c)
	if !ok {
		return
	}
	var input ShareCommentInput
	if !h.bind(c, &input) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	thread, ok := h.slackThreadForPosting(c, ctx, scope)
	if !ok {
		return
	}
	var shared bool
	err := h.plug.Host.InTx(ctx, func(work host.Work) error {
		var err error
		shared, err = work.As(scope.Actor).ExternalConversations.Share(ctx, scope.Key, scope.Item, thread, input.CommentID)
		return err
	})
	if err != nil {
		h.itemError(c, err)
		return
	}
	if !shared {
		h.web.Problem(c, http.StatusConflict, "This comment was already shared to that thread.")
		return
	}
	c.Status(http.StatusNoContent)
}

type SetThreadUpdatesInput struct {
	Updates *bool `json:"updates,omitempty" check:"required"`
}

type ShareCommentInput struct {
	CommentID int64 `json:"commentId,omitempty" check:"min=1"`
}
