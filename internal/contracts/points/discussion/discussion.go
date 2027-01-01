// Package discussion is the extension point of the chat services outside kam, such as Slack. Its provider is
// all of the service in kam: the app there, sign-in with it and people's own accounts, and kam's bot there with its
// commands, cards and replies. It reads a message with the rules of contracts/kit/commands, asks Pilot through pilot.Core,
// and reads and changes kam through the host services of its Plug (contracts/host).
package discussion

import (
	"context"
	"fmt"
	"io"
	"time"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
)

// Driver is one conversation service outside kam, such as Slack. All but ID and Name are optional.
type Driver struct {
	// ID is the kind that kam stores, such as slack; Name is how people know it, such as Slack.
	ID, Name string
	// Post, when set, delivers changes of one work item into a channel or a thread of it (host.Discussions), with the
	// Plug of this kam, and answers the key of the message it posted. Core decides what to post and when, tries again
	// after a failure and stops the subscription when the place is gone. An error is noted in the integration's errors.
	Post func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace, changes []Change) (key string, delivery Delivery, err error)
	// PostCard posts a work item's card in a channel that the item is subscribed to, and answers its key.
	PostCard func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace, card Card) (key string, delivery Delivery, err error)
	// Update changes a work item's card in place: place.Message is the key that PostCard answered for it.
	Update func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace, card Card) (Delivery, error)
	// Self is kam's own app in the service, the author of what kam posts there.
	Self func(p *provider.Plug) func(ctx context.Context) (host.DiscussionPerson, error)
	// Places are the channels the provider can post in and the person can see, for choosing where to subscribe an item.
	Places func(p *provider.Plug) func(ctx context.Context, person uuid.UUID) ([]Channel, error)
	// Announce posts the notice that an item's subscription, or the sync of a thread to it, was turned on or off, in
	// the place. Nothing is said about the sync of a whole channel. A notice that sync is on says Notice.Text, and offers to turn it off where the service has buttons. One that
	// sync is off comes with the message of the notice that it was on, which the provider changes in place: it posts
	// nothing new.
	Announce func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace, notice Notice) error
	// History reads one page of the earlier messages of a channel, or of a thread of it, not older than since. cursor
	// is empty for the first page, and then what the page before answered.
	History func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace, since time.Time, cursor string) (Page, error)
	// File opens the content of a file that the provider handed over with the message of the place, by the file's key.
	// Core calls it for one file at a time, sets the time it may take in ctx, and reads and stores what it gives.
	// An error is noted in the integration's errors, and core asks again a few times.
	File func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace, key string) (File, error)
	// Members is the full member list of a channel.
	Members func(p *provider.Plug) func(ctx context.Context, channel string) ([]host.DiscussionPerson, error)
	// Channel reads a channel as the provider knows it now.
	Channel func(p *provider.Plug) func(ctx context.Context, channel string) (Channel, error)
	// Link is the address of a channel, a thread or a message in the service.
	Link func(p *provider.Plug) func(ctx context.Context, place host.DiscussionPlace) (string, error)
}

// Channel is a channel as its provider knows it.
type Channel struct {
	// Workspace is the provider's workspace the channel is in, such as a Slack team; Key names the channel in it.
	Workspace, Key, Name string
	// Unreachable says that the provider no longer receives or posts there.
	Unreachable bool
	// Private says that only its members see the channel in the service. Places says so of each channel.
	Private bool
}

// Card is a work item as it is now, for its card in a channel that it is subscribed to.
type Card struct {
	ItemID     uuid.UUID
	ProjectKey string
	Number     int64
	Title      string
	// The item's status, with its group and icon.
	State, StateGroup, StateIcon string
	Assignee                     string
	// SubscribedBy is the name of who subscribed the item.
	SubscribedBy string
	// Recent are the item's latest changes, oldest first: who did what, as Field names it. A comment is among them only
	// while the subscription posts comments, and never with its text.
	Recent []Change
}

// What a Notice is about.
const (
	NoticeSync         = "sync"
	NoticeSubscription = "subscription"
)

// Notice says that something was turned on or off in a channel or a thread, and by whom.
type Notice struct {
	// About is NoticeSync, for a thread, or NoticeSubscription.
	About     string
	On        bool
	ActorName string
	// The work item of a subscription, or the one a thread is synced to.
	ProjectKey string
	Number     int64
	Title      string
}

// Text is the one line a notice about sync says, the same in every service.
func (n Notice) Text() string { return n.Start() + n.ActorName + "." }

// Start is how Text begins, whoever did it. Core finds a notice among the stored messages of its thread by it.
func (n Notice) Start() string {
	if !n.On {
		return "Sync off, by "
	}
	return fmt.Sprintf("Synced to %s-%d by ", n.ProjectKey, n.Number)
}

// Page is one page of a channel's earlier messages.
type Page struct {
	Messages []host.DiscussionMessage
	// Cursor asks for the page after this one. It is empty after the last one.
	Cursor string
	// Wait is how long the provider asks to wait before the next page.
	Wait time.Duration
}

// File is the content of a file of a message, or why there is none now.
type File struct {
	// Content is nil when Gone or Wait says why. Core closes it.
	Content io.ReadCloser
	// Gone says that the service has no content of the file any more, so core does not ask again.
	Gone bool
	// Wait is how long the provider asks to wait before it is asked for a file again.
	Wait time.Duration
}

// Delivery is how posting into a conversation went.
type Delivery int

const (
	Delivered Delivery = iota
	// Gone says that the service will not take posts there any more, such as when the bot left the channel.
	Gone
	Failed
)

// Change is one change of a work item to post, as the item's activity says it.
type Change struct {
	ItemID     uuid.UUID
	ProjectKey string
	Number     int64
	Title      string
	ActivityID int64
	// Field is state, assignee or comment for a change to post, and any field of the item's activity on a card.
	Field     string
	At        time.Time
	ActorName string
	// The status the item changed to and from, with its group and icon.
	ChangedState, ChangedGroup, ChangedIcon string
	OldState, OldGroup, OldIcon             string
	ChangedAssignee                         string
	SelfAssigned                            bool
	// Comment is the shared comment's text, with its mentions as plain names.
	Comment string
	// UnderCard says that the change is posted as a reply under the item's card, which names the item already.
	UnderCard bool
}

var Drivers = extension.Point[Driver]{Name: "discussion"}

// Implement registers the driver of a kind.
func Implement(d Driver) {
	Drivers.Implement(d.ID, d)
}

func Lookup(kind string) (Driver, bool) {
	for _, one := range Drivers.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Driver{}, false
}
