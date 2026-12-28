package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/core/reminders"

	"github.com/google/uuid"
)

// A person's own reminders, from the buttons of a chat provider. The reminders service takes the person on every call
// and finds only their own, so a button pressed by anyone else finds nothing.

func (c chatCore) SnoozeRun(ctx context.Context, person uuid.UUID, run int64, choice string) (time.Time, error) {
	until, err := c.s.Reminders.SnoozeRun(ctx, person, run, choice)
	return until, reminderError(err)
}

func (c chatCore) Reminder(ctx context.Context, person, reminder uuid.UUID) (chat.Reminder, error) {
	return c.reminder(c.s.Reminders.Get(ctx, person, reminder))
}

func (c chatCore) MoveReminder(ctx context.Context, person, reminder uuid.UUID, choice string) (chat.Reminder, error) {
	return c.reminder(c.s.Reminders.Move(ctx, person, reminder, choice))
}

func (c chatCore) CancelReminder(ctx context.Context, person, reminder uuid.UUID) (chat.Reminder, error) {
	return c.reminder(c.s.Reminders.Remove(ctx, person, reminder))
}

func (c chatCore) SetReminderItem(ctx context.Context, person, reminder uuid.UUID, key string) (chat.Reminder, error) {
	return c.reminder(c.s.Reminders.Edit(ctx, person, reminder, reminders.Change{Item: &key}))
}

// SetReminderPlace sets the place of this provider's channel only; another channel's stays as it is.
func (c chatCore) SetReminderPlace(ctx context.Context, person, reminder uuid.UUID, place json.RawMessage, onlyMe bool) (chat.Reminder, error) {
	places, err := c.s.Reminders.Places(ctx, person, reminder)
	if err != nil {
		return chat.Reminder{}, reminderError(err)
	}
	delete(places, c.kind)
	if place != nil {
		places[c.kind] = reminders.PostedAt(place, nil, false, onlyMe)
	}
	return c.reminder(c.s.Reminders.Edit(ctx, person, reminder, reminders.Change{Places: &places}))
}

func (c chatCore) reminder(r reminders.Reminder, err error) (chat.Reminder, error) {
	if err != nil {
		return chat.Reminder{}, reminderError(err)
	}
	place, posted := r.Places[c.kind]
	out := chat.Reminder{ID: r.ID, Title: r.Title, Item: r.Item, Posted: posted, OnlyMe: place.OnlyMe,
		Schedule: r.ScheduleWords + " (" + strings.ReplaceAll(r.Zone, "_", " ") + ")", Once: r.Schedule.Kind == "once", Removed: r.DeletedAt.Valid}
	if r.NextAt.Valid {
		zone, _ := time.LoadLocation(r.Zone)
		if zone == nil {
			zone = time.UTC
		}
		out.When = reminders.When(r.NextAt.Time, time.Now(), zone)
	}
	return out, nil
}

func reminderError(err error) error {
	if errors.Is(err, reminders.ErrNotFound) {
		return chat.ErrNoReminder
	}
	if refusal, ok := errors.AsType[reminders.Refusal](err); ok {
		return chat.ReminderRefusal{Message: refusal.Detail}
	}
	return err
}
