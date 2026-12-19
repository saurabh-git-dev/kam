package chat

import (
	"context"
	"errors"
	"io"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/core/chat/queries"
	"kam/internal/core/files"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What a chat provider's background senders ask of core: the notifications to send, the changes to post to
// threads, and storing the files it fetches. Rights are checked here, in SQL, as before the senders moved.

var _ chat.Core = chatCore{}

// chat.TextLimit is core's limit for item text, which the chat package cannot import. This does not compile when they
// differ.
const _ = uint(chat.TextLimit-items.ItemTextLimit) + uint(items.ItemTextLimit-chat.TextLimit)

func (c chatCore) LeaseNotifications(ctx context.Context) ([]chat.Delivery, error) {
	rows, err := c.s.Queries.LeaseChatNotifications(ctx, c.kind)
	leased := make([]chat.Delivery, len(rows))
	for i, row := range rows {
		leased[i] = chat.Delivery{Person: row.PersonID, Activity: row.ActivityID, Attempts: row.Attempts}
	}
	return leased, err
}

func (c chatCore) Notification(ctx context.Context, person uuid.UUID, activities []int64, pending bool) ([]chat.Change, error) {
	rows, err := c.s.Queries.SlackNotificationDetails(ctx, queries.SlackNotificationDetailsParams{PersonID: person, ActivityIds: activities, Pending: pending})
	changes := make([]chat.Change, len(rows))
	for i, row := range rows {
		changes[i] = chat.Change{ActivityID: row.ActivityID, ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title,
			State: row.State, StateGroup: row.StateGroup, StateIcon: row.StateIcon, Priority: row.Priority, Labels: row.Labels, Assignee: row.Assignee, DueDate: row.DueDate,
			Module: row.Module, Cycle: row.Cycle, Field: row.Field, ActorName: row.ActorName, At: row.At, ChangedState: row.ChangedState, ChangedIcon: row.ChangedIcon,
			PriorPriority: row.PriorPriority, NextPriority: row.NextPriority, Comment: row.Comment, Mentioned: row.Mentioned, CanEdit: row.CanEdit}
	}
	return changes, err
}

func (c chatCore) FinishNotifications(ctx context.Context, person uuid.UUID, activities []int64) error {
	return c.s.Queries.FinishChatNotifications(ctx, queries.FinishChatNotificationsParams{Provider: c.kind, PersonID: person, ActivityIds: activities})
}

func (c chatCore) NotificationsLater(ctx context.Context, person uuid.UUID, activities []int64) error {
	return c.s.Queries.ChatNotificationsLater(ctx, queries.ChatNotificationsLaterParams{Provider: c.kind, PersonID: person, ActivityIds: activities})
}

func (c chatCore) DropNotifications(ctx context.Context, tx pgx.Tx, person uuid.UUID) error {
	return c.queries(tx).DropChatNotifications(ctx, queries.DropChatNotificationsParams{Provider: c.kind, PersonID: person})
}

func (c chatCore) ThreadChanges(ctx context.Context, item uuid.UUID, posts []chat.ThreadPost) ([]chat.ThreadChange, error) {
	activities, sharers := make([]int64, len(posts)), make([]uuid.UUID, len(posts))
	for i, post := range posts {
		activities[i], sharers[i] = post.Activity, post.Sharer
	}
	rows, err := c.s.Queries.ThreadActivityDetails(ctx, queries.ThreadActivityDetailsParams{ItemID: item, ActivityIds: activities, Sharers: sharers})
	changes := make([]chat.ThreadChange, len(rows))
	for i, row := range rows {
		changes[i] = chat.ThreadChange{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, ActivityID: row.ActivityID,
			Field: row.Field, At: row.At, ActorName: row.ActorName, ChangedState: row.ChangedState, ChangedGroup: row.ChangedGroup, ChangedIcon: row.ChangedIcon,
			OldState: row.OldState, OldGroup: row.OldGroup, OldIcon: row.OldIcon, ChangedAssignee: row.ChangedAssignee, SelfAssigned: row.SelfAssigned, Comment: row.Comment}
	}
	return changes, err
}

func (chatCore) FileLimits() (int64, time.Duration) {
	return files.AttachmentLimit, files.AttachmentTime
}

func (chatCore) ValidFileName(name string) bool { return files.ValidFileName(name) }

func (chatCore) ReceiveFile(body io.Reader) (chat.ReceivedFile, error) {
	file, err := files.ReceiveFile(body)
	return chat.ReceivedFile{File: file.File, Size: file.Size, MediaType: file.MediaType, Digest: file.Digest}, err
}

func (c chatCore) PutFile(ctx context.Context, file chat.ReceivedFile) (uuid.UUID, error) {
	return c.s.Files.PutFile(ctx, files.ReceivedFile{File: file.File, Size: file.Size, MediaType: file.MediaType, Digest: file.Digest})
}

func (c chatCore) DeleteObject(ctx context.Context, id uuid.UUID) error {
	return c.s.Files.DeleteObject(ctx, id)
}

func (c chatCore) Attach(ctx context.Context, tx pgx.Tx, file chat.Attachment) (bool, error) {
	_, err := c.s.Queries.WithTx(tx).AttachChatFile(ctx, queries.AttachChatFileParams{AttachmentID: file.ID, CommentID: file.Comment,
		FileName: file.Name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest, Actor: file.By, ItemID: file.Item})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (c chatCore) ItemKey(ctx context.Context, item uuid.UUID) (string, int64, error) {
	row, err := c.s.Queries.WorkItemKey(ctx, item)
	return row.Key, row.Number, err
}
