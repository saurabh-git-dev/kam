package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"kam/internal/contracts/host"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
)

// What Slack hands core of the channels and threads that kam syncs: a Slack message as a message of kam, and who
// wrote it. Core stores it, scrubbed, and decides who reads it.

// slackMessage is a message as Slack's events and history give it.
type slackMessage struct {
	Subtype    string `json:"subtype"`
	User       string `json:"user"`
	BotID      string `json:"bot_id"`
	Username   string `json:"username"`
	Text       string `json:"text"`
	TS         string `json:"ts"`
	Thread     string `json:"thread_ts"`
	ReplyCount int    `json:"reply_count"`
	BotProfile struct {
		Name string `json:"name"`
	} `json:"bot_profile"`
	Edited struct {
		TS string `json:"ts"`
	} `json:"edited"`
	Files []struct {
		Name string `json:"name"`
	} `json:"files"`
	Blocks slackBlocks `json:"blocks"`
}

// slackBlocks are the blocks of a message when every one of them is rich text, as of a message somebody typed. A
// message with any other block, such as an app's card, has none here: its text says all of it.
type slackBlocks []kit.RichText

func (blocks *slackBlocks) UnmarshalJSON(raw []byte) error {
	var all []json.RawMessage
	if json.Unmarshal(raw, &all) != nil {
		return nil
	}
	var rich slackBlocks
	for _, one := range all {
		var block kit.RichText
		if json.Unmarshal(one, &block) != nil || block.Type != "rich_text" {
			return nil
		}
		rich = append(rich, block)
	}
	*blocks = rich
	return nil
}

// written says whether the message is one somebody wrote. Slack's own notices, such as someone joining, are not.
func (m slackMessage) written() bool {
	switch m.Subtype {
	case "", "thread_broadcast", "file_share", "bot_message", "me_message":
		return MessageTS.MatchString(m.TS)
	}
	return false
}

// thread is the key of the message that started the message's thread, its own for that one.
func (m slackMessage) thread() string {
	if MessageTS.MatchString(m.Thread) {
		return m.Thread
	}
	return m.TS
}

// slackTime is the time of a Slack timestamp, or the zero time.
func slackTime(ts string) time.Time {
	seconds, micros, _ := strings.Cut(ts, ".")
	at, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil {
		return time.Time{}
	}
	part, _ := strconv.ParseInt(micros, 10, 64)
	return time.Unix(at, part*1000).UTC()
}

// workspaceReader reads a connected workspace with its bot token, as kam's own app whose bot ID is bot.
type workspaceReader struct {
	team, bot, token string
}

// message is a Slack message as kam stores it: Markdown, with the names of the people it mentions and of its files.
func (r workspaceReader) message(ctx context.Context, m slackMessage) host.DiscussionMessage {
	text := r.markdown(ctx, m)
	var files []string
	for _, file := range m.Files {
		if name := support.Cut(kit.OneLine(file.Name), 100); name != "" {
			files = append(files, markdownLiteral(name))
		}
	}
	if len(files) > 0 {
		label := "Files: "
		if len(files) == 1 {
			label = "File: "
		}
		text = strings.TrimPrefix(text+"\n\n"+label+strings.Join(files, ", "), "\n\n")
	}
	return host.DiscussionMessage{Key: m.TS, Thread: m.thread(), Author: r.author(ctx, m), Text: text, SentAt: slackTime(m.TS), EditedAt: slackTime(m.Edited.TS)}
}

var namedChannel = regexp.MustCompile(`<#([A-Z0-9]+)\|([^<>|]+)>`)

// markdown is the text of a message as Markdown: its rich text when it has some, else its markup. Someone it mentions
// is their name, never a person of kam.
func (r workspaceReader) markdown(ctx context.Context, m slackMessage) string {
	mention := func(member string) string {
		member, _, _ = strings.Cut(member, "|")
		return "@" + markdownLiteral(r.person(ctx, member).Name)
	}
	// Rich text names a channel by its ID only; the message's text has its name.
	names := map[string]string{}
	for _, found := range namedChannel.FindAllStringSubmatch(m.Text, -1) {
		names[found[1]] = html.UnescapeString(found[2])
	}
	var parts []string
	for _, block := range m.Blocks {
		nameChannels(block.Elements, names)
		if part := block.Markdown(mention); part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) > 0 {
		return strings.Join(parts, "\n\n")
	}
	return markdownOfMarkup(m.Text, mention)
}

