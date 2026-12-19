package slack

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// slackThreadForPosting finds a linked thread the caller may post to: they can edit the item, they are in the
// channel, and Pilot is too. It answers the request when any of that is missing.
func (h handlers) slackThreadForPosting(c *gin.Context, ctx context.Context, scope itemScope) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("thread"))
	if err != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return id, false
	}
	access, err := h.core.ItemAccess(ctx, scope.Actor, scope.Key, scope.Item)
	if err == nil && !access.Edit {
		err = pgx.ErrNoRows
	}
	var thread queries.WritableSlackThreadRow
	if err == nil {
		thread, err = h.store.WritableSlackThread(ctx, queries.WritableSlackThreadParams{Actor: scope.Actor, ItemID: scope.Item, ThreadID: id})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusNotFound, "")
		return id, false
	}
	if err != nil {
		h.itemError(c, err)
		return id, false
	}
	token, err := h.open(thread.EncryptedToken, TokenScope)
	if err != nil {
		h.itemError(c, err)
		return id, false
	}
	if !ChannelMember(ctx, kit.Client, string(token), thread.ChannelID, thread.SlackUserID) {
		h.web.Problem(c, http.StatusNotFound, "")
		return id, false
	}
	var info struct {
		Channel struct {
			IsMember bool `json:"is_member"`
		} `json:"channel"`
	}
	if err := kit.Call(ctx, kit.Client, string(token), http.MethodGet, "conversations.info?channel="+url.QueryEscape(thread.ChannelID), nil, &info); err != nil {
		h.web.Problem(c, http.StatusBadGateway, "Slack is unavailable. Try again shortly.")
		return id, false
	}
	if !info.Channel.IsMember {
		h.web.Problem(c, http.StatusConflict, "Invite Pilot to this Slack channel first: type /invite @Pilot there.")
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
	by := pgtype.UUID{Bytes: scope.Actor, Valid: *input.Updates}
	if err := h.store.SetSlackThreadUpdates(ctx, queries.SetSlackThreadUpdatesParams{ThreadID: thread, UpdatesBy: by}); err != nil {
		h.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// UnlinkThread needs only edit access to the item, so a link can be removed after Pilot or the person has left
// the channel.
func (h handlers) UnlinkThread(c *gin.Context) {
	scope, ok := h.itemScope(c)
	if !ok {
		return
	}
	id, err := uuid.Parse(c.Param("thread"))
	if err != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	ctx := c.Request.Context()
	var removed int64
	access, err := h.core.ItemAccess(ctx, scope.Actor, scope.Key, scope.Item)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	} else if err == nil && access.Edit {
		removed, err = h.store.RemoveSlackItemThread(ctx, queries.RemoveSlackItemThreadParams{ItemID: scope.Item, ThreadID: id})
	}
	if err != nil {
		h.itemError(c, err)
		return
	}
	if removed == 0 {
		h.web.Problem(c, http.StatusNotFound, "")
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
	var shared int64
	comment, err := h.core.IsComment(ctx, scope.Item, input.CommentID)
	if err == nil && comment {
		shared, err = h.store.ShareSlackComment(ctx, queries.ShareSlackCommentParams{Actor: scope.Actor, ThreadID: thread, ActivityID: input.CommentID})
	}
	if err != nil {
		h.itemError(c, err)
		return
	}
	if shared == 0 {
		h.web.Problem(c, http.StatusConflict, "This comment was already shared to that thread.")
		return
	}
	c.Status(http.StatusNoContent)
}

// SetThreadUpdatesInput is what SetThreadUpdates reads.
type SetThreadUpdatesInput struct {
	Updates *bool `json:"updates,omitempty" check:"required"`
}

// ShareCommentInput is what ShareComment reads.
type ShareCommentInput struct {
	CommentID int64 `json:"commentId,omitempty" check:"min=1"`
}
