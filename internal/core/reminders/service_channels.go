package reminders

import (
	"context"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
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
	found, err := q.UsableChannels(ctx, queries.UsableChannelsParams{Person: person, Kinds: kinds, Defaults: len(chosen) == 0})
	if err != nil {
		return nil, err
	}
	return s.ready(ctx, found)
}

// deliverTo are the channels a run goes to: those the person can get reminders in now, and those that post it in a
// place for everyone there, which take it instead of the person's own message there.
func (s Service) deliverTo(ctx context.Context, q *queries.Queries, person uuid.UUID, chosen []string, places []byte) ([]string, error) {
	usable, err := s.Usable(ctx, q, person, chosen)
	if err != nil {
		return nil, err
	}
	posted := placesOf(places)
	var more []string
	for _, kind := range noteKinds() {
		if _, ok := posted[kind]; ok && !slices.Contains(usable, kind) {
			more = append(more, kind)
		}
	}
	more, err = s.ready(ctx, more)
	return append(usable, more...), err
}

// ready keeps the channels that are set up in this kam.
func (s Service) ready(ctx context.Context, kinds []string) ([]string, error) {
	out := []string{}
	for _, kind := range kinds {
		ok, err := s.Ready(ctx, kind)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, kind)
		}
	}
	return out, nil
}

// Channel is a channel besides the inbox that the person can send reminders to.
type Channel struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// Default: reminders that name no channels go there.
	Default bool `json:"byDefault" doc:"Whether reminders that name no channels go here."`
}

// Channels are the channels besides the inbox that the person can send reminders to now.
func (s Service) Channels(ctx context.Context, person uuid.UUID) ([]Channel, error) {
	found, err := s.Queries.UsableChannels(ctx, queries.UsableChannelsParams{Person: person, Kinds: noteKinds()})
	if err != nil {
		return nil, err
	}
	all, err := s.ready(ctx, found)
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
		left, lost, wait := []string{}, []string{}, time.Duration(0)
		for _, kind := range run.Pending {
			out := s.Send(ctx, kind, run.PersonID, note)
			if out.Err != nil {
				last = out.Err
			}
			switch {
			case out.IsSent():
			case out.IsLater() && note.Attempts < keptTries:
				left = append(left, kind)
				wait = max(wait, retryAfter(run.Attempts, out.After))
			default:
				lost = append(lost, kind)
			}
		}
		next := pgtype.Timestamptz{}
		if len(left) > 0 {
			next = pgtype.Timestamptz{Time: time.Now().Add(wait), Valid: true}
		}
		reason := run.Reason
		if run.Status == "sent" {
			reason = notDelivered(reason, lost)
		}
		err := q.FinishDelivery(ctx, queries.FinishDeliveryParams{ID: run.ID, Pending: left, Attempts: note.Attempts, RetryAt: next, Reason: reason})
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return last
}

// notDelivered adds the channels that gave up on a sent run to its reason, which its history shows, such as
// "Slack: not delivered".
func notDelivered(reason string, lost []string) string {
	if len(lost) == 0 {
		return reason
	}
	names := make([]string, len(lost))
	for i, kind := range lost {
		names[i] = kind
		if channel, ok := notify.Lookup(kind); ok && channel.Name != "" {
			names[i] = channel.Name
		}
	}
	line := strings.Join(names, ", ") + ": not delivered"
	if reason == "" {
		return line
	}
	return reason + "; " + line
}

// notePath is where a reminder's notice leads: a Pilot reminder's chat, else the reminders page.
func notePath(kind string, chat pgtype.UUID) string {
	if kind == Pilot && chat.Valid {
		return "/pilot?chat=" + uuid.UUID(chat.Bytes).String()
	}
	return "/reminders"
}