// nameChannels puts the name of each channel that the rich text mentions in its place, where it is known.
func nameChannels(elements []kit.RichText, names map[string]string) {
	for i := range elements {
		if name := names[elements[i].Channel]; elements[i].Type == "channel" && name != "" {
			elements[i].Type, elements[i].Text = "text", "#"+name
		}
		nameChannels(elements[i].Elements, names)
	}
}

// author is who wrote a message: kam's own app, another app or bot by its bot ID, or a member.
func (r workspaceReader) author(ctx context.Context, m slackMessage) host.DiscussionPerson {
	switch {
	case m.BotID != "":
		app := host.DiscussionPerson{Workspace: r.team, Key: m.BotID, Kind: host.DiscussionAppKind, Name: m.Username}
		if app.Name == "" {
			app.Name = m.BotProfile.Name
		}
		if m.BotID == r.bot {
			app.Kind = host.DiscussionSelfKind
		}
		return app
	case kit.MemberID.MatchString(m.User):
		return r.person(ctx, m.User)
	}
	return host.DiscussionPerson{}
}

// person is a member of the workspace as core keeps them. A bot is known by its bot ID, as its messages name it.
// A member Slack does not tell the name of keeps the one core has.
func (r workspaceReader) person(ctx context.Context, user string) host.DiscussionPerson {
	person := host.DiscussionPerson{Workspace: r.team, Key: user, Kind: host.DiscussionPersonKind}
	member, err := slackMembers.look(ctx, kit.Client, r.token, r.team, user)
	if err != nil {
		return person
	}
	person.Name = member.name
	if member.bot != "" {
		person.Key, person.Kind = member.bot, host.DiscussionAppKind
		if member.bot == r.bot {
			person.Kind = host.DiscussionSelfKind
		}
	}
	return person
}

// The names of a workspace's members are kept for a while, so that a busy channel does not ask Slack for the same
// person with every message. The hourly member lists read them again.
const slackMemberTTL = 6 * time.Hour

type slackMember struct {
	name string
	// bot is the bot ID of a member that is an app's bot.
	bot string
	at  time.Time
}

type slackMemberCache struct {
	sync.Mutex
	seen map[string]slackMember
}

var slackMembers slackMemberCache

// key has the client in it, so tests that answer for Slack differently never share a name.
func (cache *slackMemberCache) key(client *http.Client, team, user string) string {
	return fmt.Sprintf("%p:%s:%s", client, team, user)
}

func (cache *slackMemberCache) look(ctx context.Context, client *http.Client, token, team, user string) (slackMember, error) {
	key := cache.key(client, team, user)
	cache.Lock()
	member, ok := cache.seen[key]
	cache.Unlock()
	if ok && time.Since(member.at) < slackMemberTTL {
		return member, nil
	}
	var answer struct {
		User slackUser `json:"user"`
	}
	if err := kit.Call(ctx, client, token, http.MethodGet, "users.info?"+url.Values{"user": {user}}.Encode(), nil, &answer); err != nil {
		return slackMember{}, err
	}
	return cache.save(key, answer.User), nil
}

type slackUser struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RealName string `json:"real_name"`
	IsBot    bool   `json:"is_bot"`
	Profile  struct {
		RealName    string `json:"real_name"`
		DisplayName string `json:"display_name"`
		BotID       string `json:"bot_id"`
	} `json:"profile"`
}

func (cache *slackMemberCache) save(key string, user slackUser) slackMember {
	member := slackMember{at: time.Now()}
	for _, name := range []string{user.RealName, user.Profile.RealName, user.Profile.DisplayName, user.Name} {
		if member.name == "" {
			member.name = support.Cut(kit.OneLine(name), 200)
		}
	}
	if user.IsBot {
		member.bot = user.Profile.BotID
	}
	cache.Lock()
	defer cache.Unlock()
	if cache.seen == nil {
		cache.seen = map[string]slackMember{}
	}
	cache.seen[key] = member
	return member
}

// fill reads every member of the workspace in a few calls, before the members of its channels are named one by one.
func (cache *slackMemberCache) fill(ctx context.Context, client *http.Client, token, team string) error {
	params := url.Values{"limit": {"200"}}
	for {
		var page struct {
			Members  []slackUser `json:"members"`
			Metadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := kit.Call(ctx, client, token, http.MethodGet, "users.list?"+params.Encode(), nil, &page); err != nil {
			return err
		}
		for _, user := range page.Members {
			cache.save(cache.key(client, team, user.ID), user)
		}
		cursor := page.Metadata.NextCursor
		if cursor == "" || cursor == params.Get("cursor") {
			return nil
		}
		params.Set("cursor", cursor)
	}
}
