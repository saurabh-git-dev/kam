package discussions

import (
	"context"
	"errors"
	"slices"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	shared "kam/internal/core/app/queries"
	"kam/internal/core/discussions/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Settings are what someone who manages discussions sets on a channel.
type Settings struct {
	Sync string
	// KeepDays is nil to keep messages always.
	KeepDays   *int32
	ImportDays int32
	// KeepFiles is nil to leave it as it is, which is on for a new channel.
	KeepFiles *bool
}

var (
	keepDayChoices   = []int32{30, 90, 180, 365}
	importDayChoices = []int32{0, 30, 90, 180, 365}
)

// Check says what is wrong with the settings, as a field and why, or two empty strings.
func (settings Settings) Check() (field, detail string) {
	switch {
	case !slices.Contains([]string{SyncOff, SyncThread, SyncChannel}, settings.Sync):
		return "sync", "Choose off, thread or channel."
	case settings.KeepDays != nil && !slices.Contains(keepDayChoices, *settings.KeepDays):
		return "keepDays", "Choose 30, 90, 180 or 365 days, or leave it out to keep messages always."
	case !slices.Contains(importDayChoices, settings.ImportDays):
		return "importDays", "Choose 0, 30, 90, 180 or 365 days."
	}
	return "", ""
}

// Place is a channel the provider reaches that kam does not have yet, or has archived.
type Place struct {
	Source     string     `json:"source" doc:"The kind of its provider."`
	Key        string     `json:"key" doc:"The provider's own name for the channel."`
	Name       string     `json:"name"`
	Private    bool       `json:"private" doc:"Only its members see it in the chat service."`
	ArchivedID *uuid.UUID `json:"archivedId" nullable:"true" doc:"The archived channel that this one is: adding it, or turning its sync on, brings that one back with its messages."`
}

// Places are the channels that the providers can post in and the person can see there, without those kam has. An
// archived channel is among them when the workspace it was in is connected and reaches it again. A provider that is
// not connected, or that cannot list its channels, gives none.
func (s Service) Places(ctx context.Context, person uuid.UUID) ([]Place, error) {
	places := []Place{}
	for _, one := range discussion.Drivers.All() {
		driver, plug, ok := s.plugged(one.Kind)
		connected, err := s.isConnected(ctx, one.Kind)
		if err != nil {
			return nil, err
		}
		if !ok || !connected || driver.Places == nil {
			continue
		}
		reached, err := driver.Places(plug)(ctx, person)
		if err != nil {
			s.SaveIntegrationError(ctx, one.Kind, "Listing the channels to add", err)
			return nil, support.Refusal(driver.Name + " did not answer. Try again shortly.")
		}
		known, err := s.Queries.ListProviderChannelKeys(ctx, one.Kind)
		if err != nil {
			return nil, err
		}
		archived, err := s.Queries.ListArchivedProviderChannels(ctx, one.Kind)
		if err != nil {
			return nil, err
		}
		for _, channel := range reached {
			if slices.Contains(known, channel.Key) {
				continue
			}
			place := Place{Source: one.Kind, Key: channel.Key, Name: channel.Name, Private: channel.Private}
			// Those with a workspace come first, so the channel of this very workspace wins over one that never learned its own.
			for _, was := range archived {
				if was.Key == channel.Key && (was.Workspace == channel.Workspace || was.Workspace == "") {
					place.ArchivedID = &was.ID
					break
				}
			}
			places = append(places, place)
		}
	}
	return places, nil
}

// reach asks the provider for a channel as it is now, and refuses with words for the person when the provider is not
// connected or no longer reaches the channel.
func (s Service) reach(ctx context.Context, source, key, name string) (discussion.Channel, discussion.Driver, *provider.Plug, error) {
	driver, plug, ok := s.plugged(source)
	if !ok || driver.Channel == nil {
		return discussion.Channel{}, driver, plug, support.Refusal("The service of this channel is not part of this " + product.Name + ".")
	}
	if connected, err := s.isConnected(ctx, source); err != nil {
		return discussion.Channel{}, driver, plug, err
	} else if !connected {
		return discussion.Channel{}, driver, plug, support.Refusal(driver.Name + " is not connected. Connect it first.")
	}
	channel, err := driver.Channel(plug)(ctx, key)
	if err != nil {
		s.SaveIntegrationError(ctx, source, "Reading a channel", err)
		return discussion.Channel{}, driver, plug, support.Refusal(driver.Name + " did not answer. Try again shortly.")
	}
	if channel.Unreachable {
		if name == "" {
			name = "this channel"
		} else {
			name = "# " + name
		}
		return channel, driver, plug, support.Refusal(product.Name + "'s app is not in " + name + ". Invite it in " + driver.Name + ", then save again.")
	}
	return channel, driver, plug, nil
}

// AddChannel adds a channel that a provider reaches, with its settings, by someone who manages discussions. A
// channel that is here already takes the settings, and an archived one of the same workspace comes back.
func (s Service) AddChannel(ctx context.Context, actor uuid.UUID, source, key string, settings Settings) (uuid.UUID, error) {
	allowed, err := s.Shared().Can(ctx, shared.CanParams{PersonID: actor, Permission: "discussions.manage"})
	if err != nil {
		return uuid.Nil, err
	}
	if !allowed {
		return uuid.Nil, ErrNotFound
	}
	channel, driver, plug, err := s.reach(ctx, source, key, "")
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	archived := false
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		id, err = q.GetProviderChannel(ctx, queries.GetProviderChannelParams{Provider: source, Channel: key})
		if errors.Is(err, pgx.ErrNoRows) {
			id, err = q.GetArchivedChannel(ctx, queries.GetArchivedChannelParams{Provider: source, Workspace: channel.Workspace, Channel: key})
			archived = err == nil
		}
		if errors.Is(err, pgx.ErrNoRows) {
			id, err = q.AddChannel(ctx, queries.AddChannelParams{Provider: source, Workspace: channel.Workspace, Channel: key, Name: channel.Name, Actor: actor})
		}
		return err
	})
	if err != nil {
		return uuid.Nil, err
	}
	if settings.Sync != SyncOff {
		return id, s.SetSync(ctx, actor, id, settings)
	}
	// SetSync leaves an archived channel archived when nothing is to be stored; adding it brings it back all the same.
	if err := s.applySync(ctx, id, channel, settings, archived); err != nil {
		return uuid.Nil, err
	}
	s.refreshMembers(ctx, driver, plug, source, id, key)
	return id, nil
}

