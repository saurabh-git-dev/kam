package database

import (
	"testing"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/inbox"
	"kam/internal/core/reminders"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// itemEntry is an entry about a change to work as the inbox lists it.
type itemEntry struct {
	inbox.ItemEntryDetail
	ID   int64
	Seen bool
	At   time.Time
}

// inboxOf is the inbox kam serves, with its item and reminder kinds.
func inboxOf(db *pgxpool.Pool) inbox.Service {
	return inbox.NewService(&app.App{DB: db}, reminders.InboxKind())
}

// itemEntries is the first page of the person's inbox about changes to work, all of it or the unread entries only.
func itemEntries(t *testing.T, db *pgxpool.Pool, person uuid.UUID, unread bool) []itemEntry {
	t.Helper()
	entries, _, err := inboxOf(db).List(t.Context(), person, inbox.Page{Kinds: []string{"item"}, Unread: unread, Limit: inbox.PageSize})
	if err != nil {
		t.Fatal(err)
	}
	out := make([]itemEntry, len(entries))
	for i, one := range entries {
		out[i] = itemEntry{ItemEntryDetail: one.Detail.(inbox.ItemEntryDetail), ID: one.ID, Seen: one.Seen, At: one.At}
	}
	return out
}
