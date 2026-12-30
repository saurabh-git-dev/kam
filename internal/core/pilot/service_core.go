package pilot

import (
	"context"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/access"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Core is what pilot.Core answers the provider of a surface of kind.
func (s Service) Core(kind string) any { return surfaceCore{s, kind} }

var _ pilotpoint.Core = surfaceCore{}

type surfaceCore struct {
	s    Service
	kind string
}

func (c surfaceCore) Asker(ctx context.Context, id uuid.UUID) (pilotpoint.Asker, error) {
	person, err := c.s.Queries.Asker(ctx, id)
	return pilotpoint.Asker{ID: person.ID, Email: person.Email, Name: person.Name, Role: person.Role, Permissions: person.Permissions,
		MayAsk: err == nil && access.Can(person.Permissions, "pilot.use")}, err
}

func (c surfaceCore) Service() pilotpoint.Service { return c.s }

func (c surfaceCore) CountUse(ctx context.Context, tx pgx.Tx, outcome, action string) error {
	topics, names := []string{"conversation:" + c.kind}, []string{outcome}
	if action != "" {
		topics, names = append(topics, "request"), append(names, action)
	}
	q := c.s.Queries
	if tx != nil {
		q = q.WithTx(tx)
	}
	return q.CountUse(ctx, queries.CountUseParams{Topics: topics, Names: names})
}
