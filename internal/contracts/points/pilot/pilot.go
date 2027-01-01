// Package pilot is what Pilot, kam's AI, offers the rest of kam as a service, such as kam's bot in a chat service
// asking about a message its rules could not read. Core owns it; internal/core/pilot answers it.
//
// A provider that brings a place where people talk with Pilot declares it once, as a Surface. Core never names it:
// everything about the place, what it can show and how an answer gets there comes from that declaration. Its details
// (a message's place and origin, and what it posted) are small JSON objects in the provider's own words, which core
// stores and hands back without looking inside.
package pilot

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	// Ready says whether AI is on in this kam and has a model. tx may be nil.
	Ready(ctx context.Context, tx pgx.Tx) (bool, error)
	// Ask hands Pilot a message, in one of the person's sessions. It is a Refusal when AI is off, or when too many
	// messages wait there already. The returned func answers every message that waits in the session, which can take
	// long, and posts the answer through the surface's Post. While an answer runs there, the message waits for the
	// next one, and the func does nothing.
	Ask(ctx context.Context, message Message) (func(context.Context), error)
	// Answering says whether an answer runs now in the person's session at the message's place, so that the place
	// can show at once that the message will wait. It is only a hint: when that answer ends first, the message is
	// taken up as any other, and Mark says so.
	Answering(ctx context.Context, message Message) (bool, error)
	// Talking says whether the person has a session at the message's place that their next message there goes on in,
	// so that a few words there, such as a yes, are read as a reply to Pilot. tx may be nil.
	Talking(ctx context.Context, tx pgx.Tx, message Message) (bool, error)
	// RunAgain answers the messages that were held in one of the person's sessions, as Ask does. RemoveHeldMessages takes them
	// away. Both are pgx.ErrNoRows when none are held there.
	RunAgain(ctx context.Context, person, session uuid.UUID) (func(context.Context), error)
	RemoveHeldMessages(ctx context.Context, person, session uuid.UUID) error
	// Decide carries out a press on a step of an answer's plan, checked first by core's rules, and gives back the plan as
	// it is now. A press that can't be done is no error: Decided says why, and what the person can do instead.
	Decide(ctx context.Context, person uuid.UUID, pressed Pressed) (Decided, error)
	// LastAnswer is the text of Pilot's last answer in one of the person's sessions, such as to share it. Anyone
	// else's session, or one that reads a project the person can no longer read, is pgx.ErrNoRows.
	LastAnswer(ctx context.Context, person, session uuid.UUID) (string, error)
	// Shown is one of the person's answers as it is now, by its session and Number, with its plan as it is now and
	// what the surface delivered for it, so that a press on one part can draw the whole answer again. Anyone else's,
	// or one that is no longer there, is pgx.ErrNoRows.
	Shown(ctx context.Context, person, session uuid.UUID, number int64) (Post, error)
}

// Core is what a provider of a surface asks of core for its bot, handed in provider.Plug.Cores: the provider takes it
// out with provider.CoreOf[pilot.Core]. Who a person is in its service, the provider knows from its own store; core is
// asked about the person of kam. The bot reads a message with its own rules and asks Pilot only for what they cannot
// read. Core only ever answers what the person asked.
type Core interface {
	// Asker is a person, whose account in the service the provider knows, to ask Pilot as. It is pgx.ErrNoRows for
	// anyone who is not active in kam.
	Asker(ctx context.Context, person uuid.UUID) (Asker, error)
	// Service is Pilot, as a service the bot asks.
	Service() Service
	// CountUse counts how a message to the bot went, for the numbers an admin sees: the outcome, such as understood,
	// unsure or undone, under the service's kind, and the action the bot took, if any, among the requests.
	CountUse(ctx context.Context, tx pgx.Tx, outcome, action string) error
}

