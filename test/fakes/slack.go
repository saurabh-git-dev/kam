package fakes

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Slack answers kam's calls to Slack's API as a workspace would: its channels, who is in them, and the messages kam
// posted and changed there. Set it up, then use Client as the client of kam's Slack library.
type Slack struct {
	Channels []SlackChannel
	// Fail is the error Slack answers a post or a change with, such as not_in_channel; "" for none.
	Fail string
	// Posts are the messages kam posted and changed, and Views the forms and views it opened, oldest first.
	Posts []SlackPost
	Views []string

	mu sync.Mutex
}

type SlackChannel struct {
	ID, Name string
	Private  bool
	// BotIn says that kam's app is in the channel; Members are the people in it.
	BotIn   bool
	Members []string
}

// SlackPost is a message kam posted (chat.postMessage) or changed in place (chat.update).
type SlackPost struct {
	Method, Channel, Thread, TS string
	// Body is what kam sent, as JSON.
	Body string
}

func (s *Slack) Client() *http.Client { return &http.Client{Transport: s} }

func (s *Slack) RoundTrip(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var raw []byte
	if req.Body != nil {
		raw, _ = io.ReadAll(req.Body)
	}
	query, method := req.URL.Query(), strings.TrimPrefix(req.URL.Path, "/api/")
	answer := map[string]any{"ok": true}
	switch method {
	case "users.info":
		answer["user"] = map[string]any{"id": query.Get("user")}
	case "users.conversations":
		answer["channels"] = s.conversations(query.Get("user"), query.Get("types"))
	case "conversations.info":
		answer = map[string]any{"ok": false, "error": "channel_not_found"}
		for _, one := range s.Channels {
			if one.ID == query.Get("channel") && (!one.Private || one.BotIn) {
				answer = map[string]any{"ok": true, "channel": map[string]any{"id": one.ID, "name": one.Name, "is_private": one.Private, "is_member": one.BotIn, "is_channel": true}}
			}
		}
	case "chat.postMessage", "chat.update":
		var sent struct {
			Channel string `json:"channel"`
			Thread  string `json:"thread_ts"`
			TS      string `json:"ts"`
		}
		_ = json.Unmarshal(raw, &sent)
		if s.Fail != "" {
			answer = map[string]any{"ok": false, "error": s.Fail}
			break
		}
		if method == "chat.postMessage" {
			sent.TS = fmt.Sprintf("1700000000.%06d", len(s.Posts)+1)
		}
		s.Posts = append(s.Posts, SlackPost{Method: method, Channel: sent.Channel, Thread: sent.Thread, TS: sent.TS, Body: string(raw)})
		answer["ts"] = sent.TS
	case "views.open":
		s.Views = append(s.Views, string(raw))
	}
	body, err := json.Marshal(answer)
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(string(body)))}, err
}

// conversations are the channels of a member, or of kam's app when no member is named, of the types asked for.
func (s *Slack) conversations(member, types string) []map[string]any {
	found := []map[string]any{}
	for _, one := range s.Channels {
		in := one.BotIn
		if member != "" {
			in = slices.Contains(one.Members, member)
		}
		kind := "public_channel"
		if one.Private {
			kind = "private_channel"
		}
		if in && strings.Contains(types, kind) {
			found = append(found, map[string]any{"id": one.ID, "name": one.Name, "is_private": one.Private})
		}
	}
	return found
}
