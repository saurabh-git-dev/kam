package discussions

import (
	"context"
	"errors"
	"strconv"
	"time"

	"kam/internal/core/base"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ItemSubscriptions are the places where a work item's changes are posted.
type ItemSubscriptions struct {
	Connected bool               `json:"connected" doc:"Whether a chat service is connected, so that a place can be added."`
	Items     []ItemSubscription `json:"items"`
}

type ItemSubscription struct {
	ID           int64      `json:"id"`
	Source       string     `json:"source" doc:"The kind of the chat service."`
	Channel      string     `json:"channel" doc:"The channel's name. Empty for someone who is not a member of it."`
	Member       bool       `json:"member" doc:"Whether you are a member of the channel."`
	ChannelID    *uuid.UUID `json:"channelId" nullable:"true" doc:"The channel on the Discussions page, for a member of it."`
	URL          string     `json:"url" doc:"The address of the item's card, or of the thread, in the chat service. Empty for someone who is not a member of the channel, and when there is none."`
	Thread       bool       `json:"thread" doc:"The changes go into a thread of the channel, which has no card of the item."`
	LinkID       *int64     `json:"linkId" nullable:"true" doc:"The item's link to that thread."`
	Comments     bool       `json:"comments" doc:"New comments are posted too."`
	SubscribedBy string     `json:"subscribedBy" doc:"The name of who turned it on. The changes are posted as them."`
	SubscribedAt time.Time  `json:"subscribedAt"`
	Paused       bool       `json:"paused" doc:"Who turned it on may no longer edit the item, so nothing is posted."`
	StoppedAt    *time.Time `json:"stoppedAt" nullable:"true" doc:"When the chat service could no longer post there."`
	Connected    bool       `json:"connected" doc:"Whether its chat service is connected now."`
}

// SubscriptionPlaces are the places a work item can be subscribed to.
type SubscriptionPlaces struct {
	Channels []SubscriptionChannel `json:"channels" doc:"The channels the chat service can post in and you can see, without those the item is posted in."`
	Threads  []SubscriptionThread  `json:"threads" doc:"The item's linked threads that its changes are not posted in."`
}

type SubscriptionChannel struct {
	Source  string `json:"source"`
	Key     string `json:"key" doc:"What names the channel in its chat service."`
	Name    string `json:"name"`
	Private bool   `json:"private" doc:"Only its members see it in the chat service."`
}

type SubscriptionThread struct {
	LinkID  int64  `json:"linkId"`
	Source  string `json:"source"`
	Channel string `json:"channel" doc:"The channel's name. Empty for someone who is not a member of it."`
	Member  bool   `json:"member"`
}

// SubscribeItemInput names a channel by source and channel, or a linked thread of the item by linkId.
type SubscribeItemInput struct {
	Source   string `json:"source,omitempty" check:"max=40"`
	Channel  string `json:"channel,omitempty" check:"max=200" doc:"The key of one of the channels of subscription-places."`
	LinkID   int64  `json:"linkId,omitempty" check:"min=0" doc:"One of the threads of subscription-places, instead of a channel."`
	Comments bool   `json:"comments,omitempty" doc:"Post new comments too."`
}

type SubscriptionComments struct {
	Comments *bool `json:"comments,omitempty" check:"required"`
}

func (s Handlers) ListItemSubscriptions(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	listed, connected, err := s.Service.ListSubscriptions(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := ItemSubscriptions{Connected: connected, Items: make([]ItemSubscription, len(listed))}
	for i, one := range listed {
		answer.Items[i] = ItemSubscription{ID: one.ID, Source: one.Source, Channel: one.Channel, Member: one.Member, URL: one.URL, Thread: one.Thread,
			Comments: one.Comments, SubscribedBy: one.SubscribedBy, SubscribedAt: one.SubscribedAt, Paused: one.Paused, Connected: one.Connected}
		if one.LinkID != 0 {
			answer.Items[i].LinkID = &one.LinkID
		}
		if one.Member {
			answer.Items[i].ChannelID = &one.ChannelID
		}
		if !one.StoppedAt.IsZero() {
			answer.Items[i].StoppedAt = &one.StoppedAt
		}
	}
	c.JSON(200, answer)
}

// ListSubscriptionPlaces asks each chat service, so it is read when someone is about to add a place, not with the item.
func (s Handlers) ListSubscriptionPlaces(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	channels, threads, err := s.Service.ListPlaces(ctx, scope.Actor, scope.Key, scope.ItemID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := SubscriptionPlaces{Channels: make([]SubscriptionChannel, len(channels)), Threads: make([]SubscriptionThread, len(threads))}
	for i, one := range channels {
		answer.Channels[i] = SubscriptionChannel{Source: one.Source, Key: one.Key, Name: one.Name, Private: one.Private}
	}
	for i, one := range threads {
		answer.Threads[i] = SubscriptionThread(one)
	}
	c.JSON(200, answer)
}

func (s Handlers) SubscribeItem(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SubscribeItemInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if (input.LinkID == 0) == (input.Source == "" || input.Channel == "") {
		problems = append(problems, base.FieldError{Pointer: "#", Detail: "Give a channel with its source, or a linked thread."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	placed(c, s.Service.AddSubscription(ctx, scope.Actor, scope.Key, scope.ItemID, NewSubscription(input)))
}

// RestorePlaceInput names a place of the item, as its discussions list it.
type RestorePlaceInput struct {
	LinkID         int64 `json:"linkId,omitempty" check:"min=0" doc:"The item's link to the place."`
	SubscriptionID int64 `json:"subscriptionId,omitempty" check:"min=0" doc:"The item's subscription there, instead of a link."`
}

// RestoreItemDiscussion brings back the archived channel of a place of the item, with its sync off.
func (s Handlers) RestoreItemDiscussion(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input RestorePlaceInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if (input.LinkID == 0) == (input.SubscriptionID == 0) {
		problems = append(problems, base.FieldError{Pointer: "#", Detail: "Give a link or a subscription of the item."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	placed(c, s.Service.RestorePlace(ctx, scope.Actor, scope.Key, scope.ItemID, PlaceOfItem(input)))
}

// placed answers a request that had the item posted in a place, or the place restored.
func placed(c *gin.Context, err error) {
	if errors.Is(err, ErrNoSuchPlace) {
		base.Problem(c, base.Conflict, "That channel can no longer be chosen. The app must be in it, and you must be able to see it.")
		return
	}
	var refusal support.Refusal
	if errors.As(err, &refusal) {
		base.Problem(c, base.Conflict, refusal.Error())
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// subscription is the subscription of the address, or false after answering a request with a wrong one.
func subscription(c *gin.Context) (base.ItemScope, int64, bool) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return scope, 0, false
	}
	id, err := strconv.ParseInt(c.Param("subscription"), 10, 64)
	if err != nil {
		base.Problem(c, base.BadRequest, "")
	}
	return scope, id, err == nil
}

func (s Handlers) SetSubscriptionComments(c *gin.Context) {
	scope, id, ok := subscription(c)
	if !ok {
		return
	}
	var input SubscriptionComments
	if !base.Bind(c, &input) {
		return
	}
	if err := s.Service.SetComments(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID, id, *input.Comments); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) TakeOverSubscription(c *gin.Context) {
	scope, id, ok := subscription(c)
	if !ok {
		return
	}
	if err := s.Service.TakeOver(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID, id); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) UnsubscribeItem(c *gin.Context) {
	scope, id, ok := subscription(c)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	if err := s.Service.RemoveSubscription(ctx, scope.Actor, scope.Key, scope.ItemID, id); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}
