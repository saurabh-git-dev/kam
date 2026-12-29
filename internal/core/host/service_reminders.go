package host

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/reminders"

	"github.com/google/uuid"
)

// A person's own reminders, from the buttons of a provider. The reminders service takes the person on every call
// and finds only their own, so a button pressed by anyone else finds nothing.

func (c hostCore) SnoozeRun(ctx context.Context, person uuid.UUID, run int64, choice string) (time.Time, error) {
	until, err := c.s.Reminders.SnoozeRun(ctx, person, run, choice)
	return until, reminderError(err)
}

func (c hostCore) Reminder(ctx context.Context, person, reminder uuid.UUID) (host.Reminder, error) {
	return c.reminder(c.s.Reminders.Get(ctx, person, reminder))
}

func (c hostCore) MoveReminder(ctx context.Context, person, reminder uuid.UUID, choice string) (host.Reminder, error) {
	return c.reminder(c.s.Reminders.Move(ctx, person, reminder, choice))
}

func (c hostCore) CancelReminder(ctx context.Context, person, reminder uuid.UUID) (host.Reminder, error) {
	return c.reminder(c.s.Reminders.Remove(ctx, person, reminder))
}

func (c hostCore) SetReminderItem(ctx context.Context, person, reminder uuid.UUID, key string) (host.Reminder, error) {
	return c.reminder(c.s.Reminders.Edit(ctx, person, reminder, reminders.Change{Item: &key}))
}

// SetReminderPlace sets the place of this provider's channel only; another channel's stays as it is.
func (c hostCore) SetReminderPlace(ctx context.Context, person, reminder uuid.UUID, place json.RawMessage, onlyMe bool) (host.Reminder, error) {
	places, err := c.s.Reminders.Places(ctx, person, reminder)
	if err != nil {
		return host.Reminder{}, reminderError(err)
	}
	delete(places, c.kind)
	if place != nil {
		places[c.kind] = reminders.PostedAt(place, nil, false, onlyMe)
	}
	return c.reminder(c.s.Reminders.Edit(ctx, person, reminder, reminders.Change{Places: &places}))
}

func (c hostCore) reminder(r reminders.Reminder, err error) (host.Reminder, error) {
	if err != nil {
		return host.Reminder{}, reminderError(err)
	}
	place, posted := r.Places[c.kind]
	out := host.Reminder{ID: r.ID, Title: r.Title, Item: r.Item, Posted: posted, OnlyMe: place.OnlyMe,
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
		return host.ErrNoReminder
	}
	if refusal, ok := errors.AsType[reminders.Refusal](err); ok {
		return host.ReminderRefusal{Message: refusal.Detail}
	}
	return err
}
