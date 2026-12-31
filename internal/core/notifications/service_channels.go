package notifications

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"kam/internal/core/app"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/provider"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/notifications/queries"
	"kam/internal/platform/email"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Channels are the registered channels: core's own, in notifications/channels, and the providers'.
func (s Service) Channels() []extension.Kinded[notification.Channel] {
	return notification.Channels.All()
}

// ChannelInfo is a channel as people and Root see it.
type ChannelInfo struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// AlwaysOn: the inbox, which keeps every notice and has no switch.
	AlwaysOn     bool `json:"alwaysOn"`
	Ready        bool `json:"ready" doc:"Whether it is set up in this kam."`
	Enabled      bool `json:"enabled" doc:"Whether Root turned it on."`
	NeedsAccount bool `json:"needsAccount"`
	Notes        bool `json:"notes" doc:"Whether it can send reminders."`
	// LeastMinutes is the shortest bundle a rule may ask for; 0 lets a rule send right away.
	LeastMinutes int      `json:"leastMinutes"`
	Bundle       string   `json:"bundle" doc:"What goes out together when sent right away: each item apart, or all."`
	Digests      []string `json:"digests"`
}

// ChannelList is every registered channel that is shown, the inbox first.
func (s Service) ChannelList(ctx context.Context) ([]ChannelInfo, error) {
	rows, err := s.Queries.ChannelRows(ctx)
	if err != nil {
		return nil, err
	}
	enabled := map[string]bool{}
	for _, row := range rows {
		if !row.Hidden {
			enabled[row.Provider] = row.Enabled
		}
	}
	list := []ChannelInfo{}
	for _, one := range s.Channels() {
		on, shown := enabled[one.Kind]
		if !shown {
			continue
		}
		ready, err := s.Ready(ctx, one.Kind, one.Impl)
		if err != nil {
			return nil, err
		}
		t := one.Impl.Timing
		list = append(list, ChannelInfo{Key: one.Kind, Name: one.Impl.Name, AlwaysOn: one.Impl.StoresNotices, Ready: ready, Enabled: on,
			NeedsAccount: one.Impl.NeedsAccount, Notes: one.Impl.SendNote != nil, LeastMinutes: t.LeastMinutes, Bundle: t.Bundle, Digests: orEmpty(t.Digests)})
	}
	slices.SortStableFunc(list, func(a, b ChannelInfo) int {
		if a.AlwaysOn != b.AlwaysOn && a.AlwaysOn {
			return -1
		}
		if a.AlwaysOn != b.AlwaysOn {
			return 1
		}
		return 0
	})
	return list, nil
}

// ChannelPlug is what this kam hands the channel of kind, with notification.Core.
func (s Service) ChannelPlug(kind string) *provider.Plug {
	return s.PlugOn(notification.Channels.Name, kind, s.Core(kind))
}

// Ready says whether the channel is set up in this kam.
func (s Service) Ready(ctx context.Context, kind string, channel notification.Channel) (bool, error) {
	if channel.Ready == nil {
		return true, nil
	}
	return channel.Ready(s.ChannelPlug(kind))(ctx)
}

// ChannelReady says whether the channel of kind is set up in this kam.
func (s Service) ChannelReady(ctx context.Context, kind string) (bool, error) {
	channel, ok := notification.Lookup(kind)
	if !ok {
		return false, nil
	}
	return s.Ready(ctx, kind, channel)
}

// Reach says why the channel of kind can't reach the person now, in words for them, or "" when it can: core's own
// reasons first, then the channel's. What only an admin can change is just not available; what the person can do
// about it themselves, they are told.
func (s Service) Reach(ctx context.Context, kind string, person uuid.UUID) (string, error) {
	channel, ok := notification.Lookup(kind)
	if !ok {
		return unknown(kind), nil
	}
	row, err := s.Queries.ChannelFor(ctx, queries.ChannelForParams{Person: person, Provider: kind})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && row.Hidden {
		return unknown(kind), nil
	}
	if err != nil {
		return "", err
	}
	ready := false
	if row.Enabled {
		if ready, err = s.Ready(ctx, kind, channel); err != nil {
			return "", err
		}
	}
	if !ready {
		return channel.Name + " is currently not available.", nil
	}
	if row.NeedsAccount && !row.HasAccount {
		return "Your " + channel.Name + " account isn't linked. Link it in your notification settings.", nil
	}
	if channel.Reaches == nil {
		return "", nil
	}
	return channel.Reaches(s.ChannelPlug(kind))(ctx, person)
}

