package discussions

import (
	"context"
	"errors"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (l links) AddMember(ctx context.Context, channel string, member host.DiscussionPerson) error {
	q := l.s.queries(l.tx)
	id, err := q.GetProviderChannel(ctx, queries.GetProviderChannelParams{Provider: l.kind, Channel: channel})
	if errors.Is(err, pgx.ErrNoRows) || member.Key == "" {
		return nil
	}
	if err != nil {
		return err
	}
	if err := upsertPeople(ctx, q, l.kind, []host.DiscussionPerson{member}); err != nil {
		return err
	}
	return q.AddProviderMembers(ctx, queries.AddProviderMembersParams{ChannelID: id, Provider: l.kind, Workspaces: []string{member.Workspace}, Keys: []string{member.Key}})
}

func (l links) RemoveMember(ctx context.Context, channel string, member host.DiscussionPerson) error {
	q := l.s.queries(l.tx)
	id, err := q.GetProviderChannel(ctx, queries.GetProviderChannelParams{Provider: l.kind, Channel: channel})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return q.RemoveProviderMember(ctx, queries.RemoveProviderMemberParams{ChannelID: id, Provider: l.kind, Workspace: member.Workspace, Key: member.Key})
}

func (l links) SetMembers(ctx context.Context, channel string, members []host.DiscussionPerson) error {
	id, err := l.s.queries(l.tx).GetProviderChannel(ctx, queries.GetProviderChannelParams{Provider: l.kind, Channel: channel})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if l.tx != nil {
		return setMembers(ctx, l.s.Queries.WithTx(l.tx), l.kind, id, members)
	}
	return l.s.Tx(ctx, func(tx pgx.Tx) error { return setMembers(ctx, l.s.Queries.WithTx(tx), l.kind, id, members) })
}

// setMembers replaces the members the provider of kind reported for a channel with its full list, which confirms it.
func setMembers(ctx context.Context, q *queries.Queries, kind string, channel uuid.UUID, members []host.DiscussionPerson) error {
	if err := upsertPeople(ctx, q, kind, members); err != nil {
		return err
	}
	workspaces, keys := make([]string, 0, len(members)), make([]string, 0, len(members))
	for _, member := range members {
		if member.Key != "" {
			workspaces, keys = append(workspaces, member.Workspace), append(keys, member.Key)
		}
	}
	if err := q.RemoveAbsentProviderMembers(ctx, queries.RemoveAbsentProviderMembersParams{ChannelID: channel, Provider: kind, Workspaces: workspaces, Keys: keys}); err != nil {
		return err
	}
	if err := q.AddProviderMembers(ctx, queries.AddProviderMembersParams{ChannelID: channel, Provider: kind, Workspaces: workspaces, Keys: keys}); err != nil {
		return err
	}
	return q.SetMembersConfirmed(ctx, channel)
}

// upsertPeople makes the accounts of the provider of kind that are seen for the first time, and takes the names and
// kinds the provider gives now. An account named twice counts once.
func upsertPeople(ctx context.Context, q *queries.Queries, kind string, people []host.DiscussionPerson) error {
	upsert := queries.UpsertDiscussionPeopleParams{Provider: kind}
	seen := map[[2]string]bool{}
	for _, person := range people {
		at := [2]string{person.Workspace, person.Key}
		if person.Key == "" || seen[at] {
			continue
		}
		seen[at] = true
		upsert.Workspaces = append(upsert.Workspaces, person.Workspace)
		upsert.Keys = append(upsert.Keys, person.Key)
		upsert.Kinds = append(upsert.Kinds, personKind(person.Kind))
		upsert.Names = append(upsert.Names, person.Name)
	}
	if len(upsert.Keys) == 0 {
		return nil
	}
	return q.UpsertDiscussionPeople(ctx, upsert)
}

func personKind(kind string) string {
	if kind == host.DiscussionAppKind || kind == host.DiscussionSelfKind {
		return kind
	}
	return host.DiscussionPersonKind
}

func (l links) SetPerson(ctx context.Context, account host.DiscussionPerson, owner pgtype.UUID) error {
	q := l.s.queries(l.tx)
	if !owner.Valid {
		return q.UnsetDiscussionPersonOwner(ctx, queries.UnsetDiscussionPersonOwnerParams{Provider: l.kind, Workspace: account.Workspace, Key: account.Key})
	}
	if err := q.UnsetOtherAccountsOfPerson(ctx, queries.UnsetOtherAccountsOfPersonParams{Provider: l.kind, PersonID: owner.Bytes, Workspace: account.Workspace, Key: account.Key}); err != nil {
		return err
	}
	return q.SetDiscussionPersonOwner(ctx, queries.SetDiscussionPersonOwnerParams{Provider: l.kind, Workspace: account.Workspace, Key: account.Key,
		Kind: personKind(account.Kind), Name: account.Name, PersonID: owner.Bytes})
}