// Surface is a kind of place where people talk with Pilot. Core's own are chat, comment, summary and reminder; a
// provider declares any other under its kind.
type Surface struct {
	// Label names the place for people, such as in Pilot Sessions, the Places setting and the numbers.
	Label string
	// Shows is what the place can show, which Pilot is told, so it never promises what the place lacks.
	Shows Shows
	// Post shows an answer, or a change to one, where it belongs, and gives back what it posted, which comes back as
	// Post.Delivered for the next change. Core's own surfaces have none.
	Post func(p *provider.Plug) func(ctx context.Context, post Post) (json.RawMessage, error)
	// Mark shows on a person's message, by its origin, where it stands: waiting while an earlier answer runs in its
	// session, then taken when an answer takes it up. Nil where the place shows nothing of it.
	Mark func(p *provider.Plug) func(ctx context.Context, origin json.RawMessage, mark string) error
	// File opens the content of a file that the surface handed over with a message, by the message's origin and the
	// file's key. Core sets the time it may take in ctx, and reads and stores what it gives. Nil where messages have
	// no files.
	File func(p *provider.Plug) func(ctx context.Context, origin json.RawMessage, key string) (FileContent, error)
	// SearchesAll lets the place's sessions search and read the person's sessions of every surface, as a page of kam
	// may. Otherwise they reach only the sessions of their own surface: a place outside kam never reads a web chat.
	SearchesAll bool
	// Source names the message that an origin of this place points to, and links to it, such as for where a memory
	// was learned. It answers from the origin alone, so it works after the session is removed.
	Source func(origin json.RawMessage) (label, link string)
}

type Shows struct {
	Buttons bool // Buttons on an answer, such as Apply or a choice.
	Update  bool // An answer that was posted can change in place.
	// Private says an answer can be shown to the asker alone where others read.
	Private bool
	// Reacts says the place can answer a greeting with a reaction on the person's message.
	Reacts bool
	// TextLimit is the longest text the place shows, in characters; zero is no limit.
	TextLimit int
	// Markup is how text is written there: markdown, or plain.
	Markup string
	// Workings says the place shows how Pilot works on a question: each sub session's result as it ends, and that one
	// still runs. Where it is false, people get the end result only, as one message, with no word of how the work
	// was split.
	Workings bool
}

var Surfaces = extension.Point[Surface]{Name: "pilot"}

func Lookup(surface string) (Surface, bool) {
	for _, one := range Surfaces.All() {
		if one.Kind == surface {
			return one.Impl, true
		}
	}
	return Surface{}, false
}

// Message is what a person wrote to Pilot at a place of a surface.
type Message struct {
	Asker   Asker
	Text    string
	Surface string // The kind of the surface that hands it over.
	// PlaceKey names the place among the surface's places, such as a thread, so that the next message there finds
	// the same session. Empty starts a new one. It is a path whose parts are split by a slash, from the widest place to
	// the narrowest, such as "C1/T1" for a thread T1 of a channel C1. The places near a message are its key and then
	// each shorter one, nearest first, and what the person said to Pilot at one of those, or under it, a moment ago,
	// in their other sessions, comes with the question.
	PlaceKey string
	// Place is where anything that belongs to the session goes, in the provider's words. A reminder asked for "here"
	// is posted there for everyone, when the place is Shared.
	Place json.RawMessage
	// Origin is where the message was written, in the provider's words: the answer goes under it.
	Origin json.RawMessage
	// Ongoing says the place is one conversation that goes on, such as a direct message or a person's mentions at the
	// top of a channel: a new message continues its session until it rests for the team's gap, or until it fills its
	// share of the model's window, when a new session takes along its end and notes. Otherwise each place key is one
	// session.
	Ongoing bool
	// Shared says others read the place, and OnlyAsker that only the asker sees the answer there. Private says what
	// is said there stays among few, such as in a direct message or a channel only its members read: an answer that
	// later uses it is shown to the asker alone.
	Shared, OnlyAsker, Private bool
	// Session goes on in one of the asker's sessions, such as with a choice they pressed. Zero finds one by the place.
	Session uuid.UUID
	// Files came with the message. Core asks the surface's File for the content of those it needs.
	Files []File
}

// File is a file that came with a message, as its place describes it.
type File struct {
	// Key names the file for the surface's File, in the provider's words.
	Key, Name, MediaType string
	// Size is in bytes; zero when the place doesn't say.
	Size int64
	// Gone says that the place has no content of the file, such as of a deleted one.
	Gone bool
}

// FileContent is the content of a file of a message, or why there is none now.
type FileContent struct {
	// Content is nil when one of the others says why. Core closes it.
	Content io.ReadCloser
	// Gone says that the place has no content of the file any more.
	Gone bool
	// NotAllowed says that the place lets kam read no files until an admin allows it there.
	NotAllowed bool
	// Wait is how long the place asks to wait before it is asked for a file again.
	Wait time.Duration
}

