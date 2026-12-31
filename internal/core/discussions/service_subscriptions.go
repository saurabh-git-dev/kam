package discussions

import (
	"context"

	"kam/internal/contracts/host"

	"github.com/google/uuid"
)

func (l actingLinks) Subscribe(context.Context, uuid.UUID, host.DiscussionPlace, bool) (bool, error) {
	if _, nobody := l.acting(); nobody != nil {
		return false, nobody
	}
	return false, ErrNotBuilt
}

func (l actingLinks) Unsubscribe(context.Context, uuid.UUID, host.DiscussionPlace) (bool, error) {
	if _, nobody := l.acting(); nobody != nil {
		return false, nobody
	}
	return false, ErrNotBuilt
}
