package slack

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	kit "kam/internal/libs/slack"
)

// ChannelMember checks current Slack access before kam shows even the thread's permalink. Anyone in the workspace
// can open a public channel, so only guests are checked there. A private channel is looked up among the person's own
// channels, which stays short however large the channel is.
func ChannelMember(ctx context.Context, client *http.Client, token, channel, user string) bool {
	_, visible := channelAccess(ctx, client, token, channel, user)
	return visible
}

func channelAccess(ctx context.Context, client *http.Client, token, channel, user string) (string, bool) {
	var info struct {
		Channel struct {
			Name      string `json:"name"`
			IsPrivate bool   `json:"is_private"`
			IsIM      bool   `json:"is_im"`
			IsMPIM    bool   `json:"is_mpim"`
		} `json:"channel"`
	}
	if err := kit.Call(ctx, client, token, http.MethodGet, "conversations.info?channel="+url.QueryEscape(channel), nil, &info); err != nil {
		return "", false
	}
	person, err := slackPeople.look(ctx, client, token, user)
	if err != nil {
		return "", false
	}
	public := !info.Channel.IsPrivate && !info.Channel.IsIM && !info.Channel.IsMPIM
	if public && !person.guest || person.channels[channel] {
		return info.Channel.Name, true
	}
	return "", false
}

// A person's channels are kept briefly, so one page with many threads asks Slack once. Someone removed from a
// channel loses the links within this time.
const slackPersonTTL = 30 * time.Second

type slackPerson struct {
	guest    bool
	channels map[string]bool
	at       time.Time
}

type slackPersonCache struct {
	sync.Mutex
	seen map[string]slackPerson
}

var slackPeople slackPersonCache

func (cache *slackPersonCache) look(ctx context.Context, client *http.Client, token, user string) (slackPerson, error) {
	// The client is part of the key, so tests that answer for Slack differently never share an answer.
	sum := sha256.Sum256([]byte(token))
	key := fmt.Sprintf("%p:%x:%s", client, sum, user)
	cache.Lock()
	person, ok := cache.seen[key]
	cache.Unlock()
	if ok && time.Since(person.at) < slackPersonTTL {
		return person, nil
	}
	person, err := fetchSlackPerson(ctx, client, token, user)
	if err != nil {
		return person, err
	}
	cache.Lock()
	defer cache.Unlock()
	if cache.seen == nil {
		cache.seen = map[string]slackPerson{}
	}
	for old, one := range cache.seen {
		if time.Since(one.at) >= slackPersonTTL {
			delete(cache.seen, old)
		}
	}
	cache.seen[key] = person
	return person, nil
}

func fetchSlackPerson(ctx context.Context, client *http.Client, token, user string) (slackPerson, error) {
	var profile struct {
		User struct {
			IsRestricted      bool `json:"is_restricted"`
			IsUltraRestricted bool `json:"is_ultra_restricted"`
		} `json:"user"`
	}
	if err := kit.Call(ctx, client, token, http.MethodGet, "users.info?"+url.Values{"user": {user}}.Encode(), nil, &profile); err != nil {
		return slackPerson{}, err
	}
	person := slackPerson{guest: profile.User.IsRestricted || profile.User.IsUltraRestricted, channels: map[string]bool{}, at: time.Now()}
	// A guest sees only the channels they were added to, public ones too.
	types := "private_channel"
	if person.guest {
		types = "public_channel,private_channel"
	}
	params := url.Values{"user": {user}, "types": {types}, "limit": {"200"}}
	for {
		var result struct {
			Channels []struct {
				ID string `json:"id"`
			} `json:"channels"`
			Metadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := kit.Call(ctx, client, token, http.MethodGet, "users.conversations?"+params.Encode(), nil, &result); err != nil {
			return slackPerson{}, err
		}
		for _, one := range result.Channels {
			person.channels[one.ID] = true
		}
		cursor := result.Metadata.NextCursor
		if cursor == "" || cursor == params.Get("cursor") {
			return person, nil
		}
		params.Set("cursor", cursor)
	}
}

// Channels remembers which channels one person can see while a request is answered.
type Channels struct {
	Ctx           context.Context
	Token, Member string
	seen          map[string]slackChannelView
}

type slackChannelView struct {
	name    string
	visible bool
}

func (channels *Channels) Look(channel string) (string, bool) {
	view, checked := channels.seen[channel]
	if !checked {
		view.name, view.visible = channelAccess(channels.Ctx, kit.Client, channels.Token, channel, channels.Member)
		if channels.seen == nil {
			channels.seen = map[string]slackChannelView{}
		}
		channels.seen[channel] = view
	}
	return view.name, view.visible
}

// Link opens a message in Slack. A reply also needs its thread, or Slack shows the channel without it.
func (source ThreadSource) Link(message string) string {
	address := "https://app.slack.com/archives/" + source.Channel + "/p" + strings.ReplaceAll(message, ".", "")
	if message != source.Thread {
		address += "?" + url.Values{"thread_ts": {source.Thread}, "cid": {source.Channel}}.Encode()
	}
	return address
}