// Asker is a person who asks Pilot, as core knows them. MayAsk says whether their role includes Pilot AI.
type Asker struct {
	ID                uuid.UUID
	Email, Name, Role string
	Permissions       []string
	MayAsk            bool
}

// Post is an answer to show at a place, with what the provider handed over and posted before.
type Post struct {
	Session uuid.UUID
	// Person is who asked.
	Person uuid.UUID
	// Origin is the message the answer replies to, and Place the session's place.
	Origin, Place json.RawMessage
	// Taken are the origins of the other messages the answer took, which waited before the last.
	Taken []json.RawMessage
	// Delivered is what the provider posted for this answer before, empty the first time. Shown hands it back too.
	Delivered json.RawMessage
	Answer    Answer
}

// Answer is what Pilot answered, in Markdown, to every message that waited in the session. When Failed, Text says why
// there is no answer.
type Answer struct {
	Session uuid.UUID
	// Number names the answer in its session, for Shown. It is zero when kam kept no answer, such as one that failed
	// before it began.
	Number int64
	// Asked is the text of the messages it answers.
	Asked  string
	Text   string
	Failed bool
	// Private says the answer used what was said in a private place or shown to the asker alone, such as a direct
	// message: the place shows it to the asker alone, and sharing it with others asks first.
	Private bool
	// After is a message that comes after the answer, such as a sub session's result: it never replaces the answer.
	// Progress is such a message that only tells that the work still goes on.
	After, Progress bool
	// Held says the messages wait for the person: the surface offers to run them again or remove them.
	Held bool
	// Actions are what Pilot did while answering, which the surface may offer buttons for.
	Actions []Action
	// Choices are the answers Pilot offered to the question it ends with. The surface shows them as buttons, and one
	// pressed goes on in the same session as the person's reply.
	Choices []string
	// Items are the work items the answer is about, by key, at most five, which the surface shows as themselves, and
	// Total is how many match in all.
	Items []string
	Total int
	// Greeting is the kind of greeting the answer reacts to, when the reaction is all of it: thanks, hello, morning or
	// praise.
	Greeting string
	// Plan is what the answer changes in kam, step by step: what Pilot did, and what waits for the person. A surface
	// with buttons shows the controls of the steps that are open; Decide carries out a press.
	Plan []Step
}

// Step is one action of a plan, in one line.
type Step struct {
	ID uuid.UUID
	// Line names what it is about, in Markdown, such as "KAM-12 · Fix the login" or "New item in Website", and Details
	// says what it does there, such as "Priority: None → High". Details can be empty.
	Line, Details string
	// State is open, waiting, applied, dismissed, cancelled, failed, undone or expired.
	State string
	// Direct says Pilot did it without asking.
	Direct bool
	// Note says why the person is asked, what it waits for, or why it failed.
	Note string
	// Item is the key of the work item the step is about, once it exists, and Made says the step created it.
	Item string
	Made bool
	// Offered says the step is only what Pilot added by itself, which the surface shows unticked.
	Offered bool
	// OnlySuggests names the project where the step waits only because Pilot may only suggest changes there.
	OnlySuggests string
}

// Pressed is a button of a step: apply, dismiss, undo, undo_anyway (also undoes what others changed since), or
// refresh (shows the step with today's values).
type Pressed struct {
	Session, Step uuid.UUID
	Press         string
}

// Decided is the plan after a press. Problem says why the press did nothing, and Offer what the person can do instead:
// undo_anyway, show_current (the refresh press), or ask_again, which a new message to Pilot does.
type Decided struct {
	Plan           []Step
	Problem, Offer string
}

// Action is a reminder Pilot made or changed for the person while answering.
type Action struct {
	Reminder uuid.UUID
	Once     bool     // It runs once, so it can move to later.
	Posted   bool     // It is posted where it was asked.
	OnlyMe   bool     // Only the person sees it there.
	Item     string   // The work item it is about, by key.
	Others   []string // Other work items Pilot considered when it guessed the item, by key.
}

type Refusal struct{ Message string }

func (r Refusal) Error() string { return r.Message }
