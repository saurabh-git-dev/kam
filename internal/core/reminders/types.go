package reminders

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/points/notification"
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
	Paused        bool      `json:"paused"`
	// NextAt is null when it is paused, ended or deleted.
	NextAt     pgtype.Timestamptz `json:"nextAt" doc:"The next run, or null when it is paused, ended or deleted."`
	SessionID  pgtype.UUID        `json:"sessionId" doc:"The Pilot session of a Pilot reminder, once it ran."`
	CreatedAt  time.Time          `json:"createdAt"`
	DeletedAt  pgtype.Timestamptz `json:"deletedAt" doc:"When it was deleted, or null."`
	LastAt     pgtype.Timestamptz `json:"lastAt" doc:"When it last ran, or null."`
	LastStatus string             `json:"lastStatus" enum:",running,sent,skipped,failed"`
	LastReason string             `json:"lastReason"`
	LastCost   float64            `json:"lastCost" doc:"What the last Pilot run cost, in US dollars."`
	Item       string             `json:"item" doc:"The key of the work item it is about, or empty."`
	Places     map[string]Place   `json:"places" doc:"Where it is posted, by the kind of the notification channel that posts it. Empty when it goes to your own channels."`
	// stored are the channels' own values, kept as they are when the reminder changes.
	stored map[string]json.RawMessage
}

// Place is where a channel posts a reminder, such as a chat channel or its thread: for everyone there, or for the
// person alone. The channel's own value, with its IDs, stays in kam.
type Place struct {
	Name   string `json:"name" doc:"The place in words, such as #general · thread."`
	Thread bool   `json:"thread" doc:"It is posted in the thread it was asked in, not the channel itself."`
	OnlyMe bool   `json:"onlyMe" doc:"Only you see it there."`
	Fades  bool   `json:"fades" doc:"What only you see there is gone when the app reloads."`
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
		Paused: row.Paused, NextAt: row.NextAt, SessionID: row.SessionID, CreatedAt: row.CreatedAt.Time,
		DeletedAt: row.DeletedAt, LastAt: row.LastAt, LastStatus: row.LastStatus, LastReason: row.LastReason, LastCost: row.LastCost,
		Item: row.ItemKey, stored: placesOf(row.Places), Places: placesView(placesOf(row.Places))}
}

// placesOf reads the stored places, which the database keeps an object. Kinds no channel sends any more are left out.
func placesOf(raw []byte) map[string]json.RawMessage {
	places := map[string]json.RawMessage{}
	_ = json.Unmarshal(raw, &places)
	kinds := noteKinds()
	for kind := range places {
		if !slices.Contains(kinds, kind) {
			delete(places, kind)
		}
	}
	return places
}

// placesView names each place, by its channel's kind.
func placesView(places map[string]json.RawMessage) map[string]Place {
	out := make(map[string]Place, len(places))
	for kind, raw := range places {
		channel, _ := notification.Lookup(kind)
		var at postedAt
		_ = json.Unmarshal(raw, &at) // A place that is not core's shape still shows, by its channel's name.
		name := channel.Name
		if channel.PlaceName != nil {
			if named := channel.PlaceName(at.At, at.Thread); named != "" {
				name = named
			}
		}
		out[kind] = Place{Name: name, Thread: at.Thread, OnlyMe: at.OnlyMe, Fades: at.OnlyMe && !channel.Has(notification.OnlyMeKept)}
	}
	return out
}

// input is the reminder as it is now, to change or check again.
func (r Reminder) input() Input {
	return Input{Kind: r.Kind, Title: r.Title, Body: r.Body, Projects: r.Projects, Schedule: r.Schedule, TimeZone: r.TimeZone,
		EndsOn: r.EndsOn, Channels: r.Channels, Paused: r.Paused, Item: r.Item, Places: r.stored}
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

// postedAt is a place as core keeps it: the channel's own value, which core never reads, and the names the post
// mentions besides the owner. Thread posts into the conversation it was asked in rather than the channel itself.
// OnlyMe shows it there to the owner alone, mentioning nobody.
type postedAt struct {
	At      json.RawMessage `json:"at"`
	Mention []string        `json:"mention,omitempty"`
	Thread  bool            `json:"thread,omitempty"`
	OnlyMe  bool            `json:"only_me,omitempty"`
}

// PostedAt is a place to keep for a channel, with the names its post mentions, in the channel itself or its thread,
// for everyone there or, with onlyMe, for the owner alone.
func PostedAt(at json.RawMessage, mention []string, thread, onlyMe bool) json.RawMessage {
	place := postedAt{At: at, Thread: thread, OnlyMe: onlyMe}
	if onlyMe {
		mention = nil
	}
	for _, name := range mention {
		name = strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(name), "@")), " ")
		if name != "" && len([]rune(name)) <= 80 && len(place.Mention) < 10 && !slices.Contains(place.Mention, name) {
			place.Mention = append(place.Mention, name)
		}
	}
	// Only a place that is not JSON fails, and the reminder's check refuses the empty value it leaves.
	raw, _ := json.Marshal(place)
	return raw
}
