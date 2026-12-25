// Package reminders is a person's own reminders: notes and Pilot prompts that run on a schedule, and their runs.
// Nobody reads or changes a reminder but the person who made it, admins included.
package reminders

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/core/app"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	Note  = "note"
	Pilot = "pilot"
	// DefaultPilotCap is how many Pilot reminders a person may have running when Pilot's settings say nothing else.
	DefaultPilotCap = 10
	// KeptDays is how long a removed reminder can be restored, and how long runs are kept.
	KeptDays = 90
)

// ErrNotFound is a reminder that does not exist or is someone else's: the two answer the same.
var ErrNotFound = errors.New("that reminder does not exist")

// Refusal is a value the person or the model has to change, with the field it is about.
type Refusal struct{ Field, Detail string }

func (r Refusal) Error() string { return r.Field + ": " + r.Detail }

type Service struct {
	*app.App
	Queries *queries.Queries
	// PilotCap is how many Pilot reminders a person may have running.
	PilotCap func(ctx context.Context) int
	// Pilot answers a Pilot reminder's run; services.New hands Pilot's own.
	Pilot func(ctx context.Context, turn PilotTurn) (PilotAnswer, error)
	// Send sends a note through a channel; services.New hands the notifications' own.
	Send func(ctx context.Context, kind string, person uuid.UUID, note notify.Note) notify.Outcome
}

func NewService(a *app.App) Service {
	return Service{
		App:      a,
		Queries:  queries.New(a.DB),
		PilotCap: func(context.Context) int { return DefaultPilotCap },
		Pilot: func(context.Context, PilotTurn) (PilotAnswer, error) {
			return PilotAnswer{}, Skipped{Reason: "Pilot is not available."}
		},
		Send: func(context.Context, string, uuid.UUID, notify.Note) notify.Outcome {
			return notify.Failed(errors.New("no channel sends notes"))
		},
	}
}

// Input is a new reminder.
type Input struct {
	Kind, Title, Body string
	// Projects are keys; empty is every project the owner may read.
	Projects []string
	Schedule Schedule
	TimeZone string
	// EndsOn is a date, or empty for none.
	EndsOn   string
	Channels []string
	Paused   bool
	// Via is how it was made: empty in the web app, pilot, or app:<id>.
	Via string
}

// Change is what changes in a reminder; nil keeps it. The kind stays as it was made.
type Change struct {
	Title, Body *string
	Projects    *[]string
	Schedule    *Schedule
	TimeZone    *string
	EndsOn      *string
	Channels    *[]string
	Paused      *bool
}

func (s Service) Create(ctx context.Context, person uuid.UUID, in Input) (Reminder, error) {
	if in.Kind != Note && in.Kind != Pilot {
		return Reminder{}, Refusal{"kind", `kind must be "note" or "pilot"`}
	}
	saved, err := s.check(ctx, person, uuid.Nil, in)
	if err != nil {
		return Reminder{}, err
	}
	id, err := s.Queries.AddReminder(ctx, queries.AddReminderParams{Person: person, Kind: in.Kind, Title: saved.title, Body: saved.body,
		Projects: saved.projects, Schedule: saved.schedule, TimeZone: in.TimeZone, EndsOn: saved.endsOn, Channels: saved.channels, Paused: in.Paused, NextAt: saved.next, CreatedVia: in.Via})
	if err != nil {
		return Reminder{}, err
	}
	return s.Get(ctx, person, id)
}

func (s Service) Edit(ctx context.Context, person, id uuid.UUID, ch Change) (Reminder, error) {
	r, err := s.Get(ctx, person, id)
	if err != nil {
		return Reminder{}, err
	}
	if r.DeletedAt.Valid {
		return Reminder{}, Refusal{"id", "That reminder is deleted. Restore it first."}
	}
	in := r.input()
	apply(&in.Title, ch.Title)
	apply(&in.Body, ch.Body)
	apply(&in.Projects, ch.Projects)
	apply(&in.Schedule, ch.Schedule)
	apply(&in.TimeZone, ch.TimeZone)
	apply(&in.EndsOn, ch.EndsOn)
	apply(&in.Channels, ch.Channels)
	apply(&in.Paused, ch.Paused)
	saved, err := s.check(ctx, person, id, in)
	if err != nil {
		return Reminder{}, err
	}
	n, err := s.Queries.ChangeReminder(ctx, queries.ChangeReminderParams{ID: id, Person: person, Title: saved.title, Body: saved.body,
		Projects: saved.projects, Schedule: saved.schedule, TimeZone: in.TimeZone, EndsOn: saved.endsOn, Channels: saved.channels, Paused: in.Paused, NextAt: saved.next})
	if err != nil {
		return Reminder{}, err
	}
	if n == 0 {
		return Reminder{}, ErrNotFound
	}
	return s.Get(ctx, person, id)
}

