package externalconversation

import (
	"context"

	"kam/internal/contracts/provider"
)

// Reactor is a provider that passes on a reaction made in kam to the messages of the comment in its service, when
// there are any. Core asks every registered provider that is one, with its Plug, after the change is saved.
type Reactor interface {
	Reacted(ctx context.Context, p *provider.Plug, reaction Reaction) error
}

type Reaction struct {
	Comment int64
	// Emoji is its characters, or :name: for one that the service named and kam has no character for.
	Emoji string
	Added bool
	// MadeHere counts the reactions with this emoji on the comment that people made in kam, after this change, so
	// the service's copy goes only when none is left.
	MadeHere int
}
