package slack

import (
	"context"
	"errors"
	"net/http"
	"time"

	"kam/internal/integrations/slack/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What the web app shows of an item's Slack threads: the threads tracked for it, and the Slack messages of its
// comments. Each is read as the person who asks, who must be able to read the item and have a Slack account.

// itemScope is the item of a request below /api/v1/projects/:key/items/:item, and who asks.
type itemScope struct {
	Key   string
	Item  uuid.UUID
	Actor uuid.UUID
}

// itemScope reads the item of the address. It answers the request when the item is not an ID.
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
	activities, err := h.core.ItemActivities(ctx, scope.Actor, scope.Key, scope.Item)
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
	token, err := h.open(messages[0].EncryptedToken, TokenScope)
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

func (h handlers) ListItemThreads(c *gin.Context) {
	scope, ok := h.itemScope(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2500*time.Millisecond)
	defer cancel()
	links := make([]ItemThread, 0)
	access, err := h.core.ItemAccess(ctx, scope.Actor, scope.Key, scope.Item)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && (!access.Read || !access.Active) {
		c.JSON(http.StatusOK, Page[ItemThread]{Items: links})
		return
	}
	if err != nil {
		h.itemError(c, err)
		return
	}
	threads, err := h.store.SlackItemThreads(ctx, queries.SlackItemThreadsParams{Actor: scope.Actor, ItemID: scope.Item})
	if err != nil {
		h.itemError(c, err)
		return
	}
	if len(threads) == 0 {
		c.JSON(http.StatusOK, Page[ItemThread]{Items: links})
		return
	}
	token, err := h.open(threads[0].EncryptedToken, TokenScope)
	if err != nil {
		h.itemError(c, err)
		return
	}
	var linkers []uuid.UUID
	for _, thread := range threads {
		if thread.LinkedBy.Valid {
			linkers = append(linkers, thread.LinkedBy.Bytes)
		}
	}
	people, err := h.core.Names(ctx, linkers)
	if err != nil {
		h.itemError(c, err)
		return
	}
	names := make(map[uuid.UUID]string, len(people))
	for _, person := range people {
		names[person.ID] = person.Name
	}
	channels := Channels{Ctx: ctx, Token: string(token), Member: threads[0].SlackUserID}
	for _, thread := range threads {
		source := ThreadSource{Channel: thread.ChannelID, Thread: thread.ThreadTs}
		if !source.Valid() {
			continue
		}
		if name, visible := channels.Look(source.Channel); visible {
			shared := thread.Shared
			if shared == nil {
				shared = []int64{}
			}
			var linkedBy string
			if thread.LinkedBy.Valid {
				linkedBy = names[thread.LinkedBy.Bytes]
			}
			links = append(links, ItemThread{Channel: name, ID: thread.ID, LinkedAt: thread.LinkedAt.Time, LinkedBy: linkedBy,
				Shared: shared, Updates: thread.Updates, URL: source.Link(source.Thread)})
		}
	}
	c.JSON(http.StatusOK, Page[ItemThread]{Items: links})
}

// Page is how a list is answered, as every list of kam is: its items, and the cursor of the next page, or "".
type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}

// CommentMessage is a Slack message of a comment: the one it came from, or a shared copy.
type CommentMessage struct {
	Channel   string `json:"channel"`
	CommentID int64  `json:"commentId"`
	URL       string `json:"url" format:"uri"`
}

// ItemThread is a Slack thread tracked on a work item. Shared lists the comments posted to it.
type ItemThread struct {
	Channel  string    `json:"channel"`
	ID       uuid.UUID `json:"id"`
	LinkedAt time.Time `json:"linkedAt"`
	LinkedBy string    `json:"linkedBy"`
	Shared   []int64   `json:"shared"`
	Updates  bool      `json:"updates"`
	URL      string    `json:"url" format:"uri"`
}
