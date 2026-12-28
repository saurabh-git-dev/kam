package pilot

import (
	"context"
	"errors"

	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Remembers says whether Pilot remembers for a person, such as for the memory tools of an agent they connected.
func (s Service) Remembers(ctx context.Context, person uuid.UUID) (bool, error) {
	on, err := s.Queries.MemoryOn(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return on.Remembers, err
}

// remember lets an answer use what Pilot remembers for the person, where the team and the person let it, and says
// where a new memory is learned. It gives the short list of the most recently used for the context.
func (s Service) remember(ctx context.Context, who *assistant.Caller, learned assistant.RememberedAt) (string, error) {
	on, err := s.Queries.MemoryOn(ctx, who.Person)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !on.Remembers {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	who.Remembers, who.Learned = true, learned
	rows, err := s.Queries.Memories(ctx, queries.MemoriesParams{Actor: who.Person, Max: 10})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "You remember nothing for this person yet. Remember something only when they ask you to.\n", nil
	}
	return "What you remember for this person, most recently used first. search_memories finds more:\n" + assistant.MemoryLines(rows) + assistant.MemoryRules, nil
}
