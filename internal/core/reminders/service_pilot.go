package reminders

import (
	"context"
	"errors"
	"log"
	"time"

	"kam/internal/core/notifications"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// PilotTurn is one run of a Pilot reminder, as Pilot answers it for the owner.
type PilotTurn struct {
	Person uuid.UUID
	Name   string
	// Chat is the reminder's chat, or uuid.Nil before its first run.
	Chat          uuid.UUID
	Title, Prompt string
	// Projects is the reminder's scope; empty is every project the owner may read.
	Projects []uuid.UUID
	LastRun  *time.Time
}

// PilotAnswer is what a run left: the chat, Pilot's answer and the billed request, and a short summary for the notice.
type PilotAnswer struct {
	Chat    uuid.UUID
	Message *int64
	Request *int64
	// Notice is the answer as the run's notice shows it.
	Notice string
}

// Skipped is a run Pilot did not answer though nothing went wrong in kam: AI is off, the allowance is used up, the key
// failed. No model was called, or it refused at once.
type Skipped struct{ Reason string }

func (s Skipped) Error() string { return s.Reason }

// pausedAfter is how many skipped or failed runs in a row pause a reminder.
const pausedAfter = 3

// pilotRun is a claimed run of a Pilot reminder, answered after its claim is committed.
type pilotRun struct {
	run int64
	row queries.ClaimDueRow
}

// runPilot answers a claimed Pilot run and records how it went. The notice is Pilot's summary, or a fixed one that
// says why there is none.
func (s Service) runPilot(ctx context.Context, p pilotRun) error {
	r := p.row
	turn := PilotTurn{Person: r.PersonID, Name: r.OwnerName, Title: r.Title, Prompt: r.Body, Projects: r.Projects}
	if r.SessionID.Valid {
		turn.Chat = r.SessionID.Bytes
	}
	if r.LastAt.Valid {
		turn.LastRun = &r.LastAt.Time
	}
	answer, err := s.Pilot(ctx, turn)
	status, reason, body := "sent", "", answer.Notice
	var skipped Skipped
	switch {
	case errors.As(err, &skipped):
		status, reason = "skipped", skipped.Reason
	case err != nil:
		status, reason = "failed", err.Error()
		log.Printf("A Pilot reminder failed: %v", err)
	}
	chat := pgtype.UUID{Bytes: answer.Chat, Valid: answer.Chat != uuid.Nil}
	paused, err := s.Queries.AfterPilotRun(ctx, queries.AfterPilotRunParams{ID: r.ID, Chat: chat, Failed: status != "sent", PausedAfter: pausedAfter})
	if err != nil {
		return err
	}
	if status != "sent" {
		body = "Pilot did not run this reminder: " + reason
		if paused {
			body += "\n\nIt did not run 3 times in a row, so it is paused. Turn it on again on the Reminders page."
		}
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	channels, err := s.deliverTo(ctx, q, r.PersonID, r.Channels, r.Places)
	if err != nil {
		return err
	}
	entries, err := q.FinishRun(ctx, queries.FinishRunParams{ID: p.run, Status: status, Reason: reason, Body: body, MessageID: answer.Message,
		RequestID: answer.Request})
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := notifications.SendEntry(ctx, tx, r.PersonID, entry, channels, nil); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
