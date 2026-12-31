package discussions

import (
	"context"
	"errors"
	"slices"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
)

// postAttempts is how often a post is tried before it is given up.
const postAttempts = 5

// postPlace is where the changes of one item wait to be posted: a channel, or a thread of it.
type postPlace struct {
	item, channel uuid.UUID
	thread        string
}

// waitingPosts are the posts of one place that go out together: those of the item's subscription to a channel, which
// has the item's card there, or the others, which are posted as they are.
type waitingPosts struct {
	kind, channel string
	activities    []int64
	sharers       []uuid.UUID
	// subscription is the subscription to a channel itself, or 0; cardKey is its card, once posted.
	subscription int64
	cardKey      string
	// cardOnly are the posts that ask for the card and no reply.
	cardOnly []int64
}

// SendPosts posts the due changes of one item in one place through its provider, and says whether there were any.
// Several kam processes can run it together.
func (s Service) SendPosts(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	leased, err := s.Queries.LeaseDiscussionPosts(ctx)
	if err != nil || len(leased) == 0 {
		return false, err
	}
	place := postPlace{leased[0].ItemID, leased[0].ChannelID, leased[0].ThreadKey}
	ids := make([]int64, 0, len(leased))
	var attempts int32
	for _, row := range leased {
		ids = append(ids, row.ActivityID)
		attempts = max(attempts, row.Attempts)
	}
	rows, err := s.Queries.ListDiscussionPosts(ctx, queries.ListDiscussionPostsParams{ItemID: place.item, ChannelID: place.channel, ThreadKey: place.thread, ActivityIds: ids})
	if err != nil {
		return true, err
	}
	var card, plain waitingPosts
	for _, row := range rows {
		posts := &plain
		if row.SubscriptionID != 0 && place.thread == "" {
			posts = &card
			posts.subscription, posts.cardKey = row.SubscriptionID, row.CardKey
			if row.CardOnly {
				card.cardOnly = append(card.cardOnly, row.ActivityID)
			}
		}
		posts.kind, posts.channel = row.Source, row.Channel
		posts.activities, posts.sharers = append(posts.activities, row.ActivityID), append(posts.sharers, row.SharerID)
	}
	for _, posts := range []waitingPosts{card, plain} {
		if len(posts.activities) > 0 {
			err = errors.Join(err, s.send(ctx, place, posts, attempts))
		}
	}
	return true, err
}

// send delivers the posts and takes them out of the queue, unless they failed and are tried again.
func (s Service) send(ctx context.Context, place postPlace, posts waitingPosts, attempts int32) error {
	delivery, err := s.deliver(ctx, place, posts)
	s.SaveIntegrationError(ctx, posts.kind, "Posting to a conversation", err)
	if delivery == discussion.Gone {
		// The provider can no longer post here, so the subscription shows as stopped instead of failing on every change.
		err = errors.Join(err, s.Queries.StopSubscription(ctx, queries.StopSubscriptionParams{ItemID: place.item, ChannelID: place.channel, ThreadKey: place.thread}))
	} else if err != nil && attempts < postAttempts {
		// The lease has already set the next attempt.
		return err
	}
	return errors.Join(err, s.Queries.FinishDiscussionPosts(ctx, queries.FinishDiscussionPostsParams{ItemID: place.item, ChannelID: place.channel, ThreadKey: place.thread,
		ActivityIds: posts.activities, Delivered: delivery == discussion.Delivered && err == nil}))
}

// deliver hands the posts to the provider of the place. Whoever subscribed the item, or shared a comment, must still
// be able to edit the item; otherwise the change is dropped. With nothing left, nothing is delivered.
func (s Service) deliver(ctx context.Context, place postPlace, posts waitingPosts) (discussion.Delivery, error) {
	driver, found := discussion.Lookup(posts.kind)
	p, plugged := provider.Lookup(discussion.Drivers.Name, posts.kind)
	if !found || !plugged || driver.Post == nil {
		return discussion.Failed, nil
	}
	rows, err := s.Queries.ListDiscussionChanges(ctx, queries.ListDiscussionChangesParams{ItemID: place.item, ActivityIds: posts.activities, Sharers: posts.sharers})
	if err != nil || len(rows) == 0 {
		return discussion.Failed, err
	}
	var changes []discussion.Change
	for _, row := range rows {
		if slices.Contains(posts.cardOnly, row.ActivityID) || posts.subscription != 0 && !repliedField(row.Field) {
			continue
		}
		changes = append(changes, discussion.Change{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, ActivityID: row.ActivityID,
			Field: row.Field, At: row.At.Time, ActorName: row.ActorName, ChangedState: row.ChangedState, ChangedGroup: row.ChangedGroup,
			ChangedIcon: row.ChangedIcon, OldState: row.OldState, OldGroup: row.OldGroup, OldIcon: row.OldIcon, ChangedAssignee: row.ChangedAssignee,
			SelfAssigned: row.SelfAssigned, Comment: row.Comment, UnderCard: posts.subscription != 0})
	}
	to := entryPlace{s, driver, s.Plug(p), posts.kind, place}
	thread := place.thread
	if posts.subscription != 0 {
		var delivery discussion.Delivery
		if thread, delivery, err = to.showCard(ctx, posts); delivery != discussion.Delivered || err != nil {
			return delivery, err
		}
	}
	if len(changes) == 0 {
		return discussion.Delivered, nil
	}
	key, delivery, err := driver.Post(to.plug)(ctx, host.DiscussionPlace{Channel: posts.channel, Thread: thread}, changes)
	if delivery == discussion.Delivered && err == nil {
		// A reply under the item's card needs no title; a post anywhere else names the item.
		to.save(ctx, key, thread, changesText(changes, posts.subscription == 0), false)
	}
	return delivery, err
}

// repliedField says whether a change of this field is a reply under the item's card, and not only shown on it.
func repliedField(field string) bool {
	return field == "state" || field == "assignee" || field == "comment"
}
