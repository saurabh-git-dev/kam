package host

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Files keeps files that people send through a provider, while this kam stores files.
type Files interface {
	// FileLimits are the largest file kam keeps and the longest a download may take.
	FileLimits() (size int64, wait time.Duration)
	ValidFileName(name string) bool
	ReceiveFile(body io.Reader) (ReceivedFile, error)
	PutFile(ctx context.Context, file ReceivedFile) (uuid.UUID, error)
	DeleteObject(ctx context.Context, id uuid.UUID) error
	StoresFiles() bool
}

// ActingFiles adds files to work items as the acting person.
type ActingFiles interface {
	// Attach adds a stored file to an item, or to its comment, in the provider's transaction. It is false, and
	// nothing is added, when the person may no longer edit the item.
	Attach(ctx context.Context, tx pgx.Tx, file Attachment) (bool, error)
}

// ReceivedFile waits in a temporary file, because its checksum must be known before it is stored.
type ReceivedFile struct {
	*os.File
	Size              int64
	MediaType, Digest string
}

func (f ReceivedFile) Discard() {
	f.Close()
	os.Remove(f.Name())
}

type Attachment struct {
	ID, Item          uuid.UUID
	Comment           *int64
	Name              string
	Size              int64
	MediaType, Digest string
}