// SetSync changes what a channel stores, by someone who manages discussions. Stored messages stay whatever it
// becomes. Storing the whole channel needs the provider to reach it, and so does turning sync on for an archived
// channel, which brings it back while the same workspace is connected and the channel is still there.
func (s Service) SetSync(ctx context.Context, actor, id uuid.UUID, settings Settings) error {
	channel, err := s.Queries.GetManagedChannel(ctx, queries.GetManagedChannelParams{ChannelID: id, Actor: actor})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if channel.Archived && settings.Sync == SyncOff {
		return s.Queries.SetArchivedChannelSettings(ctx, queries.SetArchivedChannelSettingsParams{ChannelID: id, KeepDays: settings.KeepDays, KeepFiles: settings.KeepFiles})
	}
	whole := settings.Sync == SyncChannel && channel.Sync != SyncChannel
	if !whole && !channel.Archived {
		err := s.Queries.SetChannelSync(ctx, queries.SetChannelSyncParams{ChannelID: id, Sync: settings.Sync, KeepDays: settings.KeepDays, KeepFiles: settings.KeepFiles, ImportDays: settings.ImportDays})
		if name, unnamed := s.Queries.GetPersonName(ctx, actor); err == nil && unnamed == nil && channel.Sync == SyncChannel && settings.Sync != SyncChannel {
			s.endNotice(ctx, channel.Source, id, host.DiscussionPlace{Channel: channel.Key}, discussion.Notice{About: discussion.NoticeSync, On: true}, name)
		}
		return err
	}
	now, driver, plug, err := s.reach(ctx, channel.Source, channel.Key, channel.Name)
	if err != nil {
		return err
	}
	if channel.Archived && channel.Workspace != "" && now.Workspace != channel.Workspace {
		return support.Refusal("This channel is of another workspace than the one " + driver.Name + " is connected to now, so it stays archived.")
	}
	if err := s.applySync(ctx, id, now, settings, channel.Archived); err != nil {
		return err
	}
	s.refreshMembers(ctx, driver, plug, channel.Source, id, channel.Key)
	if whole && driver.Announce != nil {
		name, err := s.Queries.GetPersonName(ctx, actor)
		if err == nil {
			err = driver.Announce(plug)(ctx, host.DiscussionPlace{Channel: channel.Key}, discussion.Notice{About: discussion.NoticeSync, On: true, ActorName: name})
		}
		// The channel is synced whether or not the notice could be posted.
		s.SaveIntegrationError(ctx, channel.Source, "Posting the notice that a channel is synced", err)
	}
	return nil
}

