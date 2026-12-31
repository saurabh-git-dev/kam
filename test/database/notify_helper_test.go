package database

import (
	"strings"
	"testing"

	"kam/internal/core/notifications"
	"kam/internal/core/notifications/decide"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// notifyNow runs the notification job once, as its round does every few seconds: what changed is told of, and what waited
// long enough enters the inbox.
func notifyNow(t *testing.T, db notifications.Starter) {
	t.Helper()
	if _, err := notifications.DeliverQueuedChanges(t.Context(), db); err != nil {
		t.Fatal(err)
	}
}

// addEntries adds an inbox entry for the person of each change the query names, as the notification job does.
func addEntries(t *testing.T, db *pgxpool.Pool, person uuid.UUID, changes string, args ...any) {
	t.Helper()
	rows, err := db.Query(t.Context(), changes, args...)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if _, err := notifications.AddEntry(t.Context(), db, notifications.Entry{Recipient: person, Activity: id}); err != nil {
			t.Fatal(err)
		}
	}
}

// unreadKinds are the kinds of the person's unread inbox entries, oldest first.
func unreadKinds(t *testing.T, db *pgxpool.Pool, person uuid.UUID) string {
	t.Helper()
	rows, err := db.Query(t.Context(), `SELECT h.field,coalesce(h.new_value,''),h.mentions FROM inbox_entries e JOIN item_activities h ON h.id=e.item_activity_id
 WHERE e.recipient_id=$1 AND e.read_at IS NULL ORDER BY h.id`, person)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var kinds []string
	for rows.Next() {
		var c decide.Change
		if err := rows.Scan(&c.Field, &c.New, &c.Mentions); err != nil {
			t.Fatal(err)
		}
		kinds = append(kinds, decide.Kind(c, person))
	}
	return strings.Join(kinds, " ")
}
