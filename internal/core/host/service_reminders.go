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

// reminders is the reminders service, in the unit of work when there is one.
func (c actingCore) reminders() *reminders.Service {
	if c.tx == nil {
		return c.s.Reminders
	}
	in := *c.s.Reminders
	in.Queries = in.Queries.WithTx(c.tx)
	return &in
}

func (c actingCore) SnoozeRun(ctx context.Context, run int64, choice string) (time.Time, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return time.Time{}, nobody
	}
	until, err := c.reminders().SnoozeRun(ctx, person, run, choice)
	return until, reminderError(err)
}

func (c actingCore) Reminder(ctx context.Context, reminder uuid.UUID) (host.Reminder, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Reminder{}, nobody
	}
	return c.reminder(c.reminders().Get(ctx, person, reminder))
}

func (c actingCore) MoveReminder(ctx context.Context, reminder uuid.UUID, choice string) (host.Reminder, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Reminder{}, nobody
	}
	return c.reminder(c.reminders().Move(ctx, person, reminder, choice))
}

func (c actingCore) CancelReminder(ctx context.Context, reminder uuid.UUID) (host.Reminder, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Reminder{}, nobody
	}
	return c.reminder(c.reminders().Remove(ctx, person, reminder))
}

func (c actingCore) SetReminderItem(ctx context.Context, reminder uuid.UUID, key string) (host.Reminder, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Reminder{}, nobody
	}
	return c.reminder(c.reminders().Edit(ctx, person, reminder, reminders.Change{Item: &key}))
}

// SetReminderPlace sets the place of this provider's channel only; another channel's stays as it is.
func (c actingCore) SetReminderPlace(ctx context.Context, reminder uuid.UUID, place json.RawMessage, onlyMe bool) (host.Reminder, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return host.Reminder{}, nobody
	}
	places, err := c.reminders().Places(ctx, person, reminder)
	if err != nil {
		return host.Reminder{}, reminderError(err)
	}
	delete(places, c.kind)
	if place != nil {
		places[c.kind] = reminders.PostedAt(place, nil, false, onlyMe)
	}
	return c.reminder(c.reminders().Edit(ctx, person, reminder, reminders.Change{Places: &places}))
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