func apply[T any](to *T, from *T) {
	if from != nil {
		*to = *from
	}
}

// Remove sets the reminder aside: it stops running and can be restored for KeptDays.
func (s Service) Remove(ctx context.Context, person, id uuid.UUID) (Reminder, error) {
	n, err := s.Queries.RemoveReminder(ctx, queries.RemoveReminderParams{ID: id, Person: person})
	if err != nil {
		return Reminder{}, err
	}
	if n == 0 {
		return Reminder{}, ErrNotFound
	}
	return s.Get(ctx, person, id)
}

// Restore brings a removed reminder back, with its next run from now. A once reminder whose time has passed comes back
// as ended.
func (s Service) Restore(ctx context.Context, person, id uuid.UUID) (Reminder, error) {
	r, err := s.Get(ctx, person, id)
	if err != nil {
		return Reminder{}, err
	}
	if !r.DeletedAt.Valid {
		return r, nil
	}
	saved, err := s.check(ctx, person, id, r.input())
	if err != nil {
		return Reminder{}, err
	}
	n, err := s.Queries.RestoreReminder(ctx, queries.RestoreReminderParams{ID: id, Person: person, NextAt: saved.next})
	if err != nil {
		return Reminder{}, err
	}
	if n == 0 {
		return Reminder{}, ErrNotFound
	}
	return s.Get(ctx, person, id)
}

// List is the person's reminders, or those removed in the last KeptDays.
func (s Service) List(ctx context.Context, person uuid.UUID, removed bool) ([]Reminder, error) {
	rows, err := s.Queries.Reminders(ctx, queries.RemindersParams{Person: person, Removed: &removed})
	if err != nil {
		return nil, err
	}
	list := make([]Reminder, len(rows))
	for i, row := range rows {
		list[i] = reminderOf(row)
	}
	return list, nil
}

// Get is one of the person's reminders, removed or not.
func (s Service) Get(ctx context.Context, person, id uuid.UUID) (Reminder, error) {
	rows, err := s.Queries.Reminders(ctx, queries.RemindersParams{Person: person, ID: pgtype.UUID{Bytes: id, Valid: true}})
	if err != nil {
		return Reminder{}, err
	}
	if len(rows) == 0 {
		return Reminder{}, ErrNotFound
	}
	return reminderOf(rows[0]), nil
}

// Runs is the history of one of the person's reminders, newest first, 50 at a time below before.
func (s Service) Runs(ctx context.Context, person, id uuid.UUID, before *int64) ([]Run, error) {
	if _, err := s.Get(ctx, person, id); err != nil {
		return nil, err
	}
	rows, err := s.Queries.ReminderRuns(ctx, queries.ReminderRunsParams{Reminder: id, Person: person, Before: before})
	if err != nil {
		return nil, err
	}
	runs := make([]Run, len(rows))
	for i, row := range rows {
		runs[i] = runOf(row)
	}
	return runs, nil
}

// Preview is a schedule in words and its next runs, for a reminder being written.
func (s Service) Preview(ctx context.Context, person uuid.UUID, schedule Schedule, timeZone, endsOn string) (Preview, error) {
	if err := schedule.Check(); err != nil {
		return Preview{}, Refusal{"schedule", err.Error()}
	}
	zone, err := s.zone(ctx, person, timeZone)
	if err != nil {
		return Preview{}, err
	}
	ends, err := parseEnd(endsOn)
	if err != nil {
		return Preview{}, err
	}
	return Preview{Words: schedule.Words(), Zone: zone.String(), Next: schedule.Upcoming(time.Now(), zone, ends, 3)}, nil
}

// zone is the reminder's own time zone, or the owner's when it has none.
func (s Service) zone(ctx context.Context, person uuid.UUID, name string) (*time.Location, error) {
	if name != "" {
		zone, err := time.LoadLocation(name)
		if err != nil {
			return nil, Refusal{"timeZone", "That time zone is not known. Use a name such as Europe/Berlin."}
		}
		return zone, nil
	}
	own, err := s.Queries.OwnerZone(ctx, person)
	if err != nil {
		return nil, err
	}
	return decide.Zone(own), nil
}

func parseEnd(endsOn string) (*time.Time, error) {
	if endsOn == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, endsOn)
	if err != nil {
		return nil, Refusal{"endsOn", "The end date must be a date such as 2027-06-30."}
	}
	return &t, nil
}

