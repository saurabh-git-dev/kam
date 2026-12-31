package inbox

import (
	"context"
	"time"

	"kam/internal/core/inbox/queries"

	"github.com/google/uuid"
)

// DB is what a kind reads and writes with: the pool, or the transaction the inbox is in.
type DB = queries.DBTX

// Kind is one kind of entry in the inbox. Its area says what an entry shows and checks who may see it.
type Kind interface {
	// Name is the kind's name in inbox_entries.kind and in the API.
	Name() string
	// Right is what a connected app needs to read entries of this kind.
	Right() string
	// Detail is a zero value of what the kind adds to an entry, for the API description.
	Detail() any
	// Show says what each of the person's entries of these ids shows. An entry the person may no longer see is left
	// out.
	Show(ctx context.Context, db DB, person uuid.UUID, ids []int64) (map[int64]Shown, error)
	// Unread counts the person's unread entries that Show would show.
	Unread(ctx context.Context, db DB, person uuid.UUID) (int64, error)
	// Marked does what else follows when the person marks these entries read or unread. It may do nothing.
	Marked(ctx context.Context, db DB, person uuid.UUID, ids []int64, seen bool) error
}

// Shown is what a kind says about one entry.
type Shown struct {
	Title, Text, Link string
	// Project is the key of the project the entry is about, or empty.
	Project string
	// Group joins entries that show as one; empty stands alone.
	Group  string
	Detail any
}

// Entry is one entry of an inbox, of any kind.
type Entry struct {
	ID      int64     `json:"id"`
	Kind    string    `json:"kind" doc:"item or reminder; a client shows a kind it does not know by its title, text and link."`
	At      time.Time `json:"at" doc:"When the entry came into the inbox. Entries come newest first."`
	Seen    bool      `json:"seen"`
	Title   string    `json:"title"`
	Text    string    `json:"text"`
	Link    string    `json:"link" doc:"The page of the web app it opens."`
	Project string    `json:"project" doc:"The key of the project it is about, or empty."`
	Group   string    `json:"group" doc:"Entries of one kind with the same group show together; empty stands alone."`
	Detail  any       `json:"detail" doc:"What the kind adds: ItemEntryDetail for item, ReminderEntryDetail for reminder."`
}
