package notifications

import (
	"context"
	"slices"
	"strings"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/notifications/queries"
	"kam/internal/core/webhooks"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Starter begins the transactions of the notification job, such as a pool.
type Starter interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// DeliverQueuedChanges tells people and webhooks of what changed: it takes the queued changes, the oldest of each item first,
// decides who hears of each, and fills inboxes with what waited long enough. It says whose inbox changed.
func DeliverQueuedChanges(ctx context.Context, db Starter) ([]uuid.UUID, error) {
	var touched []uuid.UUID
	var err error
	for range 20 {
		var claimed int
		var filled []uuid.UUID
		claimed, filled, err = deliverBatch(ctx, db)
		touched = append(touched, filled...)
		if err != nil || claimed == 0 {
			break
		}
	}
	slices.SortFunc(touched, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return slices.Compact(touched), err
}

// DeliverQueuedChanges runs the job and tells the open pages of whoever's inbox changed.
func (s Service) DeliverQueuedChanges(ctx context.Context) error {
	touched, err := DeliverQueuedChanges(ctx, s.DB)
	for _, person := range touched {
		s.Announce(ctx, app.PersonChannel(person))
	}
	return err
}

// deliverBatch is one transaction: the next change of each item, then the inbox, so that a later change of an item
// sees the entries of the one before it, as when each change was told of in its own transaction.
func deliverBatch(ctx context.Context, db Starter) (int, []uuid.UUID, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }() // After Commit this does nothing.
	q := queries.New(tx)
	now, err := q.Now(ctx)
	if err != nil {
		return 0, nil, err
	}
	claimed, err := q.ClaimQueued(ctx, 100)
	if err != nil {
		return 0, nil, err
	}
	if len(claimed) > 0 {
		channels, err := loadChannels(ctx, q)
		if err != nil {
			return 0, nil, err
		}
		for _, one := range claimed {
			if one.Recipients == nil {
				if err := webhooks.Queue(ctx, tx, one.ActivityID, decide.WebhookEvent(one.Field)); err != nil {
					return 0, nil, err
				}
			}
			t := notifier{ctx: ctx, q: q, now: now.Time, channels: channels}
			if err := t.notify(one); err != nil {
				return 0, nil, err
			}
			if err := q.Unqueue(ctx, one.ID); err != nil {
				return 0, nil, err
			}
		}
	}
	filled, err := fill(ctx, tx)
	if err != nil {
		return 0, nil, err
	}
	return len(claimed), filled, tx.Commit(ctx)
}

// notifier tells of one change.
type notifier struct {
	ctx       context.Context
	q         *queries.Queries
	now       time.Time
	channels  []decide.Channel
	change    decide.Change
	comment   *int64
	item      queries.ChangedItemRow
	followers []decide.Follower
}

func (t *notifier) notify(row queries.ClaimQueuedRow) error {
	t.change = decide.Change{ID: row.ActivityID, Item: row.ItemID, Actor: row.ActorID, Field: row.Field, Old: row.OldValue,
		New: row.NewValue, Via: row.Via, Mentions: row.Mentions, At: row.CreatedAt.Time}
	t.comment = row.CommentID
	if row.Recipients == nil {
		if gone, err := t.dissolved(); gone || err != nil {
			return err
		}
	}
	var err error
	if t.item, err = t.q.ChangedItem(t.ctx, row.ItemID); err != nil {
		return err
	}
	if err := t.loadFollowers(); err != nil {
		return err
	}
	if row.Recipients != nil {
		return t.notifyOnly(row.Recipients)
	}
	undone, told, err := t.takeUndone()
	if err != nil {
		return err
	}
	var thread []uuid.UUID
	if t.change.Field == "comment" && t.comment != nil {
		if thread, err = t.q.ThreadAuthors(t.ctx, queries.ThreadAuthorsParams{CommentID: *t.comment, Actor: t.change.Actor}); err != nil {
			return err
		}
	}
	for _, person := range decide.Recipients(t.change, t.followers, undone, told, thread) {
		if err := t.collect(person); err != nil {
			return err
		}
	}
	return nil
}

// loadFollowers reads who followed the item at the change: the job runs a few seconds after it, and someone assigned
// since hears of that assignment, not of what came before it.
func (t *notifier) loadFollowers() error {
	rows, err := t.q.Followers(t.ctx, t.change.Item)
	if err != nil {
		return err
	}
	later, err := t.q.LaterAssignments(t.ctx, queries.LaterAssignmentsParams{ItemID: t.change.Item, After: t.change.ID})
	if err != nil {
		return err
	}
	now := make([]decide.Follower, 0, len(rows))
	for _, f := range rows {
		now = append(now, decide.Follower{Person: f.PersonID, Watching: f.Watching, Assigned: f.Assigned, Watcher: f.Watcher})
	}
	since := make([]decide.Change, 0, len(later))
	for _, c := range later {
		since = append(since, decide.Change{Old: c.OldValue, New: c.NewValue})
	}
	t.followers = decide.FollowersAt(now, since)
	return nil
}

// notifyOnly tells the people a change names, such as whom an edit newly mentions, as if it were new to them.
func (t *notifier) notifyOnly(people []uuid.UUID) error {
	for _, person := range people {
		key := queries.DropWaitingParams{Recipient: person, ActivityID: t.change.ID}
		if err := t.q.DropWaiting(t.ctx, key); err != nil {
			return err
		}
		if err := t.q.DropEntry(t.ctx, queries.DropEntryParams(key)); err != nil {
			return err
		}
		if err := t.collect(person); err != nil {
			return err
		}
	}
	return nil
}

func (t *notifier) dissolved() (bool, error) {
	if !decide.Dissolved(t.change, false) {
		return false, nil
	}
	exists, err := t.q.GroupExists(t.ctx, queries.GroupExistsParams{Field: t.change.Field, ID: t.change.Old})
	return !exists, err
}

// takeUndone drops what each person has not read yet of the run of changes this one sets back. Still waiting, it goes
// at once. In the inbox, only when every change of the run was made by whoever sets it back, a short while before:
// someone who changed something by mistake sets it back without telling anyone. Otherwise the change back is told as
// any other. It says who are not told of the change back, and who an alert already told of the run, to hear of it.
func (t *notifier) takeUndone() (undone, told []uuid.UUID, err error) {
	rows, err := t.q.UnreadOnItem(t.ctx, queries.UnreadOnItemParams{ItemID: t.change.Item, Field: t.change.Field, Before: t.change.ID})
	if err != nil {
		return nil, nil, err
	}
	// What each person would lose: the changes of the run that this one goes on with, newest first.
	taken := map[uuid.UUID][]decide.Unread{}
	first := int64(0)
	for person, unread := range byRecipient(rows, t.change) {
		start := decide.UndoStart(unread, t.change, person)
		if start < 0 {
			continue
		}
		taken[person] = slices.DeleteFunc(slices.Clone(unread[:start+1]), func(u decide.Unread) bool { return !decide.Continues(u.Change, t.change) })
		if first == 0 || unread[start].ID < first {
			first = unread[start].ID
		}
	}
	var run []decide.RunChange
	if len(taken) > 0 {
		if run, err = t.changesOfRun(first); err != nil {
			return nil, nil, err
		}
	}
	for person, changes := range taken {
		from := changes[len(changes)-1].ID
		inInbox := slices.ContainsFunc(changes, func(u decide.Unread) bool { return !u.Waiting })
		if inInbox && !decide.QuickUndo(slices.DeleteFunc(slices.Clone(run), func(c decide.RunChange) bool { return c.ID < from }), t.change, person) {
			continue
		}
		alerted := false
		for _, u := range changes {
			key := queries.DropWaitingParams{Recipient: person, ActivityID: u.ID}
			if u.Waiting {
				err = t.q.DropWaiting(t.ctx, key)
			} else {
				err = t.q.DropEntry(t.ctx, queries.DropEntryParams(key))
			}
			if err != nil {
				return nil, nil, err
			}
			alerted = alerted || u.Alerted
		}
		if alerted {
			told = append(told, person)
		} else {
			undone = append(undone, person)
		}
	}
	return undone, told, nil
}

// changesOfRun reads the changes of the field from first on, up to this one.
func (t *notifier) changesOfRun(first int64) ([]decide.RunChange, error) {
	rows, err := t.q.ChangesOfRun(t.ctx, queries.ChangesOfRunParams{ItemID: t.change.Item, Field: t.change.Field, First: first, Before: t.change.ID})
	run := make([]decide.RunChange, len(rows))
	for i, r := range rows {
		run[i] = decide.RunChange{Change: decide.Change{ID: r.ID, Item: t.change.Item, Actor: r.ActorID, Field: t.change.Field,
			Old: r.OldValue, New: r.NewValue, At: r.CreatedAt.Time}, ReadBy: r.ReadBy}
	}
	return run, err
}

// byRecipient sorts what people have not read yet of the field by person, newest first as the rows come.
func byRecipient(rows []queries.UnreadOnItemRow, next decide.Change) map[uuid.UUID][]decide.Unread {
	out := map[uuid.UUID][]decide.Unread{}
	for _, r := range rows {
		out[r.RecipientID] = append(out[r.RecipientID], decide.Unread{Change: decide.Change{ID: r.ID, Item: next.Item, Actor: r.ActorID,
			Field: next.Field, Old: r.OldValue, New: r.NewValue, Mentions: r.Mentions, At: r.CreatedAt.Time}, Waiting: r.Waiting, Alerted: r.Alerted})
	}
	return out
}
