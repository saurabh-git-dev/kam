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

// Slack answers kam's calls to Slack's API as a workspace would: its channels, who is in them, the files of its
// messages, and the messages kam posted and changed there. Set it up, then use Client as the client of kam's Slack
// library.
type Slack struct {
	Channels []SlackChannel
	Files    []SlackFile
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

// SlackFile is a file in Slack. Its content is at url_private_download, for kam's app only.
type SlackFile struct {
	ID, Name, MimeType, Content string
	// Mode is Slack's, such as tombstone for a deleted file; "" for hosted.
	Mode string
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
	if req.URL.Host == "files.slack.com" {
		return s.download(req), nil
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
	case "files.info":
		answer = map[string]any{"ok": false, "error": "file_not_found"}
		for _, one := range s.Files {
			if one.ID == query.Get("file") {
				answer = map[string]any{"ok": true, "file": one.Shared()}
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

// Shared is the file as Slack names it in a message and in files.info.
func (f SlackFile) Shared() map[string]any {
	file := map[string]any{"id": f.ID, "name": f.Name, "mimetype": f.MimeType, "size": len(f.Content), "mode": f.Mode}
	if f.Mode == "" {
		file["mode"], file["url_private_download"] = "hosted", "https://files.slack.com/files-pri/T123-"+f.ID+"/download/"+f.ID
	}
	return file
}

// download gives a file to who sends a token, and Slack's sign-in page to anyone else, as Slack does.
func (s *Slack) download(req *http.Request) *http.Response {
	kind, content := "text/html", "<html>Sign in to Slack</html>"
	for _, one := range s.Files {
		if strings.HasSuffix(req.URL.Path, "/"+one.ID) && strings.HasPrefix(req.Header.Get("Authorization"), "Bearer xoxb-") {
			kind, content = one.MimeType, one.Content
		}
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(content))}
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
