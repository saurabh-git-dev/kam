package slack

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
)

const (
	// historyCalls is how many times one page asks Slack at most.
	historyCalls = 4
	// slackWait is how long kam waits when Slack says it asks too often, for earlier messages or for a file.
	slackWait = time.Minute
)

// historyCursor is where reading a channel's earlier messages stands: the page of the channel's own messages that
// comes next, and the threads met so far whose replies are still to read.
type historyCursor struct {
	Channel string   `json:"c,omitempty"`
	Listed  bool     `json:"l,omitempty"`
	Threads []string `json:"t,omitempty"`
	Replies string   `json:"r,omitempty"`
}

func readHistoryCursor(cursor string, place host.DiscussionPlace) historyCursor {
	var at historyCursor
	if data, err := base64.RawURLEncoding.DecodeString(cursor); cursor != "" && err == nil && json.Unmarshal(data, &at) == nil {
		return at
	}
	if place.Thread != "" {
		// A thread is only its replies.
		return historyCursor{Listed: true, Threads: []string{place.Thread}}
	}
	return historyCursor{}
}

func (at historyCursor) done() bool { return at.Listed && len(at.Threads) == 0 }

func (at historyCursor) String() string {
	if at.done() {
		return ""
	}
	data, _ := json.Marshal(at)
	return base64.RawURLEncoding.EncodeToString(data)
}

func history(p *provider.Plug) func(context.Context, host.DiscussionPlace, time.Time, string) (discussion.Page, error) {
	h := NewService(p)
	return func(ctx context.Context, place host.DiscussionPlace, since time.Time, cursor string) (discussion.Page, error) {
		reader, err := h.reader(ctx)
		if err != nil {
			return discussion.Page{}, err
		}
		return reader.history(ctx, place, since, cursor)
	}
}

// history reads one page of the earlier messages of a channel, with the replies of its threads, or of one thread.
// It asks Slack a few times at most, and answers a wait when Slack says that is too often.
func (reader workspaceReader) history(ctx context.Context, place host.DiscussionPlace, since time.Time, cursor string) (discussion.Page, error) {
	at := readHistoryCursor(cursor, place)
	var page discussion.Page
	for calls := 0; calls < historyCalls && !at.done(); calls++ {
		var answer struct {
			Messages []slackMessage `json:"messages"`
			HasMore  bool           `json:"has_more"`
			Metadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		query := url.Values{"channel": {place.Channel}, "limit": {"200"}}
		method := "conversations.history"
		if replies := len(at.Threads) > 0; replies {
			method = "conversations.replies"
			query.Set("ts", at.Threads[0])
			if at.Replies != "" {
				query.Set("cursor", at.Replies)
			}
		} else {
			if !since.IsZero() {
				query.Set("oldest", strconv.FormatInt(since.Unix(), 10))
			}
			if at.Channel != "" {
				query.Set("cursor", at.Channel)
			}
		}
		err := kit.Call(ctx, kit.Client, reader.token, http.MethodGet, method+"?"+query.Encode(), nil, &answer)
		if kit.RateLimited(err) {
			page.Wait = slackWait
			break
		}
		var refused kit.APIError
		if errors.As(err, &refused) && (refused == "channel_not_found" || refused == "not_in_channel" || refused == "thread_not_found") {
			// There is nothing more to read where kam's app no longer is.
			at = historyCursor{Listed: true}
			break
		}
		if err != nil {
			return discussion.Page{}, err
		}
		more := ""
		if answer.HasMore {
			more = answer.Metadata.NextCursor
		}
		if method == "conversations.replies" {
			if at.Replies = more; more == "" {
				at.Threads = at.Threads[1:]
			}
		} else {
			at.Channel, at.Listed = more, more == ""
			for _, message := range answer.Messages {
				if message.ReplyCount > 0 && message.thread() == message.TS {
					at.Threads = append(at.Threads, message.TS)
				}
			}
		}
		for _, message := range answer.Messages {
			if message.written() {
				page.Messages = append(page.Messages, reader.message(ctx, message))
			}
		}
	}
	page.Cursor = at.String()
	return page, nil
}

// reader reads the connected workspace as kam's app. It is pgx.ErrNoRows while no workspace is connected.
func (h Service) reader(ctx context.Context) (workspaceReader, error) {
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		return workspaceReader{}, err
	}
	token, err := h.open(connection.SealedToken, TokenScope)
	return workspaceReader{team: connection.TeamID, bot: connection.BotID, token: string(token)}, err
}
