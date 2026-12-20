package files

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"kam/internal/core/files/queries"
	"kam/internal/platform/objectstore"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// What saving a text does with a file it shows (ATL-296).
const (
	Attach      = "attach"      // the person's own unbound draft becomes the place's file
	Keep        = "keep"        // the file is the place's already
	CopyHere    = "copy"        // a file the person can open elsewhere is copied here under a new id
	Unavailable = "unavailable" // missing, deleted, someone else's draft, or the person can't open it: it stays as written
)

// Place is where a text is saved: an item, a wiki page, or neither yet, as for a new page.
type Place struct {
	Item, Page pgtype.UUID
}

type TextFileUsesRow = queries.TextFileUsesRow

// AddDraft keeps an uploaded file as its uploader's draft, linked to nothing until a text that shows it is saved.
func AddDraft(ctx context.Context, db queries.DBTX, actor, id uuid.UUID, name string, file ReceivedFile, modified int64) error {
	return queries.New(db).AddFileDraft(ctx, queries.AddFileDraftParams{ID: id, Actor: actor, FileName: name, SizeBytes: file.Size, MediaType: file.MediaType, Digest: file.Digest, Modified: modified})
}

// Uses says, for each file the text shows, what saving it at the place would do. It changes nothing.
func Uses(ctx context.Context, db queries.DBTX, actor uuid.UUID, at Place, body string) ([]queries.TextFileUsesRow, error) {
	if !strings.Contains(body, "](file:") {
		return nil, nil
	}
	return queries.New(db).TextFileUses(ctx, queries.TextFileUsesParams{Actor: actor, Item: at.Item, Page: at.Page, Body: body})
}

// Take readies a text for saving at the place. Each file it shows that the person can open elsewhere is copied into a
// draft of theirs, and the text names the copy instead; the save then takes their drafts, as it takes the ones they
// pasted. Nothing is refused: what stays unavailable is saved as written and returned, so the caller can say so.
func Take(ctx context.Context, db queries.DBTX, store *objectstore.S3, actor uuid.UUID, at Place, body string) (string, []uuid.UUID, error) {
	uses, err := Uses(ctx, db, actor, at, body)
	if err != nil {
		return "", nil, err
	}
	var unavailable []uuid.UUID
	for _, use := range uses {
		if use.Use == CopyHere && store != nil {
			copied, err := copyObject(ctx, store, use.ID, use.SizeBytes, use.Sha256)
			if err != nil {
				return "", nil, err
			}
			err = queries.New(db).AddFileDraft(ctx, queries.AddFileDraftParams{ID: copied, Actor: actor, FileName: use.FileName, SizeBytes: use.SizeBytes, MediaType: use.MediaType, Digest: use.Sha256, Modified: use.ModifiedMs})
			if err != nil {
				return "", nil, err
			}
			body = strings.ReplaceAll(body, "](file:"+use.ID.String()+")", "](file:"+copied.String()+")")
			continue
		}
		if use.Use == Unavailable || use.Use == CopyHere {
			unavailable = append(unavailable, use.ID)
		}
	}
	return body, unavailable, nil
}

// copyObject stores the bytes of a file again under a new id, so that deleting either never touches the other.
func copyObject(ctx context.Context, store *objectstore.S3, from uuid.UUID, size int64, digest string) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, AttachmentTime)
	defer cancel()
	got, err := store.Get(ctx, from.String())
	if err != nil {
		return uuid.Nil, err
	}
	defer got.Body.Close()
	if got.StatusCode != http.StatusOK {
		return uuid.Nil, fmt.Errorf("file storage answered %d for %s", got.StatusCode, from)
	}
	id := uuid.New()
	put, err := store.Put(ctx, id.String(), io.LimitReader(got.Body, size), size, digest)
	if err != nil {
		return uuid.Nil, err
	}
	return id, put.Body.Close()
}
