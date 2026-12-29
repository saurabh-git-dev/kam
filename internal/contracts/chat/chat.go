// Package chat is the extension point of the services where people talk, such as Slack. Its provider is all of the
// service in kam: the app there, sign-in with it and people's own accounts, and kam's bot there with its commands,
// cards and replies. It reads a message with the rules of contracts/commands, asks Pilot AI through Core, and reads and
// changes kam through the host services of its Plug (contracts/host).
package chat

import (
	"context"
	"time"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/commands"
	"kam/internal/contracts/extension"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Kind struct{ ID, Name string }

type Family struct {
	Kind Kind
	// FetchFile, when set, fetches one file that people asked to keep from the service, with the Plug of this kam.
	// It says whether there was one. Core runs it with its own file work, while this kam stores files.
	FetchFile func(p *provider.Plug) func(ctx context.Context) (bool, error)
	// Reacted, when set, passes on a reaction made in kam to the messages of the comment in the service, when there
	// are any. Core calls it after the change is saved.
	Reacted func(p *provider.Plug) func(ctx context.Context, reaction Reaction) error
	// Post, when set, delivers changes of one work item into a conversation linked to it (host.ItemExternalChat), with
	// the Plug of this kam. Core decides what to post and when, tries again after a failure and turns the link's
	// updates off when the conversation is gone. An error is noted in the integration's errors.
	Post func(p *provider.Plug) func(ctx context.Context, place host.ChatPlace, changes []Change) (Delivery, error)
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

var Families = extension.Point[Family]{Name: "chat"}

func Lookup(kind string) (Family, bool) {
	for _, one := range Families.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Family{}, false
}

// Core is what a chat provider asks of the core of kam for its bot, handed in provider.Plug.Cores: the provider takes
// it out with provider.CoreOf[chat.Core]. Who a person is in the service, the provider knows from its own store; core
// is asked about the person of kam.
//
// The provider talks with the person, shows the bot's replies and reads a message with the rules of
// contracts/commands (no AI) itself; Core is Pilot AI, kam's AI, which the bot asks for what its rules cannot read.
// Core only ever answers what the person asked.
type Core interface {
	// Asker is a person, whose account in the service the provider knows, to ask Pilot AI as. It is pgx.ErrNoRows
	// for anyone who is not active in kam.
	Asker(ctx context.Context, person uuid.UUID) (assistant.Asker, error)
	// Assistant is Pilot AI, as a service the bot asks.
	Assistant() assistant.Service
	// CountUse counts how a message to the bot went, for the numbers an admin sees: the outcome, such as understood,
	// unsure or undone, under the service's kind, and the action the bot took, if any, among the requests.
	CountUse(ctx context.Context, tx pgx.Tx, outcome string, action commands.Action) error
}
