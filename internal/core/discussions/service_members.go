package discussions

import (
	"context"

	"kam/internal/contracts/host"

	"github.com/jackc/pgx/v5/pgtype"
)

func (l links) AddMember(context.Context, string, host.DiscussionPerson) error { return ErrNotBuilt }

func (l links) RemoveMember(context.Context, string, host.DiscussionPerson) error {
	return ErrNotBuilt
}

func (l links) SetMembers(context.Context, string, []host.DiscussionPerson) error {
	return ErrNotBuilt
}

func (l links) SetPerson(context.Context, host.DiscussionPerson, pgtype.UUID) error {
	return ErrNotBuilt
}