// unknown is the refusal of a channel that isn't there, in the person's word for it.
func unknown(word string) string { return "Reminders can't be sent by " + word + "." }

// SendNote sends a person's own note through a channel that can.
func (s Service) SendNote(ctx context.Context, kind string, person uuid.UUID, note notification.Note) notification.Outcome {
	channel, ok := notification.Lookup(kind)
	if !ok || channel.SendNote == nil {
		return notification.Failed(nil)
	}
	ready, err := s.Ready(ctx, kind, channel)
	if err != nil {
		return notification.Later(0, err)
	}
	if !ready {
		return notification.Failed(nil)
	}
	return channel.SendNote(s.ChannelPlug(kind))(ctx, person, note)
}

// Core is what notification.Core answers the channel of kind.
func (s Service) Core(kind string) any { return channelCore{s, kind} }

type channelCore struct {
	s    Service
	kind string
}

func (c channelCore) EmailReady(ctx context.Context) (bool, error) {
	return c.s.EmailOn(ctx, app.Notifications), nil
}

func (c channelCore) Address(ctx context.Context, person uuid.UUID) (string, error) {
	to, err := c.s.Queries.PersonEmail(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return to, err
}

func (c channelCore) SendLetter(ctx context.Context, to string, letter email.Letter) error {
	return c.s.SendLetterOf(ctx, app.Notifications, to, letter)
}

func (c channelCore) Brand(ctx context.Context) string { return c.s.Brand(ctx) }

func (c channelCore) PushReady(ctx context.Context) (bool, error) {
	key, err := c.s.Queries.SealedPushKey(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return len(key) > 0, err
}

func (c channelCore) HasBrowser(ctx context.Context, person uuid.UUID) (bool, error) {
	devices, err := c.s.Queries.PushDevices(ctx, queries.PushDevicesParams{PersonID: person})
	return len(devices) > 0, err
}

func (c channelCore) DuePush(ctx context.Context) ([]uuid.UUID, error) {
	due, err := c.s.Queries.DuePush(ctx)
	people := make([]uuid.UUID, len(due))
	for i, one := range due {
		people[i] = one.PersonID
	}
	return people, err
}

func (c channelCore) Push(ctx context.Context, person uuid.UUID, message func([]notification.Notice) []byte) error {
	return c.s.PushTo(ctx, c.s.PushClient(), person, message)
}

func (c channelCore) PushNote(ctx context.Context, person uuid.UUID, body []byte) (bool, error) {
	return c.s.PushNote(ctx, c.s.PushClient(), person, body)
}

func (c channelCore) Notices(ctx context.Context, person uuid.UUID, activities []int64) ([]notification.Notice, error) {
	return c.s.notices(ctx, "", person, activities)
}

func (c channelCore) SetAccount(ctx context.Context, tx pgx.Tx, person uuid.UUID, reachable bool) error {
	q := c.s.Queries.WithTx(tx)
	if reachable {
		return q.AddChannelAccount(ctx, queries.AddChannelAccountParams{PersonID: person, Provider: c.kind})
	}
	return q.DeleteChannelAccount(ctx, queries.DeleteChannelAccountParams{PersonID: person, Provider: c.kind})
}

func (c channelCore) RemoveAllAccounts(ctx context.Context, tx pgx.Tx) error {
	return c.s.Queries.WithTx(tx).DeleteChannelAccounts(ctx, c.kind)
}

// notices are the changes as the person may read them now. With a channel, only those still waiting for it and unseen.
func (s Service) notices(ctx context.Context, channel string, person uuid.UUID, activities []int64) ([]notification.Notice, error) {
	rows, err := s.Queries.ChannelNotices(ctx, queries.ChannelNoticesParams{Provider: channel, PersonID: person, ActivityIds: activities})
	if err != nil {
		return nil, err
	}
	return inRuns(rows, person), nil
}

// inRuns tells a run of changes of one field as its last change, with the priority its first one started from, in the
// order the changes were made.
func inRuns(rows []queries.ChannelNoticesRow, person uuid.UUID) []notification.Notice {
	slices.SortFunc(rows, func(a, b queries.ChannelNoticesRow) int { return cmp.Compare(a.ActivityID, b.ActivityID) })
	changes := make([]decide.Change, len(rows))
	for i, row := range rows {
		changes[i] = decide.Change{ID: row.ActivityID, Item: row.ItemID, Field: row.ActivityField, Old: row.ActivityOld, New: row.ActivityNew}
		if row.Mentioned {
			changes[i].Mentions = []uuid.UUID{person}
		}
	}
	starts := decide.Runs(changes, person)
	last := map[int]int{}
	for i, start := range starts {
		last[start] = i
	}
	var notices []notification.Notice
	for i, row := range rows {
		if last[starts[i]] != i {
			continue
		}
		notices = append(notices, notification.Notice{ActivityID: row.ActivityID, ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title,
			State: row.State, StateGroup: row.StateGroup, StateIcon: row.StateIcon, Priority: row.Priority, Labels: row.Labels, Assignee: row.Assignee, DueDate: row.DueDate,
			Module: row.Module, Cycle: row.Cycle, Field: row.Field, ActorName: row.ActorName, At: row.At, ChangedState: row.ChangedState, ChangedIcon: row.ChangedIcon,
			PriorPriority: rows[starts[i]].PriorPriority, NextPriority: row.NextPriority, Comment: row.Comment, Reaction: row.Reaction, Mentioned: row.Mentioned, CanEdit: row.CanEdit})
	}
	slices.SortStableFunc(notices, func(a, b notification.Notice) int { return a.At.Time.Compare(b.At.Time) })
	return notices
}

// batchesPerRound keeps one round of a busy channel from holding up the others.
const batchesPerRound = 100

// SendChannel sends what is due in one channel while it is set up, batch by batch, and returns the last error. It
// notes whether the channel is set up, so that nothing waits for one that is not.
func (s Service) SendChannel(ctx context.Context, kind string, channel notification.Channel) error {
	if channel.Send == nil {
		return nil
	}
	ready, err := s.Ready(ctx, kind, channel)
	if err != nil {
		return err
	}
	if err := s.Queries.SetChannelReady(ctx, queries.SetChannelReadyParams{Provider: kind, Ready: ready}); err != nil || !ready {
		return err
	}
	send := channel.Send(s.ChannelPlug(kind))
	var last error
	for range batchesPerRound {
		more, err := s.sendBatch(ctx, kind, channel.Timing, send)
		if err != nil {
			last = err
		}
		if !more || ctx.Err() != nil {
			break
		}
	}
	return last
}

// sendBatch leases one batch, hands the channel what the person may still read, and keeps what it says of it. It says
// whether to go on with the next.
func (s Service) sendBatch(ctx context.Context, kind string, timing notification.Timing, send func(context.Context, notification.Batch) notification.Outcome) (bool, error) {
	leased, err := s.Queries.LeaseChannel(ctx, queries.LeaseChannelParams{Provider: kind, Expire: int32(timing.Expire / time.Second), PerItem: timing.Bundle == notification.Item})
	if err != nil || len(leased) == 0 {
		return false, err
	}
	batch := notification.Batch{Person: leased[0].PersonID, Bundled: leased[0].Bundled != nil && *leased[0].Bundled}
	if leased[0].Schedule != notification.EveryMinute {
		batch.Digest = leased[0].Schedule
	}
	ids := make([]int64, len(leased))
	for i, row := range leased {
		ids[i] = row.ActivityID
		batch.Attempts = max(batch.Attempts, row.Attempts)
		if row.Schedule != batch.Digest {
			batch.Digest = ""
		}
	}
	// Access and the seen check are now, not when the change was made. On an error the lease has set the next attempt.
	if batch.Notices, err = s.notices(ctx, kind, batch.Person, ids); err != nil {
		return true, err
	}
	outcome := notification.Sent()
	if len(batch.Notices) > 0 {
		outcome = send(ctx, batch)
	}
	later := queries.ChannelLaterParams{Provider: kind, PersonID: batch.Person, ActivityIds: ids, AfterSeconds: int32(outcome.After / time.Second), Counted: outcome.Err != nil}
	switch {
	case outcome.IsLater() && outcome.Err == nil:
		return false, s.Queries.ChannelLater(ctx, later)
	case outcome.IsLater() && outcome.After > 0:
		return true, errors.Join(outcome.Err, s.Queries.ChannelLater(ctx, later))
	case outcome.IsLater():
		return true, outcome.Err
	}
	return true, errors.Join(outcome.Err, s.Queries.FinishChannel(ctx, queries.FinishChannelParams{Provider: kind, PersonID: batch.Person, ActivityIds: ids}))
}

// Deliver runs the round of a channel that claims what is due itself, while it is set up.
func (s Service) Deliver(ctx context.Context, kind string, channel notification.Channel) error {
	if channel.Deliver == nil {
		return nil
	}
	if ready, err := s.Ready(ctx, kind, channel); err != nil || !ready {
		return err
	}
	return channel.Deliver(s.ChannelPlug(kind))(ctx)
}

// ExpireChannels drops what waited too long in each channel that expires its notices.
func (s Service) ExpireChannels(ctx context.Context) error {
	for _, channel := range s.Channels() {
		if expire := channel.Impl.Timing.Expire; expire > 0 {
			if err := s.Queries.ExpireChannel(ctx, queries.ExpireChannelParams{Provider: channel.Kind, Expire: int32(expire / time.Second)}); err != nil {
				return err
			}
		}
	}
	return nil
}

// SyncChannels copies what each registered channel declares to its row, at start-up, for the database to read. A
// channel whose provider is no longer registered is hidden and keeps what people set, so one that comes back goes on
// as it was. Only a new channel gets its default rules.
func (s Service) SyncChannels(ctx context.Context) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	rows, err := q.ChannelRows(ctx)
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, row := range rows {
		known[row.Provider] = true
	}
	var registered []string
	for _, one := range s.Channels() {
		kind, channel := one.Kind, one.Impl
		registered = append(registered, kind)
		t := channel.Timing
		if err := q.SaveChannel(ctx, queries.SaveChannelParams{Provider: kind, Keeps: channel.StoresNotices, NeedsAccount: channel.NeedsAccount,
			LeastMinutes: int32(t.LeastMinutes), GatherSeconds: int32(t.Gather / time.Second), Bundle: t.Bundle, Digests: orEmpty(t.Digests)}); err != nil {
			return err
		}
		if !known[kind] {
			if err := addDefaults(ctx, q, kind, channel); err != nil {
				return err
			}
		}
	}
	if err := q.HideChannels(ctx, registered); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func addDefaults(ctx context.Context, q *queries.Queries, kind string, channel notification.Channel) error {
	place, err := q.AddDefaultPlace(ctx, queries.AddDefaultPlaceParams{Provider: kind, Reminders: channel.DefaultReminders})
	for i, r := range channel.Defaults {
		if err != nil {
			break
		}
		err = q.AddNotificationRule(ctx, queries.AddNotificationRuleParams{PlaceID: place, Position: int32(i), Schedule: notification.EveryMinute, Minutes: new(int32(r.Minutes)),
			Events: r.Events, Priorities: orEmpty(r.Priorities), Relations: orEmpty(r.Relations), Projects: []uuid.UUID{}, Scope: "all", Enabled: true})
	}
	return err
}
