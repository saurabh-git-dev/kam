package reminders

import (
	"encoding/json"
	"time"

	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Reminder is one of the person's reminders as the API, Pilot and MCP show it.
type Reminder struct {
	ID            uuid.UUID `json:"id"`
	Kind          string    `json:"kind" enum:"note,pilot"`
	Title         string    `json:"title"`
	Body          string    `json:"body" doc:"The note's Markdown, or what Pilot should do."`
	Projects      []string  `json:"projects" doc:"Keys of the projects a Pilot reminder looks at; empty is every project you can open."`
	Schedule      Schedule  `json:"schedule"`
	ScheduleWords string    `json:"scheduleWords" doc:"The schedule in words, such as Weekdays at 09:00."`
	TimeZone      string    `json:"timeZone" doc:"Its own time zone, or empty to follow yours."`
	Zone          string    `json:"zone" doc:"The time zone it runs in now."`
	EndsOn        string    `json:"endsOn" doc:"The last date it runs, or empty."`
	Channels      []string  `json:"channels" doc:"Where it goes besides the inbox."`
	IgnoreQuiet   bool      `json:"ignoreQuiet" doc:"Whether it goes out during your quiet hours."`
	Paused        bool      `json:"paused"`
	// NextAt is null when it is paused, ended or deleted.
	NextAt     pgtype.Timestamptz `json:"nextAt" doc:"The next run, or null when it is paused, ended or deleted."`
	ChatID     pgtype.UUID        `json:"chatId" doc:"The Pilot chat of a Pilot reminder, once it ran."`
	CreatedAt  time.Time          `json:"createdAt"`
	DeletedAt  pgtype.Timestamptz `json:"deletedAt" doc:"When it was deleted, or null."`
	LastAt     pgtype.Timestamptz `json:"lastAt" doc:"When it last ran, or null."`
	LastStatus string             `json:"lastStatus" enum:",running,sent,skipped,failed"`
	LastReason string             `json:"lastReason"`
	LastCost   float64            `json:"lastCost" doc:"What the last Pilot run cost, in US dollars."`
}

// Run is one time a reminder ran.
type Run struct {
	ID        int64              `json:"id"`
	DueAt     time.Time          `json:"dueAt"`
	Status    string             `json:"status" enum:"running,sent,skipped,failed"`
	Reason    string             `json:"reason"`
	Body      string             `json:"body" doc:"The note, or Pilot's short summary."`
	MessageID *int64             `json:"messageId" doc:"Pilot's answer in the reminder's chat."`
	ReadAt    pgtype.Timestamptz `json:"readAt"`
	Cost      float64            `json:"cost"`
}

// Preview is a schedule in words and its next runs.
type Preview struct {
	Words string      `json:"words"`
	Zone  string      `json:"zone"`
	Next  []time.Time `json:"next"`
}

func reminderOf(row queries.RemindersRow) Reminder {
	var schedule Schedule
	// The stored schedule was checked when it was saved.
	_ = json.Unmarshal(row.Schedule, &schedule)
	zone := row.TimeZone
	if zone == "" {
		zone = row.OwnerZone
	}
	if zone == "" {
		zone = "UTC"
	}
	ends := ""
	if row.EndsOn.Valid {
		ends = row.EndsOn.Time.Format(dateLayout)
	}
	return Reminder{ID: row.ID, Kind: row.Kind, Title: row.Title, Body: row.Body, Projects: nonNil(row.ProjectKeys), Schedule: schedule,
		ScheduleWords: schedule.Words(), TimeZone: row.TimeZone, Zone: zone, EndsOn: ends, Channels: nonNil(row.Channels),
		IgnoreQuiet: row.IgnoreQuiet, Paused: row.Paused, NextAt: row.NextAt, ChatID: row.ChatID, CreatedAt: row.CreatedAt.Time,
		DeletedAt: row.DeletedAt, LastAt: row.LastAt, LastStatus: row.LastStatus, LastReason: row.LastReason, LastCost: row.LastCost}
}

// input is the reminder as it is now, to change or check again.
func (r Reminder) input() Input {
	return Input{Kind: r.Kind, Title: r.Title, Body: r.Body, Projects: r.Projects, Schedule: r.Schedule, TimeZone: r.TimeZone,
		EndsOn: r.EndsOn, Channels: r.Channels, IgnoreQuiet: r.IgnoreQuiet, Paused: r.Paused}
}

func runOf(row queries.ReminderRunsRow) Run {
	return Run{ID: row.ID, DueAt: row.DueAt.Time, Status: row.Status, Reason: row.Reason, Body: row.Body, MessageID: row.MessageID,
		ReadAt: row.ReadAt, Cost: row.Cost}
}

func nonNil[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
