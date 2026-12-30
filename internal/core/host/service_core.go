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

func (c actingCore) Attach(ctx context.Context, tx pgx.Tx, file host.Attachment) (bool, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return false, nobody
	}
	_, err := c.s.Queries.WithTx(tx).AttachFetchedFile(ctx, queries.AttachFetchedFileParams{AttachmentID: file.ID, CommentID: file.Comment,
		FileName: file.Name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest, Actor: person, ItemID: file.Item})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (c hostCore) ItemKey(ctx context.Context, item uuid.UUID) (string, int64, error) {
	row, err := c.s.Queries.WorkItemKey(ctx, item)
	return row.Key, row.Number, err
}
