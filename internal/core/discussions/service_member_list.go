package discussions

import (
	"context"
	"time"

	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
)

// Member is someone who may read a channel: a member at its provider, a person added in kam, or both.
type Member struct {
	Name         string     `json:"name"`
	Kind         string     `json:"kind" enum:"person,app,self"`
	PersonID     *uuid.UUID `json:"personId" nullable:"true" doc:"The person of kam; null for an account of the provider that is linked to nobody."`
	FromProvider bool       `json:"fromProvider" doc:"A member of the channel at its provider."`
	AddedID      *int64     `json:"addedId" nullable:"true" doc:"Names the membership added in kam, to remove it."`
	AddedBy      string     `json:"addedBy" doc:"Who added them in kam."`
	AddedAt      *time.Time `json:"addedAt" nullable:"true"`
}

// Members are the members of a channel, for one of them or for who manages discussions; ErrNotFound for anyone else.
func (s Service) Members(ctx context.Context, person, channel uuid.UUID) ([]Member, error) {
	if _, err := s.Channel(ctx, person, channel); err != nil {
		return nil, err
	}
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.Queries.ListChannelMembers(ctx, queries.ListChannelMembersParams{ChannelID: channel, Actor: person, Connected: connected})
	if err != nil {
		return nil, err
	}
	members := []Member{}
	// Someone who is a member at the provider and was added in kam too shows once.
	byPerson := map[uuid.UUID]int{}
	for _, row := range rows {
		at := len(members)
		if known, ok := byPerson[row.PersonID.Bytes]; ok && row.PersonID.Valid {
			at = known
		} else {
			member := Member{Name: row.Name, Kind: row.Kind}
			if row.PersonID.Valid {
				id := uuid.UUID(row.PersonID.Bytes)
				member.PersonID, byPerson[id] = &id, at
			}
			members = append(members, member)
		}
		if row.AddedHere {
			id, added := row.ID, row.AddedAt.Time.UTC()
			members[at].AddedID, members[at].AddedBy, members[at].AddedAt = &id, row.AddedBy, &added
		} else {
			members[at].FromProvider = true
		}
	}
	return members, nil
}

// AddMember lets a person of kam read a channel, by someone who manages discussions. Nobody at the provider is told.
func (s Service) AddMember(ctx context.Context, actor, channel, person uuid.UUID) error {
	added, err := s.Queries.AddChannelMember(ctx, queries.AddChannelMemberParams{Actor: actor, ChannelID: channel, PersonID: person})
	if err == nil && added == 0 {
		return ErrNotFound
	}
	return err
}

// RemoveMember takes back what AddMember gave. A member at the provider is not removed here.
func (s Service) RemoveMember(ctx context.Context, actor, channel uuid.UUID, member int64) error {
	removed, err := s.Queries.RemoveChannelMember(ctx, queries.RemoveChannelMemberParams{Actor: actor, ChannelID: channel, MemberID: member})
	if err == nil && removed == 0 {
		return ErrNotFound
	}
	return err
}

// readable says which of the channels the person reads as a member of them. Every query that shows something of a
// channel holds the same rule; what cannot hold it in its own query asks here.
func (s Service) readable(ctx context.Context, person uuid.UUID, channels []uuid.UUID) (map[uuid.UUID]bool, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, err
	}
	ids, err := s.Queries.ListReadableChannels(ctx, queries.ListReadableChannelsParams{Actor: person, Connected: connected, ChannelIds: channels})
	yes := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		yes[id] = true
	}
	return yes, err
}
