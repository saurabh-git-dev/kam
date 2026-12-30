package host

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ActingReminders reads the acting person's own reminders. Each reads only a reminder of theirs: anyone else's is
// ErrNoReminder, as one that does not exist.
type ActingReminders interface {
	// Reminder is one of the person's reminders as it is now, such as to draw an answer that made it again.
	Reminder(ctx context.Context, reminder uuid.UUID) (Reminder, error)
}

// ActingRemindersInWork is what a provider does with the acting person's own reminders in a unit of work, such as from
// the buttons under a reminder or under Pilot's answer. Each acts only on a reminder of theirs.
type ActingRemindersInWork interface {
	ActingReminders
	// SnoozeRun puts a run of a reminder away until later, by one of Snoozes, and says until when.
	SnoozeRun(ctx context.Context, run int64, choice string) (time.Time, error)
	// MoveReminder moves a one-time reminder to later from now, by one of Snoozes.
	MoveReminder(ctx context.Context, reminder uuid.UUID, choice string) (Reminder, error)
	// CancelReminder removes a reminder. It can be restored in kam for a while.
	CancelReminder(ctx context.Context, reminder uuid.UUID) (Reminder, error)
	// SetReminderItem ties a reminder to another work item that the person may read, by its key.
	SetReminderItem(ctx context.Context, reminder uuid.UUID, key string) (Reminder, error)
	// SetReminderPlace posts a reminder in a place of the provider's own, for everyone there or with onlyMe for the
	// person alone, or with nil sends it to the person directly.
	SetReminderPlace(ctx context.Context, reminder uuid.UUID, place json.RawMessage, onlyMe bool) (Reminder, error)
}

// Snoozes are the choices a reminder can be put off by: 10 minutes, an hour, 3 hours, or tomorrow morning.
var Snoozes = []string{"10m", "1h", "3h", "tomorrow"}

// Reminder is a person's reminder as a button's answer shows it.
type Reminder struct {
	ID    uuid.UUID
	Title string
	// When is its next run as a clock and a distance, such as 12:53 (in 2 min), or empty when it has none.
	When string
	// Schedule is how often it runs, in words with its time zone, such as Every day at 08:00 (Asia/Kolkata).
	Schedule string
	Once     bool   // It runs once, so it can move to later.
	Item     string // The key of its work item, or empty.
	Posted   bool   // It is posted in a place.
	OnlyMe   bool   // Only the person sees it in that place.
	Removed  bool   // It was cancelled, and can be restored in kam for a while.
}

var ErrNoReminder = errors.New("that reminder does not exist")

// ReminderRefusal is a change of a reminder that its rules refuse, with why.
type ReminderRefusal struct{ Message string }

func (r ReminderRefusal) Error() string { return r.Message }
