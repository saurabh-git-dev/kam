package notifications

import (
	"context"
	"slices"
	"time"

	"kam/internal/core/notifications/decide"
	"kam/internal/core/notifications/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// collect puts the change in the queue of the person's inbox, when a channel of theirs wants it: at once for what
// is about them, else to gather with what waits for them on the item. first and since carry on a run of changes.
func (t *notifier) collect(person uuid.UUID, first *int64, since *time.Time) error {
	wanted, err := t.wanted(person)
	if err != nil || !wanted {
		return err
	}
	kind := decide.Kind(t.change, person)
	var earliest *time.Time
	if !decide.AtOnce(kind) {
		waiting, err := t.q.EarliestWaiting(t.ctx, queries.EarliestWaitingParams{Recipient: person, ItemID: t.change.Item})
		if err != nil {
			return err
		}
		if waiting.Valid {
			earliest = &waiting.Time
		}
	}
	start, ready := decide.Queue(kind, since, earliest, t.now)
	if !decide.AtOnce(kind) {
		err := t.q.ReadyOnItem(t.ctx, queries.ReadyOnItemParams{Ready: stamp(ready), Recipient: person, ItemID: t.change.Item})
		if err != nil {
			return err
		}
	}
	return t.q.Enqueue(t.ctx, queries.EnqueueParams{Recipient: person, ActivityID: t.change.ID, FirstActivityID: first,
		StartedAt: stamp(start), ReadyAt: stamp(ready)})
}

// wanted tells whether any channel of the person has a rule that takes the change.
func (t *notifier) wanted(person uuid.UUID) (bool, error) {
	ties, err := t.q.PersonTies(t.ctx, queries.PersonTiesParams{Person: person, CommentID: t.comment})
	if err != nil {
		return false, err
	}
	rows, err := t.q.PersonRules(t.ctx, person)
	if err != nil {
		return false, err
	}
	var follows decide.Follower
	if i := slices.IndexFunc(t.followers, func(f decide.Follower) bool { return f.Person == person }); i >= 0 {
		follows = t.followers[i]
	}
	about := decide.Ties{Assigned: follows.Assigned, Watching: follows.Watching, Created: t.item.CreatedBy == person, InThread: ties.InThread}
	event, relations := decide.Event(t.change, person, about), decide.Relations(t.change, person, about)
	item := decide.Item{Project: t.item.ProjectID, Priority: t.item.Priority}
	for _, c := range t.channels {
		if !c.Usable(slices.Contains(ties.Accounts, c.Kind)) {
			continue
		}
		if _, ok := decide.Choose(c, rulesOf(rows, c.Kind), event, item, relations, t.now, decide.Zone(ties.TimeZone)); ok {
			return true, nil
		}
	}
	return false, nil
}

// fill moves what waited long enough into inboxes. An unread entry that the change goes on with gives way to it, which
// keeps where that run started and whether an alert told of it.
func fill(ctx context.Context, db queries.DBTX) ([]uuid.UUID, error) {
	q := queries.New(db)
	rows, err := q.ClaimReady(ctx)
	if err != nil {
		return nil, err
	}
	var touched []uuid.UUID
	for _, r := range rows {
		change := decide.Change{ID: r.ID, Item: r.ItemID, Field: r.Field, Old: r.OldValue, New: r.NewValue, Mentions: r.Mentions}
		first, told := r.FirstActivityID, false
		before, err := q.UnreadOnItem(ctx, queries.UnreadOnItemParams{ItemID: r.ItemID, Field: r.Field, Before: r.ID,
			Recipient: pgtype.UUID{Bytes: r.Recipient, Valid: true}})
		if err != nil {
			return nil, err
		}
		for _, p := range before {
			prev := decide.Change{ID: p.ID, Item: r.ItemID, Field: p.Field, Old: p.OldValue, New: p.NewValue, Mentions: p.Mentions}
			if !decide.Merges(decide.Change{ID: p.FirstID, Old: p.FirstOld}, prev, change, r.Recipient) {
				continue
			}
			first, told = &p.FirstID, told || p.Alerted
			if err := q.DropEntry(ctx, queries.DropEntryParams{Recipient: r.Recipient, ActivityID: p.ID}); err != nil {
				return nil, err
			}
		}
		added, err := AddEntry(ctx, db, Entry{Recipient: r.Recipient, Activity: r.ID, First: first, Alerted: told})
		if err != nil {
			return nil, err
		}
		if added {
			touched = append(touched, r.Recipient)
		}
	}
	return touched, nil
}

func loadChannels(ctx context.Context, q *queries.Queries) ([]decide.Channel, error) {
	rows, err := q.Channels(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]decide.Channel, 0, len(rows))
	for _, r := range rows {
		// A channel that core sends through and that is not set up, such as Slack while it is disconnected, is off
		// until it is: nothing waits for it.
		c := decide.Channel{Kind: r.Provider, Enabled: r.Enabled && r.Ready, Hidden: r.Hidden, Keeps: r.Keeps, NeedsAccount: r.NeedsAccount}
		c.Timing.LeastMinutes, c.Timing.Bundle, c.Timing.Digests = int(r.LeastMinutes), r.Bundle, r.Digests
		c.Timing.Gather = time.Duration(r.GatherSeconds) * time.Second
		out = append(out, c)
	}
	return out, nil
}

// rulesOf are the person's rules for one channel, as the rules read them.
func rulesOf(rows []queries.PersonRulesRow, provider string) []decide.Rule {
	var out []decide.Rule
	for _, r := range rows {
		if r.Provider != provider {
			continue
		}
		rule := decide.Rule{Position: int(r.Position), Enabled: r.Enabled, Schedule: r.Schedule, Events: r.Events,
			Priorities: r.Priorities, Relations: r.Relations, Scope: r.Scope, Projects: r.Projects}
		if r.Minutes != nil {
			rule.Minutes = new(int(*r.Minutes))
		}
		if r.Day != nil {
			rule.Day = new(int(*r.Day))
		}
		if r.At.Valid {
			rule.At = new(time.Duration(r.At.Microseconds) * time.Microsecond)
		}
		out = append(out, rule)
	}
	return out
}

func stamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
