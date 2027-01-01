package files

import (
	"context"
	"strings"

	"kam/internal/core/files/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	Attach      = "attach"      // the person may use it: their own draft, or a file of a place they can open; it is linked here
	Keep        = "keep"        // it is linked here already
	Unavailable = "unavailable" // missing, deleted, someone else's draft, or the person can't open it: it stays as written
)

// Place is where a text is saved: an item, a wiki page, or neither yet, as for a new page.
type Place struct {
	Item, Page pgtype.UUID
}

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

// Unusable lists the files a text shows that its save at the place cannot link. Saving links the others itself, with
// their ids; these are saved as written, so the caller can tell the person.
func Unusable(ctx context.Context, db queries.DBTX, actor uuid.UUID, at Place, body string) ([]uuid.UUID, error) {
	uses, err := Uses(ctx, db, actor, at, body)
	var unavailable []uuid.UUID
	for _, use := range uses {
		if use.Use == Unavailable {
			unavailable = append(unavailable, use.ID)
		}
	}
	return unavailable, err
}

// PutFileAs stores a file under an ID that the caller chose, such as one it named before the file came. The caller
// makes sure that no other file has it.
func (s Service) PutFileAs(ctx context.Context, id uuid.UUID, file ReceivedFile) error {
	return s.putFile(ctx, id, file)
}
