package notifications

import (
	"context"
	"errors"
	"slices"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/notifications/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Entry is an inbox entry to add: a change for a person, the run of changes it ends, whether an alert told of that run
// already, and for the note of a reaction, the emoji and who reacted.
type Entry struct {
	Recipient uuid.UUID
	Activity  int64
	First     *int64
	Alerted   bool
	Reaction  string
	ReactedBy uuid.UUID
}

// AddEntry puts the entry in the person's inbox, shown when the rule of their inbox says, and queues its emails, pushes
// and chat messages as the rules of those channels say. A machine gets none, except a bot the change mentions. A note of
// a reaction replaces the earlier note of the change. It tells whether the inbox changed.
func AddEntry(ctx context.Context, db queries.DBTX, e Entry) (bool, error) {
	q := queries.New(db)
	w, err := weigh(ctx, q, e.Recipient, e.Activity)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !decide.Receives(w.facts.Machine, w.facts.Kind == "bot", slices.Contains(w.change.Mentions, e.Recipient)) {
		return false, nil
	}
	if e.Reaction != "" {
		w.change = decide.AsReaction(w.change, e.ReactedBy)
	}
	add := queries.InsertEntryParams{Recipient: e.Recipient, ActivityID: e.Activity, FirstActivityID: e.First, Alerted: e.Alerted}
	if e.Reaction != "" {
		add.Reaction, add.ReactedBy = &e.Reaction, pgtype.UUID{Bytes: e.ReactedBy, Valid: true}
	}
	var inbox *int
	if i := slices.IndexFunc(w.channels, func(c decide.Channel) bool { return c.Keeps }); i >= 0 {
		if r, ok := w.choose(w.channels[i]); ok {
			inbox = r.Minutes
		}
	}
	if shown, ok := decide.ShownAt(inbox, e.Reaction != "", w.now, w.zone); ok {
		add.ShownAt = stamp(shown)
	}
	if w.facts.Seen && e.Reaction == "" {
		add.ReadAt = stamp(w.now)
	}
	added, err := q.InsertEntry(ctx, add)
	if err != nil || len(added) == 0 {
		return false, err
	}
	if !added[0] || add.ReadAt.Valid || !w.facts.Member {
		return true, nil
	}
	for _, c := range w.channels {
		if c.Keeps || !c.Usable(slices.Contains(w.facts.Accounts, c.Kind)) {
			continue
		}
		if r, ok := w.choose(c); ok {
			if err := w.deliver(ctx, q, c, r); err != nil {
				return false, err
			}
		}
	}
	return true, nil
}

// weighed is a change as one person's rules read it, with what deciding when it reaches them needs.
type weighed struct {
	person   uuid.UUID
	activity int64
	facts    queries.EntryFactsRow
	change   decide.Change
	ties     decide.Ties
	item     decide.Item
	now      time.Time
	zone     *time.Location
	quiet    *decide.Quiet
	channels []decide.Channel
	rules    []queries.PersonRulesRow
}

func weigh(ctx context.Context, q *queries.Queries, person uuid.UUID, activity int64) (*weighed, error) {
	f, err := q.EntryFacts(ctx, queries.EntryFactsParams{Person: person, ActivityID: activity})
	if err != nil {
		return nil, err
	}
	channels, err := loadChannels(ctx, q)
	if err != nil {
		return nil, err
	}
	rules, err := q.PersonRules(ctx, person)
	if err != nil {
		return nil, err
	}
	quiet, err := quietOf(ctx, q, person)
	if err != nil {
		return nil, err
	}
	return &weighed{
		person: person, activity: activity, facts: f,
		change: decide.Change{ID: activity, Item: f.ItemID, Actor: f.ActorID, Field: f.Field, Old: f.OldValue, New: f.NewValue,
			Via: f.Via, Mentions: f.Mentions},
		ties:     decide.Ties{Assigned: f.Assigned, Watching: f.Watching, Created: f.Created, InThread: f.InThread},
		item:     decide.Item{Project: f.ProjectID, Priority: f.Priority},
		now:      f.Now.Time,
		zone:     decide.Zone(f.TimeZone),
		quiet:    quiet,
		channels: channels, rules: rules,
	}, nil
}

// choose is the rule of the person's place in the channel that decides when the change goes out there.
func (w *weighed) choose(c decide.Channel) (decide.Rule, bool) {
	event, relations := decide.Event(w.change, w.person, w.ties), decide.Relations(w.change, w.person, w.ties)
	return decide.Choose(c, rulesOf(w.rules, c.Kind), event, w.item, relations, w.now, w.zone)
}

// deliver queues the change in the channel as the rule says. What goes right away gathers with the batch waiting to go
// out within the minute, and that batch moves to the same time.
func (w *weighed) deliver(ctx context.Context, q *queries.Queries, c decide.Channel, r decide.Rule) error {
	pending, err := q.PendingDeliveries(ctx, queries.PendingDeliveriesParams{Person: w.person, Provider: &c.Kind})
	if err != nil {
		return err
	}
	var gathering *time.Time
	var batch []queries.PendingDeliveriesRow
	for _, p := range pending {
		if p.ActivityID == w.activity || !decide.JoinsBatch(c, pendingOf(p, w.facts.ItemID), w.now) {
			continue
		}
		batch = append(batch, p)
		if gathering == nil || p.BatchStarted.Time.Before(*gathering) {
			gathering = new(p.BatchStarted.Time)
		}
	}
	var quiet *time.Time
	if until, ok := decide.QuietUntil(w.quiet, w.item.Priority, w.now, w.zone); ok {
		quiet = &until
	}
	d, ok := decide.Schedule(c, r, quiet, gathering, w.now, w.zone)
	if !ok {
		return nil
	}
	add := queries.AddDeliveryParams{Person: w.person, Provider: c.Kind, ActivityID: w.activity, DueAt: stamp(d.Due),
		BatchStarted: stamp(d.BatchStarted), Schedule: r.Schedule, At: timeOf(r.At)}
	if r.Minutes != nil {
		add.Minutes = new(int32(*r.Minutes))
	}
	if r.Day != nil {
		add.Day = new(int16(*r.Day))
	}
	if err := q.AddDelivery(ctx, add); err != nil {
		return err
	}
	for _, p := range batch {
		if !p.BatchStarted.Time.Equal(d.BatchStarted) || p.DueAt.Time.Equal(d.Due) {
			continue
		}
		err := q.MoveDelivery(ctx, queries.MoveDeliveryParams{Person: w.person, Provider: c.Kind, ActivityID: p.ActivityID, DueAt: stamp(d.Due)})
		if err != nil {
			return err
		}
	}
	return nil
}

func pendingOf(p queries.PendingDeliveriesRow, item uuid.UUID) decide.Pending {
	out := decide.Pending{Schedule: p.Schedule, Due: p.DueAt.Time, SameItem: p.ItemID == item}
	if p.Minutes != nil {
		out.Minutes = new(int(*p.Minutes))
	}
	return out
}

// Reschedule puts what waits for the person in a channel back under the rules after their place there changed: what no
// rule takes now is dropped, and what another rule decides waits as that rule says.
func Reschedule(ctx context.Context, db queries.DBTX, person uuid.UUID, provider string) error {
	q := queries.New(db)
	pending, err := q.PendingDeliveries(ctx, queries.PendingDeliveriesParams{Person: person, Provider: &provider})
	if err != nil {
		return err
	}
	for _, p := range pending {
		w, err := weigh(ctx, q, person, p.ActivityID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(w.channels, func(c decide.Channel) bool { return c.Kind == provider })
		var r decide.Rule
		ok := i >= 0
		if ok {
			r, ok = w.choose(w.channels[i])
		}
		if ok && sameTiming(p, r) {
			continue
		}
		if err := q.DropDelivery(ctx, queries.DropDeliveryParams{Person: person, Provider: provider, ActivityID: p.ActivityID}); err != nil {
			return err
		}
		if ok {
			if err := w.deliver(ctx, q, w.channels[i], r); err != nil {
				return err
			}
		}
	}
	return nil
}

func sameTiming(p queries.PendingDeliveriesRow, r decide.Rule) bool {
	same := func(a *int, b int, valid bool) bool { return a == nil && !valid || a != nil && valid && *a == b }
	var minutes, day int
	if p.Minutes != nil {
		minutes = int(*p.Minutes)
	}
	if p.Day != nil {
		day = int(*p.Day)
	}
	at := timeOf(r.At)
	return p.Schedule == r.Schedule && same(r.Minutes, minutes, p.Minutes != nil) && same(r.Day, day, p.Day != nil) &&
		at.Valid == p.At.Valid && at.Microseconds == p.At.Microseconds
}

// RescheduleForQuietHours moves what waits to go out right away or in a bundle after the person's quiet hours or snooze changed: it goes
// when its rule says, held to the end of the quiet hours that now cover it. A digest keeps its time.
func RescheduleForQuietHours(ctx context.Context, db queries.DBTX, person uuid.UUID) error {
	q := queries.New(db)
	now, err := q.Now(ctx)
	if err != nil {
		return err
	}
	pending, err := q.PendingDeliveries(ctx, queries.PendingDeliveriesParams{Person: person})
	if err != nil {
		return err
	}
	channels, err := loadChannels(ctx, q)
	if err != nil {
		return err
	}
	quiet, err := quietOf(ctx, q, person)
	if err != nil {
		return err
	}
	zone, err := q.PersonZone(ctx, person)
	if err != nil {
		return err
	}
	for _, p := range pending {
		i := slices.IndexFunc(channels, func(c decide.Channel) bool { return c.Kind == p.Provider })
		if i < 0 || p.Schedule != notification.EveryMinute || !p.DueAt.Time.After(now.Time) {
			continue
		}
		var until *time.Time
		if t, ok := decide.QuietUntil(quiet, p.Priority, now.Time, decide.Zone(zone)); ok {
			until = &t
		}
		var minutes *int
		if p.Minutes != nil {
			minutes = new(int(*p.Minutes))
		}
		due := decide.Held(channels[i], minutes, p.DueAt.Time, until, now.Time, decide.Zone(zone))
		if due.Equal(p.DueAt.Time) {
			continue
		}
		err := q.MoveDelivery(ctx, queries.MoveDeliveryParams{Person: person, Provider: p.Provider, ActivityID: p.ActivityID, DueAt: stamp(due)})
		if err != nil {
			return err
		}
	}
	return nil
}

// quietOf are the person's quiet hours and snooze, nil when they set none.
func quietOf(ctx context.Context, q *queries.Queries, person uuid.UUID) (*decide.Quiet, error) {
	rows, err := q.QuietOf(ctx, person)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	r := rows[0]
	out := &decide.Quiet{Enabled: r.Enabled, Start: sinceMidnight(r.StartTime), End: sinceMidnight(r.EndTime), UrgentThrough: r.UrgentThrough}
	for _, d := range r.Days {
		out.Days = append(out.Days, int(d))
	}
	if r.SnoozedUntil.Valid {
		out.SnoozedUntil = new(r.SnoozedUntil.Time)
	}
	return out, nil
}

// quietUntilNow is when the quiet hours or snooze that cover now end, whatever an item's priority; false when none does.
func quietUntilNow(ctx context.Context, q *queries.Queries, person uuid.UUID) (pgtype.Timestamptz, error) {
	quiet, err := quietOf(ctx, q, person)
	if err != nil || quiet == nil {
		return pgtype.Timestamptz{}, err
	}
	now, err := q.Now(ctx)
	if err != nil {
		return pgtype.Timestamptz{}, err
	}
	zone, err := q.PersonZone(ctx, person)
	if err != nil {
		return pgtype.Timestamptz{}, err
	}
	if until, ok := decide.QuietUntil(quiet, "", now.Time, decide.Zone(zone)); ok {
		return stamp(until), nil
	}
	return pgtype.Timestamptz{}, nil
}

func sinceMidnight(t pgtype.Time) time.Duration {
	return time.Duration(t.Microseconds) * time.Microsecond
}

func timeOf(d *time.Duration) pgtype.Time {
	if d == nil {
		return pgtype.Time{}
	}
	return pgtype.Time{Microseconds: d.Microseconds(), Valid: true}
}
