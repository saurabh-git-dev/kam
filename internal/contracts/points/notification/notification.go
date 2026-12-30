// Package notification is the extension point of the channels that tell people of changes, such as Slack. Core decides who
// hears of what and when, by each person's rules; a channel says what it can do and sends what core hands it, in its
// own format. Core's own channels, the inbox, email and web push, are made the same way. Delivery never asks an AI.
package notification

import (
	"context"
	"encoding/json"
	"time"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Channel is what a channel declares. Its key is the kind it implements the point as.
type Channel struct {
	Name string
	// Words are other words people use for it, such as push for web push, so that a request in their own words finds
	// the channel.
	Words []string
	// Can are the capabilities it has. Core asks it for nothing else.
	Can []Capability
	// NeedsAccount: only people with an account there, which the provider keeps in notification_accounts, hear of
	// anything through it.
	NeedsAccount bool
	// StoresNotices: the channel keeps every notice for people to read in kam, and the others are told from it. It is always
	// on. Only core's inbox does.
	StoresNotices bool
	Timing        Timing
	// Defaults are the rules of everyone who has not set their own, which a new channel starts with.
	Defaults []Rule
	// DefaultReminders: everyone who has not chosen otherwise gets their reminders through it, which a new channel
	// starts with.
	DefaultReminders bool
	// Ready says whether the channel is set up in this kam, such as a connected workspace. Nil is always ready.
	Ready func(p *provider.Plug) func(ctx context.Context) (bool, error)
	// Reaches, when set, says why the channel can't reach the person now, in words for them with what to do about it,
	// such as "Push isn't turned on in any of your browsers.", or "" when it can. Core asks it after its own
	// checks: the channel is switched on and set up, and the person has their account there where it needs one.
	Reaches func(p *provider.Plug) func(ctx context.Context, person uuid.UUID) (string, error)
	// Send sends one batch and says how it went. Nil for a channel that core delivers itself, such as the inbox.
	Send func(p *provider.Plug) func(ctx context.Context, batch Batch) Outcome
	// Deliver, when set, is a round of a channel that claims what is due itself, such as web push, which shares its
	// notices with the open page. It runs on core's schedule.
	Deliver func(p *provider.Plug) func(ctx context.Context) error
	// SendNote, when set, sends a person a note of their own, such as a reminder they set. A channel without it gets
	// no reminders.
	SendNote func(p *provider.Plug) func(ctx context.Context, person uuid.UUID, note Note) Outcome
	// PlaceName, when set, says in words a place the channel posts notes in for everyone, such as "#general", or
	// "#general · thread" when the note goes into the conversation it was asked in.
	PlaceName func(place json.RawMessage, thread bool) string
}

// Note is a message of a person's own, such as a reminder: a title, Markdown, and the path in kam it leads to.
type Note struct {
	Title    string
	Markdown string
	// Path is where it leads in the web app, such as /reminders; the channel puts the origin before it.
	Path string
	// Attempts counts this one.
	Attempts int32
	// Run is the run of the reminder it is, which buttons such as Snooze act on.
	Run int64
	// Place is where the channel posts it for everyone there, as the channel itself gave it when it was asked there;
	// empty sends it to the person alone. Mention are the names the post mentions besides the person. Thread posts it
	// into the conversation it was asked in, where the channel has one, instead of the channel itself.
	Place   json.RawMessage
	Mention []string
	Thread  bool
	// OnlyMe shows it in the place to the person alone, where the channel can, instead of for everyone there.
	OnlyMe bool
	// Item is the work item it is about, only while the person may read it.
	Item *NoteItem
	// SetAt is when the reminder was set, in the person's time zone, and Repeat how often it runs, such as one-time.
	SetAt  time.Time
	Repeat string
	// Until is when what can be done with it, such as Snooze, stops: its reminder's next run brings fresh buttons.
	Until time.Time
	// WrittenAt is when its text was written, in the same zone. A snooze or a retry delivers it later, when the item
	// may have moved on.
	WrittenAt time.Time
}

// NoteItem is a work item as a note shows it.
type NoteItem struct {
	Key, Title string
	State      string
	StateIcon  string // An icon name of contracts/kit/icon.
	Path       string // Where it opens in the web app.
	ID         uuid.UUID
	ProjectID  uuid.UUID
	Completed  bool // Its state is a completed one.
}

// Timing are the boundaries of a channel, which core copies to its row at start-up for the database to read.
type Timing struct {
	// LeastMinutes is the shortest bundle a rule may ask for. 0 lets a rule send right away.
	LeastMinutes int
	// Gather is how long what is sent right away waits after the first notice for others, to go out together.
	Gather time.Duration
	// Bundle is what goes out together: each Item apart, or All of the person's.
	Bundle string
	// Digests are the digests a rule may ask for, of EveryDay, EveryWeek and EveryMonth.
	Digests []string
	// Expire drops what waited longer than this past its time, unsent. 0 keeps it until it goes.
	Expire time.Duration
}

const (
	Item = "item"
	All  = "all"

	// A rule sends EveryMinute, after its minutes (0 right away), or as a digest at a time of the person's day.
	EveryMinute = "every_minute"
	EveryDay    = "every_day"
	EveryWeek   = "every_week"
	EveryMonth  = "every_month"
)

// Rule is a default rule: what goes out, right away (Minutes 0) or in a bundle, in every project.
type Rule struct {
	Minutes    int
	Events     []string
	Priorities []string
	Relations  []string
}

var Channels = extension.Point[Channel]{Name: "notification"}

func Lookup(kind string) (Channel, bool) {
	for _, one := range Channels.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Channel{}, false
}

// Batch is what core hands a channel to send to one person: the notices they may still read and have not seen, of one
// item or of all, as the channel bundles. Attempts counts this one.
type Batch struct {
	Person   uuid.UUID
	Notices  []Notice
	Attempts int32
	// Bundled: the batch is a bundle of a rule's time, not what was sent right away, so one message lists it all.
	Bundled bool
	// Digest is EveryDay, EveryWeek or EveryMonth when all of the batch is a digest of that time, else empty.
	Digest string
}

// Outcome is how a batch went. The channel decides whether to try again; core keeps the log the same for all.
type Outcome struct {
	state string
	After time.Duration
	Err   error
	// Note says how it was sent when that differs from what was asked, such as to the person instead of a thread.
	Note string
}

// Noting is the outcome with a note on how it went.
func (o Outcome) Noting(note string) Outcome {
	o.Note = note
	return o
}

// Sent: the batch is delivered.
func Sent() Outcome { return Outcome{state: "sent"} }

// Later tries the batch again. After an error it is a failed attempt, tried again after core's growing wait, or after
// when it is set; without one it is no attempt, such as when the service asked to slow down, and nothing more goes to
// the channel this round.
func Later(after time.Duration, err error) Outcome {
	return Outcome{state: "later", After: after, Err: err}
}

// Failed drops the batch for good. err is for the log, or nil when nothing went wrong in kam, such as a gone account.
func Failed(err error) Outcome { return Outcome{state: "failed", Err: err} }

func (o Outcome) IsSent() bool   { return o.state == "sent" }
func (o Outcome) IsLater() bool  { return o.state == "later" }
func (o Outcome) IsFailed() bool { return o.state == "failed" }

// Core is what a channel asks of the core of kam, handed in provider.Plug.Cores.
type Core interface {
	// Notices are the changes of these activities as the person may read them now, such as those a message already
	// showed, to show them again.
	Notices(ctx context.Context, person uuid.UUID, activities []int64) ([]Notice, error)
	// SetAccount says, in tx, whether the channel can reach the person: they have an account in it that takes
	// messages. Without one, what waits for them in the channel goes too.
	SetAccount(ctx context.Context, tx pgx.Tx, person uuid.UUID, reachable bool) error
	// RemoveAllAccounts removes, in tx, every account of the channel and all that waits in it.
	RemoveAllAccounts(ctx context.Context, tx pgx.Tx) error
}

// Notice is one change of a work item, as the person may see it now, with the item as it is.
type Notice struct {
	ActivityID int64
	ItemID     uuid.UUID
	ProjectKey string
	Number     int64
	Title      string
	State      string
	StateGroup string
	StateIcon  string
	Priority   string
	// Labels are each the label's icon, a colon and the name.
	Labels        []string
	Assignee      string
	DueDate       string
	Module        string
	Cycle         string
	Field         string
	ActorName     string
	At            pgtype.Timestamptz
	ChangedState  string
	ChangedIcon   string
	PriorPriority string
	NextPriority  string
	// Comment is the Markdown of the comment, of which core gives the first 3,000 characters.
	Comment string
	// Reaction is the emoji of a reaction to the person's comment, when that is the change.
	Reaction  string
	Mentioned bool
	CanEdit   bool
}
