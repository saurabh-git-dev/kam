// Package externalconversation is the extension point of the chat services outside kam, such as Slack. Its provider is
// all of the service in kam: the app there, sign-in with it and people's own accounts, and kam's bot there with its
// commands, cards and replies. It reads a message with the rules of contracts/kit/commands, asks Pilot through pilot.Core,
// and reads and changes kam through the host services of its Plug (contracts/host).
package externalconversation

import (
	"context"
	"time"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
)

// Driver is one conversation service outside kam, such as Slack.
type Driver struct {
	// ID is the kind that kam stores, such as slack; Name is how people know it, such as Slack.
	ID, Name string
	// Post, when set, delivers changes of one work item into a conversation linked to it (host.ExternalConversations),
	// with the Plug of this kam. Core decides what to post and when, tries again after a failure and turns the link's
	// updates off when the conversation is gone. An error is noted in the integration's errors.
	Post func(p *provider.Plug) func(ctx context.Context, place host.ConversationPlace, changes []Change) (Delivery, error)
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
	// Field is state, assignee or comment.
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
}

var Drivers = extension.Point[Driver]{Name: "externalconversation"}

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
