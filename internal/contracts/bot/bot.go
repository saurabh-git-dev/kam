// Package bot is how whoever provides a bot describes it: its name, what it does, whether people can mention it, and
// where its rights come from. Core reads only the description and never asks which bot it is.
package bot

import (
	"context"

	"kam/internal/contracts/extension"

	"github.com/google/uuid"
)

// Access is where a bot's rights come from.
type Access string

const (
	// Delegated bots act for whoever asks them, with that person's rights. They are in every project while they are
	// on, and nobody adds or removes them there.
	Delegated Access = "delegated"
	// Own bots have their own role in each project that adds them, like a person.
	Own Access = "own"
)

// Bot is one kind of bot.
type Bot struct {
	// Key is its kind, kept with each of its rows in the database.
	Key         string
	Name        string
	Description string
	// Mentionable bots are offered in the @ picker, and their OnMention hears of each mention.
	Mentionable bool
	Access      Access
	// PerConnection bots have one row for each connection of their integration, such as one for each code host.
	// The others have one row.
	PerConnection bool
	// OnMention is told of a comment that mentions the bot. Required when Mentionable. It never fails the comment,
	// which is saved already.
	OnMention func(ctx context.Context, m Mention)
	// Offered, when set, says whether a delegated bot is offered to someone in a project's @ picker, beyond their
	// right to comment there, such as Pilot only where AI is on and to those who may use it.
	Offered func(ctx context.Context, project string, asker uuid.UUID) bool
}

// Mention is a comment that mentions a bot.
type Mention struct {
	// Bot is the person the bot is.
	Bot     uuid.UUID
	Asker   Asker
	Project string
	Item    uuid.UUID
	Comment int64
	Text    string
}

// Asker is the person who wrote the comment, with their rights in kam.
type Asker struct {
	ID          uuid.UUID
	Email, Name string
	Role        string
	Permissions []string
	// Web is set when they wrote it in the web app, not through an app.
	Web bool
}

// Bots is the extension point of bots that integrations provide. Core's own bots, such as Pilot, are handed to core's
// bots service when it starts.
var Bots = extension.Point[Bot]{Name: "bot"}

// Registered are the bots that integrations provide, in the order they registered.
func Registered() []Bot {
	var all []Bot
	for _, one := range Bots.All() {
		all = append(all, one.Impl)
	}
	return all
}

// Keys are the keys of the bots that keep says yes to.
func Keys(all []Bot, keep func(Bot) bool) []string {
	keys := []string{}
	for _, one := range all {
		if keep(one) {
			keys = append(keys, one.Key)
		}
	}
	return keys
}
