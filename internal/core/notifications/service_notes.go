package notifications

import (
	"context"
	"errors"
	"log"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/notifications/queries"

	"github.com/google/uuid"
)

// DB is what a kind of notice reads and writes with, in the transaction it is handed.
type DB = queries.DBTX

// NoteKind is a kind of inbox entry, besides item changes, that the notification service sends as a note of its own:
// one message per entry and channel, at the time its area queued it for (SendEntry), never held by quiet hours,
// bundled or gathered. Its area decides which channels and when; the service sends, tries again and gives up.
type NoteKind interface {
	// Name is the kind's name in inbox_entries.kind.
	Name() string
	// Note is what the channel sends of the person's entry; false when nothing is to go out any more.
	Note(ctx context.Context, db DB, person uuid.UUID, entry int64, channel string) (notification.Note, bool, error)
	// Report keeps how the channel went with the entry, in the transaction that ends its delivery.
	Report(ctx context.Context, db DB, person uuid.UUID, entry int64, channel string, how Reported) error
}

// Reported is how a channel went with a note: what it said of how it sent it, or that it was not delivered.
type Reported struct {
	Note string
	Lost bool
}

// GiveUpAfter is the try after which a note that still waits is given up. The channels give up sooner on their own.
const GiveUpAfter = 6

// notesPerLease is how many notes of a channel are leased at once.
const notesPerLease = 20

// SendNotes sends the notes due in one channel that sends notes, lease by lease. A channel that is not set up sends
// none: each is given up and reported as not delivered, as one that can't reach the person is.
func (s Service) SendNotes(ctx context.Context, kind string, channel notification.Channel) error {
	if channel.SendNote == nil {
		return nil
	}
	ready, err := s.Ready(ctx, kind, channel)
	if err != nil {
		return err
	}
	send := func(context.Context, uuid.UUID, notification.Note) notification.Outcome {
		return notification.Failed(nil)
	}
	if ready {
		send = channel.SendNote(s.ChannelPlug(kind))
	}
	var last error
	for range batchesPerRound {
		leased, err := s.Queries.LeaseNotes(ctx, queries.LeaseNotesParams{Provider: kind, Max: notesPerLease})
		if err != nil {
			return err
		}
		for _, row := range leased {
			if err := s.sendNote(ctx, kind, row, send); err != nil {
				last = err
			}
		}
		if len(leased) < notesPerLease || ctx.Err() != nil {
			break
		}
	}
	return last
}

// sendNote sends one leased note and keeps what the channel says of it. On an error the lease has set the next try.
func (s Service) sendNote(ctx context.Context, channel string, row queries.LeaseNotesRow,
	send func(context.Context, uuid.UUID, notification.Note) notification.Outcome) error {
	kind, ok := s.noteKinds[row.Kind]
	if !ok {
		log.Printf("No kind %q sends notes: its delivery waits", row.Kind)
		return nil
	}
	note, ok, err := kind.Note(ctx, s.DB, row.PersonID, row.EntryID, channel)
	if err != nil {
		return err
	}
	if !ok {
		return s.Queries.FinishNote(ctx, queries.FinishNoteParams{Entry: row.EntryID, Provider: channel})
	}
	note.Attempts = row.Attempts
	outcome := send(ctx, row.PersonID, note)
	if outcome.IsLater() && (outcome.Err == nil || row.Attempts < GiveUpAfter) {
		later := queries.NoteLaterParams{Entry: row.EntryID, Provider: channel, AfterSeconds: int32(outcome.After / time.Second), Counted: outcome.Err != nil}
		if outcome.Err != nil && outcome.After == 0 {
			return outcome.Err
		}
		return errors.Join(outcome.Err, s.Queries.NoteLater(ctx, later))
	}
	how := Reported{Note: outcome.Note, Lost: !outcome.IsSent()}
	return errors.Join(outcome.Err, s.finishNote(ctx, kind, row, channel, how))
}

// finishNote ends the delivery and reports how it went, in one transaction.
func (s Service) finishNote(ctx context.Context, kind NoteKind, row queries.LeaseNotesRow, channel string, how Reported) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := s.Queries.WithTx(tx).FinishNote(ctx, queries.FinishNoteParams{Entry: row.EntryID, Provider: channel}); err != nil {
		return err
	}
	if how.Note != "" || how.Lost {
		if err := kind.Report(ctx, tx, row.PersonID, row.EntryID, channel, how); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
