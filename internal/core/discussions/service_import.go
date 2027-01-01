package discussions

import (
	"context"
	"errors"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// importLimit is how many messages a channel stores at most while its earlier messages are brought in.
const importLimit = 20000

// Import brings in one page of the earlier messages of one channel, or of one linked thread, that waits, and says
// whether there was one. With nothing waiting it reads the members of one channel whose provider was never asked.
// Several kam processes can run it together.
func (s Service) Import(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if worked, err := s.importChannel(ctx); worked || err != nil {
		return worked, err
	}
	if worked, err := s.importThread(ctx); worked || err != nil {
		return worked, err
	}
	return s.confirmMembers(ctx)
}

func (s Service) importChannel(ctx context.Context) (bool, error) {
	claimed, err := s.Queries.ClaimChannelImport(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	finish := func(q *queries.Queries, cursor string, wait time.Duration) error {
		return q.FinishChannelImport(ctx, queries.FinishChannelImportParams{ChannelID: claimed.ID, Cursor: cursor, WaitSeconds: wait.Seconds()})
	}
	if claimed.Sync != SyncChannel || claimed.ImportDays == 0 {
		return true, finish(s.Queries, "", 0)
	}
	since := time.Now().AddDate(0, 0, -int(claimed.ImportDays))
	page, ok, err := s.history(ctx, claimed.Source, host.DiscussionPlace{Channel: claimed.Key}, since, claimed.Cursor)
	if err != nil || !ok {
		return true, err
	}
	return true, s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := s.saveMessages(ctx, tx, claimed.Source, claimed.ID, page.Messages, true); err != nil {
			return err
		}
		stored, err := q.CountChannelMessages(ctx, claimed.ID)
		if err != nil {
			return err
		}
		if stored >= importLimit {
			page.Cursor = ""
		}
		return finish(q, page.Cursor, page.Wait)
	})
}

// importThread brings a linked thread in whole, however old it is, unless its channel keeps nothing.
func (s Service) importThread(ctx context.Context) (bool, error) {
	claimed, err := s.Queries.ClaimThreadImport(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	finish := func(q *queries.Queries, cursor string, wait time.Duration) error {
		return q.FinishThreadImport(ctx, queries.FinishThreadImportParams{LinkID: claimed.ID, Cursor: cursor, WaitSeconds: wait.Seconds()})
	}
	if claimed.Sync == SyncOff || claimed.ThreadKey == "" {
		return true, finish(s.Queries, "", 0)
	}
	page, ok, err := s.history(ctx, claimed.Source, host.DiscussionPlace{Channel: claimed.Key, Thread: claimed.ThreadKey}, time.Time{}, claimed.Cursor)
	if err != nil || !ok {
		return true, err
	}
	return true, s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := s.saveMessages(ctx, tx, claimed.Source, claimed.ChannelID, page.Messages, true); err != nil {
			return err
		}
		return finish(q, page.Cursor, page.Wait)
	})
}

// history asks the provider for a page, outside any transaction. Without a provider that is connected and reads
// history it gives ok false, and the claim is taken up again later.
func (s Service) history(ctx context.Context, source string, place host.DiscussionPlace, since time.Time, cursor string) (page discussion.Page, ok bool, err error) {
	driver, plug, found := s.plugged(source)
	if !found || driver.History == nil {
		return page, false, nil
	}
	if connected, err := s.isConnected(ctx, source); err != nil || !connected {
		return page, false, err
	}
	page, err = driver.History(plug)(ctx, place, since, cursor)
	if err != nil {
		s.SaveIntegrationError(ctx, source, "Bringing in earlier messages", err)
		return page, false, err
	}
	// A page that only asks to wait keeps the cursor it was asked with.
	if page.Wait > 0 && page.Cursor == "" && len(page.Messages) == 0 {
		page.Cursor = cursor
	}
	return page, true, nil
}

// confirmMembers reads the members of one channel whose provider was never asked for them.
func (s Service) confirmMembers(ctx context.Context) (bool, error) {
	connected, err := s.connected(ctx)
	if err != nil || len(connected) == 0 {
		return false, err
	}
	channel, err := s.Queries.GetUnconfirmedChannel(ctx, connected)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Asked once here: a channel whose members the provider cannot tell waits for the hourly look.
	return true, s.refresh(ctx, channel.Source, channel.ID, channel.Key, true)
}

// refresh takes what the provider says of a channel now: its name, its workspace, whether it still reaches it, and
// its members. With mark, a channel whose members it cannot tell counts as one it does not reach.
func (s Service) refresh(ctx context.Context, source string, id uuid.UUID, key string, mark bool) error {
	driver, plug, ok := s.plugged(source)
	if !ok {
		return nil
	}
	facts := queries.SetChannelFactsParams{ChannelID: id}
	if driver.Channel != nil {
		now, err := driver.Channel(plug)(ctx, key)
		if err != nil {
			s.SaveIntegrationError(ctx, source, "Reading a channel", err)
			return err
		}
		facts.Name, facts.Workspace, facts.Unreachable = now.Name, now.Workspace, now.Unreachable
	}
	if !s.refreshMembers(ctx, driver, plug, source, id, key) && mark {
		facts.Unreachable = true
	}
	return s.Queries.SetChannelFacts(ctx, facts)
}
