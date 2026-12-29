package itemexternalchat

import (
	"context"
	"errors"
	"time"

	"kam/internal/contracts/externalchat"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"
	"kam/internal/core/itemexternalchat/queries"

	"github.com/google/uuid"
)

// postAttempts is how often a post is tried before it is given up.
const postAttempts = 5

// SendPosts posts the due changes of one linked conversation through its provider, and says whether there were any.
// Several kam processes can run it together.
func (s Service) SendPosts(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	leased, err := s.Queries.LeaseExternalChatPosts(ctx)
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
	if delivery == externalchat.Gone {
		// The provider can no longer post here, so updates show as off instead of failing on every change.
		err = errors.Join(err, s.Queries.StopExternalChatUpdates(ctx, queries.StopExternalChatUpdatesParams{ItemID: item, ObjectID: object}))
	} else if err != nil && attempts < postAttempts {
		// The lease has already set the next attempt.
		return true, err
	}
	return true, errors.Join(err, s.Queries.FinishExternalChatPosts(ctx, queries.FinishExternalChatPostsParams{ItemID: item, ObjectID: object,
		ActivityIds: ids, Delivered: delivery == externalchat.Delivered && err == nil}))
}

// deliver hands the changes to the provider of the conversation. Whoever turned updates on, or shared a comment, must
// still be able to edit the item; otherwise the change is dropped. With nothing left, nothing is delivered.
func (s Service) deliver(ctx context.Context, item uuid.UUID, object int64, ids []int64) (externalchat.Delivery, error) {
	posts, err := s.Queries.ExternalChatPosts(ctx, queries.ExternalChatPostsParams{ItemID: item, ObjectID: object, ActivityIds: ids})
	if err != nil || len(posts) == 0 {
		return externalchat.Failed, err
	}
	kind := posts[0].Provider
	family, found := externalchat.Lookup(kind)
	p, plugged := provider.Lookup(externalchat.Families.Name, kind)
	if !found || !plugged || family.Post == nil {
		return externalchat.Failed, nil
	}
	activities, sharers := make([]int64, len(posts)), make([]uuid.UUID, len(posts))
	for i, post := range posts {
		activities[i], sharers[i] = post.ActivityID, post.SharerID
	}
	rows, err := s.Queries.ExternalChatChanges(ctx, queries.ExternalChatChangesParams{ItemID: item, ActivityIds: activities, Sharers: sharers})
	if err != nil || len(rows) == 0 {
		return externalchat.Failed, err
	}
	changes := make([]externalchat.Change, len(rows))
	for i, row := range rows {
		changes[i] = externalchat.Change{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, ActivityID: row.ActivityID,
			Field: row.Field, At: row.At.Time, ActorName: row.ActorName, ChangedState: row.ChangedState, ChangedGroup: row.ChangedGroup,
			ChangedIcon: row.ChangedIcon, OldState: row.OldState, OldGroup: row.OldGroup, OldIcon: row.OldIcon, ChangedAssignee: row.ChangedAssignee,
			SelfAssigned: row.SelfAssigned, Comment: row.Comment}
	}
	first := posts[0]
	delivery, err := family.Post(s.Plug(p))(ctx, host.ChatPlace{Channel: first.Channel, Thread: first.Thread, Message: first.Message}, changes)
	s.NoteError(ctx, kind, "Posting to a conversation", err)
	return delivery, err
}
