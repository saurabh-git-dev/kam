package reminders

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// noteKinds are the channels that can send a note. The inbox is not one: it always shows every run.
func noteKinds() []string {
	kinds := []string{}
	for _, one := range notification.Channels.All() {
		if one.Impl.Has(notification.Notes) && !one.Impl.StoresNotices {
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
// place, which take it instead of the person's own message there. A reminder with a place and no channels of its own
// goes only to its place: the person asked for it there, not also to their defaults.
func (s Service) deliverTo(ctx context.Context, q *queries.Queries, person uuid.UUID, chosen []string, places []byte) ([]string, error) {
	posted := placesOf(places)
	usable := []string{}
	if len(chosen) > 0 || len(posted) == 0 {
		var err error
		if usable, err = s.Usable(ctx, q, person, chosen); err != nil {
			return nil, err
		}
	}
	var more []string
	for _, kind := range noteKinds() {
		if _, ok := posted[kind]; ok && !slices.Contains(usable, kind) {
			more = append(more, kind)
		}
	}
	more, err := s.ready(ctx, more)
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
	// Can are what it can do with a reminder, as the channel declares it.
	Can []string `json:"can" enum:"notes,place,thread,mention,only_me,only_me_kept,actions,update,rich_text" doc:"What it can do with a reminder, such as only_me: show it where it was asked to you alone."`
	// Why says why it can't reach the person now, with what to do about it; empty when it can.
	Why string `json:"why" doc:"Why it can't reach you now, and what to do about it. Empty when it can."`
	// Available: it is switched on and set up, so it works for whoever it reaches. Pilot reads it, with Words, the
	// channel's other names.
	Available bool     `json:"-"`
	Words     []string `json:"-"`
}

// Channels are the channels besides the inbox that send reminders, each with why it can't reach the person now.
func (s Service) Channels(ctx context.Context, person uuid.UUID) ([]Channel, error) {
	rows, err := s.Queries.ShownChannels(ctx, noteKinds())
	if err != nil {
		return nil, err
	}
	shown := make([]string, len(rows))
	for i, row := range rows {
		shown[i] = row.Provider
	}
	found, err := s.Queries.UsableChannels(ctx, queries.UsableChannelsParams{Person: person, Kinds: shown})
	if err != nil {
		return nil, err
	}
	usable, err := s.ready(ctx, found)
	if err != nil {
		return nil, err
	}
	defaults, err := s.Usable(ctx, s.Queries, person, nil)
	if err != nil {
		return nil, err
	}
	list := make([]Channel, len(rows))
	for i, row := range rows {
		kind := row.Provider
		channel, _ := notification.Lookup(kind)
		why, err := s.reach(ctx, kind, person)
		if err != nil {
			return nil, err
		}
		if why == "" && !slices.Contains(usable, kind) {
			why = "You can't get reminders in " + channel.Name + " now."
		}
		ready, err := s.Ready(ctx, kind)
		if err != nil {
			return nil, err
		}
		list[i] = Channel{Key: kind, Name: channel.Name, Default: why == "" && slices.Contains(defaults, kind), Can: capabilityNames(channel), Why: why,
			Available: row.Enabled && ready, Words: channel.Words}
	}
	return list, nil
}

// reach says why the channel can't reach the person now, or "" when it can.
func (s Service) reach(ctx context.Context, kind string, person uuid.UUID) (string, error) {
	if s.Reach == nil {
		return "", nil
	}
	return s.Reach(ctx, kind, person)
}

// cantReach refuses a channel the person can't get reminders in, saying why and what they can choose instead: the
// other channels that reach them now, those chosen with it among them.
func (s Service) cantReach(ctx context.Context, person uuid.UUID, kind string) error {
	all, err := s.Channels(ctx, person)
	if err != nil {
		return err
	}
	why := "Reminders can't be sent by " + kind + "."
	instead, names := []string{}, []string{}
	for _, one := range all {
		switch {
		case one.Key == kind:
			why = cmp.Or(one.Why, "You can't get reminders in "+one.Name+" now.")
		case one.Why == "":
			instead, names = append(instead, one.Key), append(names, one.Name)
		}
	}
	detail := why + " Nothing was saved."
	switch len(names) {
	case 0:
		detail += " It can still go to the inbox alone."
	default:
		detail += " It can go to " + strings.Join(names, " or ") + " instead, or to the inbox alone."
	}
	return Refusal{Field: "channels", Detail: detail, Instead: instead}
}

func capabilityNames(channel notification.Channel) []string {
	names := []string{}
	for _, one := range channel.Can {
		names = append(names, string(one))
	}
	return names
}

// noteLife is the longest a run's buttons work. A reminder that runs again sooner ends them at its next run.
const noteLife = 7 * 24 * time.Hour

func noteUntil(next pgtype.Timestamptz, now time.Time) time.Time {
	if next.Valid && next.Time.After(now) && next.Time.Before(now.Add(noteLife)) {
		return next.Time
	}
	return now.Add(noteLife)
}

// notePath is where a reminder's notice leads: a Pilot reminder's chat, else the reminders page.
func notePath(kind string, chat pgtype.UUID) string {
	if kind == Pilot && chat.Valid {
		return "/pilot/chats/" + uuid.UUID(chat.Bytes).String()
	}
	return "/reminders"
}
