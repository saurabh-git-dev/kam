package reminders

import (
	"context"
	"slices"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// noteKinds are the channels that can send a note. The inbox is not one: it always shows every run.
func noteKinds() []string {
	kinds := []string{}
	for _, one := range notify.Channels.All() {
		if one.Impl.SendNote != nil && !one.Impl.Keeps {
			kinds = append(kinds, one.Kind)
		}
	}
	return kinds
}

// Usable are the channels the person can get reminders in now, of those chosen; with none chosen, their default
// reminder channels.
func (s Service) Usable(ctx context.Context, q *queries.Queries, person uuid.UUID, chosen []string) ([]string, error) {
	kinds := chosen
	if len(chosen) == 0 {
		kinds = noteKinds()
	}
	return q.UsableChannels(ctx, queries.UsableChannelsParams{Person: person, Kinds: kinds, Defaults: len(chosen) == 0})
}

// Channel is a channel besides the inbox that the person can send reminders to.
type Channel struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Default: reminders that name no channels go there.
	Default bool `json:"default" doc:"Whether reminders that name no channels go here."`
}

// Channels are the channels besides the inbox that the person can send reminders to now.
func (s Service) Channels(ctx context.Context, person uuid.UUID) ([]Channel, error) {
	all, err := s.Queries.UsableChannels(ctx, queries.UsableChannelsParams{Person: person, Kinds: noteKinds()})
	if err != nil {
		return nil, err
	}
	defaults, err := s.Usable(ctx, s.Queries, person, nil)
	if err != nil {
		return nil, err
	}
	list := make([]Channel, len(all))
	for i, kind := range all {
		channel, _ := notify.Lookup(kind)
		list[i] = Channel{Key: kind, Name: channel.Name, Default: slices.Contains(defaults, kind)}
	}
	return list, nil
}

// deliverAt is when a run goes to the channels: at once, or when the person's quiet hours end.
func deliverAt(ctx context.Context, q *queries.Queries, person uuid.UUID, at time.Time, zone *time.Location, ignoreQuiet bool) (time.Time, error) {
	if ignoreQuiet {
		return at, nil
	}
	row, err := q.QuietHours(ctx, person)
	if err == pgx.ErrNoRows {
		return at, nil
	}
	if err != nil {
		return at, err
	}
	quiet := decide.Quiet{Enabled: row.Enabled, Start: time.Duration(row.StartMinutes) * time.Minute, End: time.Duration(row.EndMinutes) * time.Minute}
	for _, d := range row.Days {
		quiet.Days = append(quiet.Days, int(d))
	}
	if row.SnoozedUntil.Valid {
		quiet.SnoozedUntil = &row.SnoozedUntil.Time
	}
	if until, ok := decide.QuietUntil(&quiet, "", at, zone); ok {
		return until, nil
	}
	return at, nil
}

// retryAfter is the wait before a run is sent again to the channels that asked for it.
func retryAfter(attempts int32, asked time.Duration) time.Duration {
	if asked > 0 {
		return asked
	}
	return time.Minute << min(attempts, 6)
}

// keptTries is how often a run is tried before what is left is dropped.
const keptTries = 6

// Deliver sends the runs that wait for channels, as far as each channel takes them.
func (s Service) Deliver(ctx context.Context) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	runs, err := q.ClaimDeliveries(ctx)
	if err != nil || len(runs) == 0 {
		return err
	}
	var last error
	for _, run := range runs {
		note := notify.Note{Title: run.Title, Markdown: run.Body, Path: notePath(run.Kind, run.ChatID), Attempts: run.Attempts + 1}
		left, wait := []string{}, time.Duration(0)
		for _, kind := range run.Pending {
			out := s.Send(ctx, kind, run.PersonID, note)
			if out.Err != nil {
				last = out.Err
			}
			if out.IsLater() && note.Attempts < keptTries {
				left = append(left, kind)
				wait = max(wait, retryAfter(run.Attempts, out.After))
			}
		}
		next := pgtype.Timestamptz{}
		if len(left) > 0 {
			next = pgtype.Timestamptz{Time: time.Now().Add(wait), Valid: true}
		}
		if err := q.FinishDelivery(ctx, queries.FinishDeliveryParams{ID: run.ID, Pending: left, Attempts: note.Attempts, DeliverAt: next}); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return last
}

// notePath is where a reminder's notice leads: a Pilot reminder's chat, else the reminders page.
func notePath(kind string, chat pgtype.UUID) string {
	if kind == Pilot && chat.Valid {
		return "/pilot?chat=" + uuid.UUID(chat.Bytes).String()
	}
	return "/reminders"
}
