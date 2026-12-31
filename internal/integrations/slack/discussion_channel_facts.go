package slack

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
)

func channelFacts(p *provider.Plug) func(context.Context, string) (discussion.Channel, error) {
	h := NewService(p)
	return func(ctx context.Context, channel string) (discussion.Channel, error) {
		reader, err := h.reader(ctx)
		if err != nil {
			return discussion.Channel{}, err
		}
		return reader.channel(ctx, channel)
	}
}

// channel reads a channel as Slack has it now. kam's app reaches a channel while it is in it and the channel is not
// archived.
func (reader workspaceReader) channel(ctx context.Context, channel string) (discussion.Channel, error) {
	facts := discussion.Channel{Workspace: reader.team, Key: channel}
	var info struct {
		Channel struct {
			Name       string `json:"name"`
			IsMember   bool   `json:"is_member"`
			IsArchived bool   `json:"is_archived"`
		} `json:"channel"`
	}
	err := kit.Call(ctx, kit.Client, reader.token, http.MethodGet, "conversations.info?channel="+url.QueryEscape(channel), nil, &info)
	if errors.Is(err, kit.APIError("channel_not_found")) {
		facts.Unreachable = true
		return facts, nil
	}
	if err != nil {
		return discussion.Channel{}, err
	}
	facts.Name, facts.Unreachable = info.Channel.Name, !info.Channel.IsMember || info.Channel.IsArchived
	return facts, nil
}

func channelMembers(p *provider.Plug) func(context.Context, string) ([]host.DiscussionPerson, error) {
	h := NewService(p)
	return func(ctx context.Context, channel string) ([]host.DiscussionPerson, error) {
		reader, err := h.reader(ctx)
		if err != nil {
			return nil, err
		}
		return reader.members(ctx, channel)
	}
}

// members is everyone in a channel, with their names.
func (reader workspaceReader) members(ctx context.Context, channel string) ([]host.DiscussionPerson, error) {
	var ids []string
	params := url.Values{"channel": {channel}, "limit": {"1000"}}
	for {
		var page struct {
			Members  []string `json:"members"`
			Metadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := kit.Call(ctx, kit.Client, reader.token, http.MethodGet, "conversations.members?"+params.Encode(), nil, &page); err != nil {
			return nil, err
		}
		ids = append(ids, page.Members...)
		cursor := page.Metadata.NextCursor
		if cursor == "" || cursor == params.Get("cursor") {
			break
		}
		params.Set("cursor", cursor)
	}
	// One list of the workspace's members names them all; whoever it lacks is asked for alone.
	if err := slackMembers.fill(ctx, kit.Client, reader.token, reader.team); err != nil {
		return nil, err
	}
	members := make([]host.DiscussionPerson, 0, len(ids))
	for _, id := range ids {
		if kit.MemberID.MatchString(id) {
			members = append(members, reader.person(ctx, id))
		}
	}
	return members, nil
}

func placeLink(*provider.Plug) func(context.Context, host.DiscussionPlace) (string, error) {
	return func(_ context.Context, place host.DiscussionPlace) (string, error) {
		if !ChannelID.MatchString(place.Channel) || place.Thread != "" && !MessageTS.MatchString(place.Thread) || place.Message != "" && !MessageTS.MatchString(place.Message) {
			return "", errors.New("not a place in Slack")
		}
		source := ThreadSource{Channel: place.Channel, Thread: place.Thread}
		switch {
		case place.Message != "":
			return source.Link(place.Message), nil
		case place.Thread != "":
			return source.Link(place.Thread), nil
		}
		return "https://app.slack.com/archives/" + place.Channel, nil
	}
}
