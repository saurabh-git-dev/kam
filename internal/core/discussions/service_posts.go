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

// SendPosts posts the due changes of one linked conversation through its provider, and says whether there were any.
// Several kam processes can run it together.
func (s Service) SendPosts(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	leased, err := s.Queries.LeaseDiscussionPosts(ctx)
	if err != nil || len(leased) == 0 {
		return false, err
	}
	item, object := leased[0].ItemID, leased[0].ObjectID
	ids := make([]int64, 0, len(leased))
	var attempts int32
	for _, row := range leased {
		ids = append(ids, row.ActivityID)
		attempts = max(attempts, row.Attempts)
	}
	delivery, err := s.deliver(ctx, item, object, ids)
	if delivery == discussion.Gone {
		// The provider can no longer post here, so updates show as off instead of failing on every change.
		err = errors.Join(err, s.Queries.StopDiscussionUpdates(ctx, queries.StopDiscussionUpdatesParams{ItemID: item, ObjectID: object}))
	} else if err != nil && attempts < postAttempts {
		// The lease has already set the next attempt.
		return true, err
	}
	return true, errors.Join(err, s.Queries.FinishDiscussionPosts(ctx, queries.FinishDiscussionPostsParams{ItemID: item, ObjectID: object,
		ActivityIds: ids, Delivered: delivery == discussion.Delivered && err == nil}))
}

// deliver hands the changes to the provider of the conversation. Whoever turned updates on, or shared a comment, must
// still be able to edit the item; otherwise the change is dropped. With nothing left, nothing is delivered.
func (s Service) deliver(ctx context.Context, item uuid.UUID, object int64, ids []int64) (discussion.Delivery, error) {
	posts, err := s.Queries.DiscussionPosts(ctx, queries.DiscussionPostsParams{ItemID: item, ObjectID: object, ActivityIds: ids})
	if err != nil || len(posts) == 0 {
		return discussion.Failed, err
	}
	kind := posts[0].Provider
	driver, found := discussion.Lookup(kind)
	p, plugged := provider.Lookup(discussion.Drivers.Name, kind)
	if !found || !plugged || driver.Post == nil {
		return discussion.Failed, nil
	}
	activities, sharers := make([]int64, len(posts)), make([]uuid.UUID, len(posts))
	for i, post := range posts {
		activities[i], sharers[i] = post.ActivityID, post.SharerID
	}
	rows, err := s.Queries.DiscussionChanges(ctx, queries.DiscussionChangesParams{ItemID: item, ActivityIds: activities, Sharers: sharers})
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
	first := posts[0]
	delivery, err := driver.Post(s.Plug(p))(ctx, host.DiscussionPlace{Channel: first.Channel, Thread: first.Thread, Message: first.Message}, changes)
	s.SaveIntegrationError(ctx, kind, "Posting to a conversation", err)
	return delivery, err
}
