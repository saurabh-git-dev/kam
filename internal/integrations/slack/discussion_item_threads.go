package slack

import (
	"context"
	"net/http"
	"time"

	"kam/internal/integrations/slack/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// What the web app shows of the Slack messages of an item's comments. They are read as the person who asks, who must
// be able to read the item and have a Slack account.

type itemScope struct {
	Key   string
	Item  uuid.UUID
	Actor uuid.UUID
}

func (h handlers) itemScope(c *gin.Context) (itemScope, bool) {
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return itemScope{}, false
	}
	return itemScope{Key: c.Param("key"), Item: id, Actor: h.web.Me(c).ID}, true
}

// ListCommentMessages is separate from the item's history, which does not wait for Slack.
func (h handlers) ListCommentMessages(c *gin.Context) {
	scope, ok := h.itemScope(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2500*time.Millisecond)
	defer cancel()
	links := make([]CommentMessage, 0)
	activities, err := h.as(scope.Actor).Items.ItemActivities(ctx, scope.Key, scope.Item)
	if err != nil {
		h.itemError(c, err)
		return
	}
	if len(activities) == 0 {
		c.JSON(http.StatusOK, Page[CommentMessage]{Items: links})
		return
	}
	messages, err := h.store.SlackCommentMessages(ctx, queries.SlackCommentMessagesParams{Actor: scope.Actor, ActivityIds: activities})
	if err != nil {
		h.itemError(c, err)
		return
	}
	if len(messages) == 0 {
		c.JSON(http.StatusOK, Page[CommentMessage]{Items: links})
		return
	}
	token, err := h.open(messages[0].SealedToken, TokenScope)
	if err != nil {
		h.itemError(c, err)
		return
	}
	channels := Channels{Ctx: ctx, Token: string(token), Member: messages[0].SlackUserID}
	for _, message := range messages {
		source := ThreadSource{Channel: message.ChannelID, Thread: message.ThreadTs}
		if name, visible := channels.Look(source.Channel); visible {
			links = append(links, CommentMessage{Channel: name, CommentID: message.CommentID, URL: source.Link(message.MessageTs)})
		}
	}
	c.JSON(http.StatusOK, Page[CommentMessage]{Items: links})
}

type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}

type CommentMessage struct {
	Channel   string `json:"channel"`
	CommentID int64  `json:"commentId"`
	URL       string `json:"url" format:"uri"`
}
