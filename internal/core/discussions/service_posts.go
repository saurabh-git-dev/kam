package discussions

import (
	"context"
	"errors"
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

// SendPosts posts the due changes of one linked conversation through its provider, and says whether there were any.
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
	delivery, err := s.deliver(ctx, place, ids)
	if delivery == discussion.Gone {
		// The provider can no longer post here, so updates show as off instead of failing on every change.
		err = errors.Join(err, s.Queries.StopSubscription(ctx, queries.StopSubscriptionParams{ItemID: place.item, ChannelID: place.channel, ThreadKey: place.thread}))
	} else if err != nil && attempts < postAttempts {
		// The lease has already set the next attempt.
		return true, err
	}
	return true, errors.Join(err, s.Queries.FinishDiscussionPosts(ctx, queries.FinishDiscussionPostsParams{ItemID: place.item, ChannelID: place.channel, ThreadKey: place.thread,
		ActivityIds: ids, Delivered: delivery == discussion.Delivered && err == nil}))
}

// deliver hands the changes to the provider of the conversation. Whoever turned updates on, or shared a comment, must
// still be able to edit the item; otherwise the change is dropped. With nothing left, nothing is delivered.
func (s Service) deliver(ctx context.Context, place postPlace, ids []int64) (discussion.Delivery, error) {
	posts, err := s.Queries.ListDiscussionPosts(ctx, queries.ListDiscussionPostsParams{ItemID: place.item, ChannelID: place.channel, ThreadKey: place.thread, ActivityIds: ids})
	if err != nil || len(posts) == 0 {
		return discussion.Failed, err
	}
	kind := posts[0].Source
	driver, found := discussion.Lookup(kind)
	p, plugged := provider.Lookup(discussion.Drivers.Name, kind)
	if !found || !plugged || driver.Post == nil {
		return discussion.Failed, nil
	}
	activities, sharers := make([]int64, len(posts)), make([]uuid.UUID, len(posts))
	for i, post := range posts {
		activities[i], sharers[i] = post.ActivityID, post.SharerID
	}
	rows, err := s.Queries.ListDiscussionChanges(ctx, queries.ListDiscussionChangesParams{ItemID: place.item, ActivityIds: activities, Sharers: sharers})
	if err != nil || len(rows) == 0 {
		return discussion.Failed, err
	}
	changes := make([]discussion.Change, len(rows))
	for i, row := range rows {
		changes[i] = discussion.Change{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, ActivityID: row.ActivityID,
			Field: row.Field, At: row.At.Time, ActorName: row.ActorName, ChangedState: row.ChangedState, ChangedGroup: row.ChangedGroup,
			ChangedIcon: row.ChangedIcon, OldState: row.OldState, OldGroup: row.OldGroup, OldIcon: row.OldIcon, ChangedAssignee: row.ChangedAssignee,
			SelfAssigned: row.SelfAssigned, Comment: row.Comment}
	}
	// The key of the posted message is not stored yet.
	_, delivery, err := driver.Post(s.Plug(p))(ctx, host.DiscussionPlace{Channel: posts[0].Channel, Thread: place.thread}, changes)
	s.SaveIntegrationError(ctx, kind, "Posting to a conversation", err)
	return delivery, err
}