// applySync saves the settings of a channel with what its provider says of it now, and brings an archived one back.
func (s Service) applySync(ctx context.Context, id uuid.UUID, now discussion.Channel, settings Settings, archived bool) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if archived {
			if err := q.DeleteWaitingPosts(ctx, id); err != nil {
				return err
			}
			if err := mergeTwin(ctx, q, id); err != nil {
				return err
			}
		}
		if err := q.SetChannelFacts(ctx, queries.SetChannelFactsParams{ChannelID: id, Name: now.Name, Workspace: now.Workspace}); err != nil {
			return err
		}
		err := q.SetChannelSync(ctx, queries.SetChannelSyncParams{ChannelID: id, Sync: settings.Sync, KeepDays: settings.KeepDays, KeepFiles: settings.KeepFiles, ImportDays: settings.ImportDays})
		if err == nil && archived {
			err = q.QueueChannelCards(ctx, id)
		}
		return err
	})
}

// refreshMembers reads the member list of a channel from its provider and stores it. A failure is noted in the
// integration's errors: the hourly upkeep reads the list again.
func (s Service) refreshMembers(ctx context.Context, driver discussion.Driver, plug *provider.Plug, source string, id uuid.UUID, key string) bool {
	if driver.Members == nil {
		return false
	}
	members, err := driver.Members(plug)(ctx, key)
	if err == nil {
		err = s.Tx(ctx, func(tx pgx.Tx) error { return setMembers(ctx, s.Queries.WithTx(tx), source, id, members) })
	}
	s.SaveIntegrationError(ctx, source, "Reading the members of a channel", err)
	return err == nil
}

// mergeTwin moves what hangs on the row that was made for the same channel while this one was archived, and
// removes that row, so that one row is left for the channel.
func mergeTwin(ctx context.Context, q *queries.Queries, channel uuid.UUID) error {
	twin, err := q.GetChannelTwin(ctx, channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := q.MoveChannelRows(ctx, queries.MoveChannelRowsParams{ChannelID: channel, TwinID: twin}); err != nil {
		return err
	}
	return q.DeleteChannel(ctx, twin)
}

// Archive makes a channel read-only, by someone who manages discussions: nothing more is read from its provider or
// posted there, and it keeps its messages for the same members. The items stay subscribed to it, and their updates go
// on when it comes back.
func (s Service) Archive(ctx context.Context, actor, id uuid.UUID) error {
	if _, err := s.Queries.GetManagedChannel(ctx, queries.GetManagedChannelParams{ChannelID: id, Actor: actor}); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return s.Queries.ArchiveChannel(ctx, id)
}
