package reminders

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/notifications"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// NoteKind is the runs of a person's own reminders as notes the notification service sends: each run its own message,
// with its place and buttons, and how each channel went kept in the run's reason, which its history shows.
func NoteKind() notifications.NoteKind { return runNotes{} }

type runNotes struct{}

func (runNotes) Name() string { return "reminder" }

func (runNotes) Note(ctx context.Context, db notifications.DB, person uuid.UUID, entry int64, channel string) (notification.Note, bool, error) {
	run, err := queries.New(db).EntryNote(ctx, queries.EntryNoteParams{Entry: entry, Person: person})
	if err == pgx.ErrNoRows {
		return notification.Note{}, false, nil
	}
	if err != nil {
		return notification.Note{}, false, err
	}
	note := noteOf(run)
	if place, ok := placesOf(run.Places)[channel]; ok {
		var at postedAt
		if json.Unmarshal(place, &at) == nil {
			note.Place, note.Mention, note.Thread, note.OnlyMe = at.At, at.Mention, at.Thread, at.OnlyMe
		}
	}
	return note, true, nil
}

// Report adds to a sent run's reason what a channel said of how it sent it, or that it was not delivered. A run that
// was not sent keeps its reason, which says why.
func (runNotes) Report(ctx context.Context, db notifications.DB, person uuid.UUID, entry int64, channel string, how notifications.Reported) error {
	q := queries.New(db)
	run, err := q.RunReason(ctx, queries.RunReasonParams{Entry: entry, Person: person})
	if err == pgx.ErrNoRows || err == nil && run.Status != "sent" {
		return nil
	}
	if err != nil {
		return err
	}
	reason := run.Reason
	if how.Note != "" {
		reason = joinReason(reason, channelName(channel)+": "+how.Note)
	}
	if how.Lost {
		reason = notDelivered(reason, channel)
	}
	return q.SetRunReason(ctx, queries.SetRunReasonParams{ID: run.ID, Reason: reason})
}

// lostLine ends the part of a run's reason that names the channels that gave up on it.
const lostLine = ": not delivered"

// notDelivered names a channel that gave up on a sent run in its reason, beside the others that did, such as
// "Email, Slack: not delivered".
func notDelivered(reason, channel string) string {
	parts := strings.Split(reason, "; ")
	for i, part := range parts {
		if names, ok := strings.CutSuffix(part, lostLine); ok {
			parts[i] = names + ", " + channelName(channel) + lostLine
			return strings.Join(parts, "; ")
		}
	}
	return joinReason(reason, channelName(channel)+lostLine)
}

func joinReason(reason, part string) string {
	if reason == "" {
		return part
	}
	return reason + "; " + part
}

func channelName(kind string) string {
	if channel, ok := notification.Lookup(kind); ok && channel.Name != "" {
		return channel.Name
	}
	return kind
}

// noteOf is what every channel gets of a run; a channel with a place for it gets that too.
func noteOf(run queries.EntryNoteRow) notification.Note {
	var schedule Schedule
	// The stored schedule was checked when it was saved.
	_ = json.Unmarshal(run.Schedule, &schedule)
	note := notification.Note{Title: run.Title, Markdown: run.Body, Path: notePath(run.Kind, run.SessionID), Run: run.ID,
		SetAt: run.SetAt.Time.In(decide.Zone(run.Zone)), Repeat: schedule.Repeat(), WrittenAt: run.CreatedAt.Time.In(decide.Zone(run.Zone)),
		Until: noteUntil(run.NextAt, time.Now())}
	if run.ItemKey != "" {
		project, _, _ := strings.Cut(run.ItemKey, "-")
		note.Item = &notification.NoteItem{Key: run.ItemKey, Title: run.ItemTitle, State: run.ItemState, StateIcon: run.ItemIcon,
			Path: "/projects/" + url.PathEscape(project) + "?item=" + url.QueryEscape(run.ItemKey), ID: run.ItemID, ProjectID: run.ProjectID,
			Completed: run.ItemCompleted}
	}
	return note
}
