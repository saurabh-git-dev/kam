package reminders

import (
	"context"

	"kam/internal/core/inbox"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ReminderEntryDetail is what an inbox entry for a run of one of the person's reminders adds.
type ReminderEntryDetail struct {
	RunID      int64       `json:"runId" doc:"The run, to snooze it."`
	ReminderID uuid.UUID   `json:"reminderId"`
	Kind       string      `json:"kind" enum:"note,pilot"`
	Status     string      `json:"status" enum:"sent,skipped,failed"`
	Reason     string      `json:"reason" doc:"Why a run that was not sent was not."`
	Body       string      `json:"body" doc:"The note, or Pilot's answer."`
	SessionID  pgtype.UUID `json:"sessionId" doc:"The Pilot session of a Pilot reminder, to open its chat."`
	MessageID  *int64      `json:"messageId"`
}

// InboxKind is the runs of a person's own reminders as entries of their inbox, shown while their role keeps reminders.
func InboxKind() inbox.Kind { return runKind{} }

type runKind struct{}

func (runKind) Name() string  { return "reminder" }
func (runKind) Right() string { return "reminders.read" }
func (runKind) Detail() any   { return ReminderEntryDetail{} }

func (runKind) Show(ctx context.Context, db inbox.DB, person uuid.UUID, ids []int64) (map[int64]inbox.Shown, error) {
	rows, err := queries.New(db).InboxRuns(ctx, queries.InboxRunsParams{Ids: ids, Person: person})
	if err != nil {
		return nil, err
	}
	shown := make(map[int64]inbox.Shown, len(rows))
	for _, row := range rows {
		text := row.Body
		if row.Status != "sent" && row.Reason != "" {
			text = row.Reason
		}
		shown[row.EntryID] = inbox.Shown{Title: row.Title, Text: text, Link: "/reminders", Detail: ReminderEntryDetail{RunID: row.ID,
			ReminderID: row.ReminderID, Kind: row.Kind, Status: row.Status, Reason: row.Reason, Body: row.Body, SessionID: row.SessionID,
			MessageID: row.MessageID}}
	}
	return shown, nil
}

func (runKind) Unread(ctx context.Context, db inbox.DB, person uuid.UUID) (int64, error) {
	return queries.New(db).UnreadRuns(ctx, person)
}

func (runKind) Marked(context.Context, inbox.DB, uuid.UUID, []int64, bool) error { return nil }
