package database

import (
	"testing"

	"kam/internal/core/notifications"
)

// notifyNow runs the notification job once, as its round does every few seconds: what changed is told of, and what waited
// long enough enters the inbox.
func notifyNow(t *testing.T, db notifications.Starter) {
	t.Helper()
	if _, err := notifications.Process(t.Context(), db); err != nil {
		t.Fatal(err)
	}
}