type checked struct {
	title, body string
	projects    []uuid.UUID
	schedule    []byte
	endsOn      pgtype.Date
	channels    []string
	next        pgtype.Timestamptz
}

// check holds a reminder to the rules before it is saved, and works out its next run from now. skip is the reminder
// itself when it exists, so the cap on Pilot reminders does not count it twice.
func (s Service) check(ctx context.Context, person, skip uuid.UUID, in Input) (checked, error) {
	var out checked
	if in.Kind == Pilot {
		if may, err := s.May(ctx, person, "ai.use"); err != nil || !may {
			if err == nil {
				err = Refusal{"kind", "Your role does not allow Pilot, so a reminder can only be a note."}
			}
			return out, err
		}
	}
	out.title = strings.Join(strings.Fields(in.Title), " ")
	if out.title == "" || len([]rune(out.title)) > 120 {
		return out, Refusal{"title", "Give it a title of up to 120 characters."}
	}
	out.body = strings.TrimSpace(in.Body)
	if out.body == "" || len([]rune(out.body)) > 8000 {
		what := "the note's text"
		if in.Kind == Pilot {
			what = "what Pilot should do"
		}
		return out, Refusal{"body", "Write " + what + ", up to 8000 characters."}
	}
	if len(in.Projects) > 0 && in.Kind != Pilot {
		return out, Refusal{"projects", "Only a Pilot reminder has projects."}
	}
	projects, err := s.projects(ctx, person, in.Projects)
	if err != nil {
		return out, err
	}
	out.projects = projects
	if err := in.Schedule.Check(); err != nil {
		return out, Refusal{"schedule", err.Error()}
	}
	if out.schedule, err = json.Marshal(in.Schedule); err != nil {
		return out, err
	}
	zone, err := s.zone(ctx, person, in.TimeZone)
	if err != nil {
		return out, err
	}
	ends, err := parseEnd(in.EndsOn)
	if err != nil {
		return out, err
	}
	if ends != nil {
		out.endsOn = pgtype.Date{Time: *ends, Valid: true}
	}
	if out.channels, err = s.channels(ctx, person, in.Channels); err != nil {
		return out, err
	}
	if next, ok := in.Schedule.Next(time.Now(), zone, ends); ok && !in.Paused {
		out.next = pgtype.Timestamptz{Time: next, Valid: true}
	}
	if in.Kind == Pilot && out.next.Valid {
		running, err := s.Queries.ActivePilotReminders(ctx, queries.ActivePilotRemindersParams{Person: person, Skip: skip})
		if err != nil {
			return out, err
		}
		if limit := s.PilotCap(ctx); int(running) >= limit {
			return out, Refusal{"kind", "You have the most Pilot reminders that may run at once. Pause or delete one first."}
		}
	}
	return out, nil
}

// May says whether the person's role allows this now. Routes check it before they reach the service; Pilot's tools
// ask here.
func (s Service) May(ctx context.Context, person uuid.UUID, permission string) (bool, error) {
	return s.Queries.May(ctx, queries.MayParams{Person: person, Permission: permission})
}

func (s Service) projects(ctx context.Context, person uuid.UUID, keys []string) ([]uuid.UUID, error) {
	ids := []uuid.UUID{}
	if len(keys) == 0 {
		return ids, nil
	}
	upper := make([]string, len(keys))
	for i, key := range keys {
		upper[i] = strings.ToUpper(key)
	}
	rows, err := s.Queries.ReadableProjects(ctx, queries.ReadableProjectsParams{Keys: upper, Person: person})
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		i := slices.IndexFunc(rows, func(r queries.ReadableProjectsRow) bool { return strings.EqualFold(r.Key, key) })
		if i < 0 {
			return nil, Refusal{"projects", "There is no project " + key + " that you can open."}
		}
		if !slices.Contains(ids, rows[i].ID) {
			ids = append(ids, rows[i].ID)
		}
	}
	return ids, nil
}

func (s Service) channels(ctx context.Context, person uuid.UUID, chosen []string) ([]string, error) {
	out := []string{}
	if len(chosen) == 0 {
		return out, nil
	}
	may, err := s.Usable(ctx, s.Queries, person, chosen)
	if err != nil {
		return nil, err
	}
	for _, one := range chosen {
		if !slices.Contains(may, one) {
			return nil, Refusal{"channels", "You can't send reminders to " + one + ". Connect it in your notification settings first."}
		}
		if !slices.Contains(out, one) {
			out = append(out, one)
		}
	}
	return out, nil
}
