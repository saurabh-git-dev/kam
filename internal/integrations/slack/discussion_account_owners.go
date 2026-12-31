package slack

import (
	"context"
	"errors"
	"log"

	"kam/internal/contracts/host"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Core keeps who wrote a message and who is in a channel by Slack account, and only Slack's own links say which
// person of kam an account is. Reading a channel rests on that, so core is told in the unit that links or unlinks.

func setAccountOwner(ctx context.Context, work host.Tx, team, member string, owner uuid.UUID) error {
	account := host.DiscussionPerson{Workspace: team, Key: member, Kind: host.DiscussionPersonKind}
	return work.Discussions().SetPerson(ctx, account, pgtype.UUID{Bytes: owner, Valid: true})
}

func unsetAccountOwner(ctx context.Context, work host.Tx, team, member string) error {
	account := host.DiscussionPerson{Workspace: team, Key: member, Kind: host.DiscussionPersonKind}
	return work.Discussions().SetPerson(ctx, account, pgtype.UUID{})
}

// accountOwnerRound tells core the owner of every linked account of the connected workspace again, so that an
// account linked before core kept them counts too.
func (h Service) accountOwnerRound(ctx context.Context) {
	var problem error
	err := h.plug.Host.InTx(ctx, func(work host.Tx) error {
		links, err := h.store.WithTx(work.Tx()).ListSlackAccountLinks(ctx)
		for _, link := range links {
			problem = errors.Join(problem, setAccountOwner(ctx, work, link.TeamID, link.SlackUserID, link.PersonID))
		}
		return errors.Join(err, problem)
	})
	if err != nil && ctx.Err() == nil {
		log.Printf("Telling whose the linked Slack accounts are failed: %v", err)
	}
	h.plug.Worked(ctx, workSlackOwners, "Telling whose the linked Slack accounts are", err)
}
