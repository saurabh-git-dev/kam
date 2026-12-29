package host

import (
	"context"
	"errors"
	"io"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/files"
	"kam/internal/core/host/queries"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What a provider's background senders ask of core. Rights are checked here, in SQL, not by the provider.

// host.TextLimit is core's limit for item text, which the contract cannot import. This does not compile when they
// differ.
const _ = uint(host.TextLimit-items.ItemTextLimit) + uint(items.ItemTextLimit-host.TextLimit)

func (c hostCore) ThreadChanges(ctx context.Context, item uuid.UUID, posts []host.ThreadPost) ([]host.ThreadChange, error) {
	activities, sharers := make([]int64, len(posts)), make([]uuid.UUID, len(posts))
	for i, post := range posts {
		activities[i], sharers[i] = post.Activity, post.Sharer
	}
	rows, err := c.s.Queries.ThreadActivityDetails(ctx, queries.ThreadActivityDetailsParams{ItemID: item, ActivityIds: activities, Sharers: sharers})
	changes := make([]host.ThreadChange, len(rows))
	for i, row := range rows {
		changes[i] = host.ThreadChange{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, ActivityID: row.ActivityID,
			Field: row.Field, At: row.At, ActorName: row.ActorName, ChangedState: row.ChangedState, ChangedGroup: row.ChangedGroup, ChangedIcon: row.ChangedIcon,
			OldState: row.OldState, OldGroup: row.OldGroup, OldIcon: row.OldIcon, ChangedAssignee: row.ChangedAssignee, SelfAssigned: row.SelfAssigned, Comment: row.Comment}
	}
	return changes, err
}

func (hostCore) FileLimits() (int64, time.Duration) {
	return files.AttachmentLimit, files.AttachmentTime
}

func (hostCore) ValidFileName(name string) bool { return files.ValidFileName(name) }

func (hostCore) ReceiveFile(body io.Reader) (host.ReceivedFile, error) {
	file, err := files.ReceiveFile(body)
	return host.ReceivedFile{File: file.File, Size: file.Size, MediaType: file.MediaType, Digest: file.Digest}, err
}

func (c hostCore) PutFile(ctx context.Context, file host.ReceivedFile) (uuid.UUID, error) {
	return c.s.Files.PutFile(ctx, files.ReceivedFile{File: file.File, Size: file.Size, MediaType: file.MediaType, Digest: file.Digest})
}

func (c hostCore) DeleteObject(ctx context.Context, id uuid.UUID) error {
	return c.s.Files.DeleteObject(ctx, id)
}

func (c hostCore) Attach(ctx context.Context, tx pgx.Tx, file host.Attachment) (bool, error) {
	_, err := c.s.Queries.WithTx(tx).AttachChatFile(ctx, queries.AttachChatFileParams{AttachmentID: file.ID, CommentID: file.Comment,
		FileName: file.Name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest, Actor: file.By, ItemID: file.Item})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (c hostCore) ItemKey(ctx context.Context, item uuid.UUID) (string, int64, error) {
	row, err := c.s.Queries.WorkItemKey(ctx, item)
	return row.Key, row.Number, err
}
