package discussions

import (
	"context"

	"kam/internal/contracts/host"
)

func (l links) Synced(context.Context, string, string) (bool, error) { return false, ErrNotBuilt }

func (l links) SaveMessages(context.Context, string, []host.DiscussionMessage) error {
	return ErrNotBuilt
}

func (l links) DeleteMessage(context.Context, string, string) error { return ErrNotBuilt }
