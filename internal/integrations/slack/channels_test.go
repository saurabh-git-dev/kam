package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeSlack func(*http.Request) (*http.Response, error)

func (f fakeSlack) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// A channel of thousands of people must not hide its threads, and a private one must still check who is in it.
func TestChannelMember(t *testing.T) {
	calls := map[string]int{}
	channels := map[string]string{"CPUB": `{"name":"general","is_private":false}`, "GPRIV": `{"name":"secret","is_private":true}`, "COTHER": `{"name":"guests","is_private":false}`}
	guests := map[string]bool{"UGUEST": true}
	own := map[string][]string{"UIN": {"GPRIV"}, "UGUEST": {"COTHER"}}
	client := &http.Client{Transport: fakeSlack(func(req *http.Request) (*http.Response, error) {
		calls[req.URL.Path]++
		query := req.URL.Query()
		var body string
		switch req.URL.Path {
		case "/api/conversations.info":
			body = `{"ok":false,"error":"channel_not_found"}`
			if one, ok := channels[query.Get("channel")]; ok {
				body = `{"ok":true,"channel":` + one + `}`
			}
		case "/api/conversations.members":
			// 5,000 members, 200 to a page: the old scan.
			page := 0
			fmt.Sscan(query.Get("cursor"), &page)
			members := make([]string, 200)
			for i := range members {
				members[i] = fmt.Sprintf("U%05d", page*200+i)
			}
			next := ""
			if page < 24 {
				next = fmt.Sprint(page + 1)
			}
			data, _ := json.Marshal(map[string]any{"ok": true, "members": members, "response_metadata": map[string]string{"next_cursor": next}})
			body = string(data)
		case "/api/users.info":
			body = fmt.Sprintf(`{"ok":true,"user":{"is_restricted":%t}}`, guests[query.Get("user")])
		case "/api/users.conversations":
			if !guests[query.Get("user")] && strings.Contains(query.Get("types"), "public") {
				t.Errorf("a member's public channels are not listed: %s", query.Get("types"))
			}
			list := []map[string]string{}
			for _, id := range own[query.Get("user")] {
				list = append(list, map[string]string{"id": id})
			}
			data, _ := json.Marshal(map[string]any{"ok": true, "channels": list})
			body = string(data)
		default:
			t.Errorf("unexpected call %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	ctx := context.Background()
	if !ChannelMember(ctx, client, "xoxb-a", "CPUB", "U99999") {
		t.Fatal("anyone in the workspace can open a public channel")
	}
	if calls["/api/conversations.members"] != 0 {
		t.Fatalf("a public channel is not scanned: %d pages", calls["/api/conversations.members"])
	}
	if !ChannelMember(ctx, client, "xoxb-a", "GPRIV", "UIN") || ChannelMember(ctx, client, "xoxb-a", "GPRIV", "UOUT") {
		t.Fatal("a private channel shows only to its members")
	}
	if ChannelMember(ctx, client, "xoxb-a", "CPUB", "UGUEST") || !ChannelMember(ctx, client, "xoxb-a", "COTHER", "UGUEST") {
		t.Fatal("a guest sees only the channels they were added to")
	}
	before := calls["/api/users.conversations"]
	for range 3 {
		ChannelMember(ctx, client, "xoxb-a", "GPRIV", "UIN")
	}
	if calls["/api/users.conversations"] != before {
		t.Fatal("a person's channels are kept briefly")
	}
	if ChannelMember(ctx, client, "xoxb-a", "CMISSING", "UIN") {
		t.Fatal("a channel Slack does not know is hidden")
	}
}
