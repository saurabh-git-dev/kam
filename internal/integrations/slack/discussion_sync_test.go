package slack

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/host"
	kit "kam/internal/libs/slack"
)

// answerSlack makes Slack answer what the test says, and counts the calls of each method.
func answerSlack(t *testing.T, answer func(method string, req *http.Request) string) map[string]int {
	t.Helper()
	calls := map[string]int{}
	before := kit.Client
	t.Cleanup(func() { kit.Client = before })
	kit.Client = &http.Client{Transport: fakeSlack(func(req *http.Request) (*http.Response, error) {
		method := strings.TrimPrefix(req.URL.Path, "/api/")
		calls[method]++
		body := answer(method, req)
		if body == "429" {
			return &http.Response{StatusCode: http.StatusTooManyRequests, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	return calls
}

func users(method string, req *http.Request) string {
	if method != "users.info" {
		return `{"ok":false,"error":"unknown_method"}`
	}
	switch req.URL.Query().Get("user") {
	case "U111":
		return `{"ok":true,"user":{"id":"U111","real_name":"Meera Nair"}}`
	case "UBOT":
		return `{"ok":true,"user":{"id":"UBOT","real_name":"Deploy Bot","is_bot":true,"profile":{"bot_id":"BDEPLOY"}}}`
	case "UKAM":
		return `{"ok":true,"user":{"id":"UKAM","real_name":"kam","is_bot":true,"profile":{"bot_id":"BKAM"}}}`
	}
	return `{"ok":false,"error":"user_not_found"}`
}

// Which events are a channel's, and what each kind of message event asks core to do.
func TestChannelEvents(t *testing.T) {
	for kind, want := range map[[2]string]bool{
		{"message", "channel"}: true, {"message", "group"}: true, {"message", "im"}: false, {"message", "mpim"}: false,
		{"app_mention", ""}: false, {"reaction_added", ""}: false, {"member_joined_channel", "C"}: true, {"member_left_channel", ""}: true,
	} {
		if ofChannel(kind[0], kind[1]) != want {
			t.Errorf("%v is a channel's event: want %t", kind, want)
		}
	}
	for name, test := range map[string]struct {
		event                string
		save, remove, thread string
	}{
		"a message":            {`{"ts":"100.000001","text":"hi","user":"U111"}`, "100.000001", "", "100.000001"},
		"a reply":              {`{"ts":"100.000002","thread_ts":"100.000001","text":"hi"}`, "100.000002", "", "100.000001"},
		"a reply also sent on": {`{"subtype":"thread_broadcast","ts":"100.000003","thread_ts":"100.000001"}`, "100.000003", "", "100.000001"},
		"a file":               {`{"subtype":"file_share","ts":"100.000004"}`, "100.000004", "", "100.000004"},
		"a bot":                {`{"subtype":"bot_message","ts":"100.000005","bot_id":"B1"}`, "100.000005", "", "100.000005"},
		"a /me":                {`{"subtype":"me_message","ts":"100.000006"}`, "100.000006", "", "100.000006"},
		"someone joined":       {`{"subtype":"channel_join","ts":"100.000007"}`, "", "", ""},
		"a new topic":          {`{"subtype":"channel_topic","ts":"100.000008"}`, "", "", ""},
		"no timestamp":         {`{"text":"hi"}`, "", "", ""},
		"an edit":              {`{"subtype":"message_changed","ts":"200.000001","message":{"ts":"100.000002","thread_ts":"100.000001","text":"new","edited":{"ts":"200.000000"}}}`, "100.000002", "", "100.000001"},
		"an edit of a notice":  {`{"subtype":"message_changed","message":{"subtype":"channel_join","ts":"100.000007"}}`, "", "", ""},
		"an edit of nothing":   {`{"subtype":"message_changed"}`, "", "", ""},
		"a deleted parent":     {`{"subtype":"message_changed","message":{"subtype":"tombstone","ts":"100.000001","thread_ts":"100.000001"}}`, "", "100.000001", "100.000001"},
		"a delete":             {`{"subtype":"message_deleted","deleted_ts":"100.000002","previous_message":{"ts":"100.000002","thread_ts":"100.000001"}}`, "", "100.000002", "100.000001"},
		"a delete of nothing":  {`{"subtype":"message_deleted"}`, "", "", ""},
	} {
		var event channelEvent
		if err := json.Unmarshal([]byte(test.event), &event); err != nil {
			t.Fatal(err)
		}
		change := event.change()
		saved := ""
		if change.save != nil {
			saved = change.save.TS
		}
		if saved != test.save || change.delete != test.remove || change.thread != test.thread {
			t.Errorf("%s: saves %q, deletes %q, in thread %q", name, saved, change.delete, change.thread)
		}
	}
}

// A Slack message becomes Markdown, with its files beside it, and its author a person, an app or kam's own app.
func TestDiscussionMessage(t *testing.T) {
	calls := answerSlack(t, users)
	reader := workspaceReader{team: "T1", bot: "BKAM", token: "xoxb-test"}
	read := func(raw string) host.DiscussionMessage {
		t.Helper()
		var m slackMessage
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatal(err)
		}
		return reader.message(t.Context(), m)
	}
	got := read(`{"ts":"1700000000.000200","thread_ts":"1700000000.000100","user":"U111","text":"*Done* <@U111>, see <https://example.test|the page> &amp; <#C1|general>","edited":{"ts":"1700000060.000000"},"files":[{"id":"F0001","name":"release  notes.pdf","size":12,"mimetype":"application/pdf","mode":"hosted"},{"id":"F0002","title":"Board","mode":"external"},{"id":"bad id","name":"b.png"},{"id":"F0003","mode":"tombstone"}]}`)
	want := host.DiscussionMessage{Key: "1700000000.000200", Thread: "1700000000.000100", Text: "**Done** @Meera Nair, see [the page](https://example.test) & #general",
		Author: host.DiscussionPerson{Workspace: "T1", Key: "U111", Kind: host.DiscussionPersonKind, Name: "Meera Nair"},
		SentAt: time.Unix(1700000000, 200000).UTC(), EditedAt: time.Unix(1700000060, 0).UTC(),
		Files: []host.DiscussionFile{{Key: "F0001", Name: "release  notes.pdf", Size: 12, MediaType: "application/pdf"}, {Key: "F0002", Name: "Board", Gone: true}, {Key: "F0003", Gone: true}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	if calls["users.info"] != 1 {
		t.Fatalf("a member's name is asked for once: %d", calls["users.info"])
	}
	if got := read(`{"ts":"1700000000.000300","files":[{"id":"F0001","name":"a.txt"}]}`); got.Text != "" || len(got.Files) != 1 || got.Thread != got.Key || !got.EditedAt.IsZero() || got.Author.Key != "" {
		t.Fatalf("a file alone: %+v", got)
	}
	for raw, author := range map[string]host.DiscussionPerson{
		`{"ts":"1.000001","bot_id":"BDEPLOY","username":"Deploy Bot","user":"UBOT"}`: {Workspace: "T1", Key: "BDEPLOY", Kind: host.DiscussionAppKind, Name: "Deploy Bot"},
		`{"ts":"1.000002","bot_id":"BOTHER","bot_profile":{"name":"Other"}}`:         {Workspace: "T1", Key: "BOTHER", Kind: host.DiscussionAppKind, Name: "Other"},
		`{"ts":"1.000003","bot_id":"BKAM","bot_profile":{"name":"kam"}}`:             {Workspace: "T1", Key: "BKAM", Kind: host.DiscussionSelfKind, Name: "kam"},
		`{"ts":"1.000004","user":"UGONE"}`:                                           {Workspace: "T1", Key: "UGONE", Kind: host.DiscussionPersonKind},
	} {
		if got := read(raw).Author; got != author {
			t.Errorf("%s: author %+v, want %+v", raw, got, author)
		}
	}
	// A bot that is a member is the same account as the one that writes its messages.
	if got := reader.person(t.Context(), "UBOT"); got.Key != "BDEPLOY" || got.Kind != host.DiscussionAppKind {
		t.Errorf("a bot member: %+v", got)
	}
	if got := reader.person(t.Context(), "UKAM"); got.Key != "BKAM" || got.Kind != host.DiscussionSelfKind {
		t.Errorf("kam's own bot as a member: %+v", got)
	}
}

// A page of history asks Slack four times at most, reads the replies of the threads it meets, and waits when told to.
func TestHistory(t *testing.T) {
	limited, gone := false, false
	var asked []string
	calls := answerSlack(t, func(method string, req *http.Request) string {
		query := req.URL.Query()
		asked = append(asked, method+" "+query.Get("ts")+" "+query.Get("cursor")+" "+query.Get("oldest"))
		switch {
		case method == "users.info":
			return users(method, req)
		case gone:
			return `{"ok":false,"error":"not_in_channel"}`
		case limited:
			return "429"
		case method == "conversations.history" && query.Get("cursor") == "":
			return `{"ok":true,"has_more":true,"response_metadata":{"next_cursor":"h2"},"messages":[
 {"ts":"500.000000","user":"U111","text":"newest"},{"ts":"400.000000","thread_ts":"400.000000","reply_count":2,"user":"U111","text":"a thread"},
 {"ts":"300.000000","subtype":"channel_join","text":"joined"},{"ts":"200.000000","thread_ts":"200.000000","reply_count":1,"text":"another thread"}]}`
		case method == "conversations.history":
			return `{"ok":true,"messages":[{"ts":"100.000000","user":"U111","text":"oldest"}]}`
		case query.Get("ts") == "400.000000" && query.Get("cursor") == "":
			return `{"ok":true,"has_more":true,"response_metadata":{"next_cursor":"r2"},"messages":[{"ts":"400.000000","thread_ts":"400.000000","text":"a thread"},{"ts":"400.000001","thread_ts":"400.000000","text":"reply one"}]}`
		case query.Get("ts") == "400.000000":
			return `{"ok":true,"messages":[{"ts":"400.000002","thread_ts":"400.000000","text":"reply two"}]}`
		}
		return `{"ok":true,"messages":[{"ts":"200.000000","thread_ts":"200.000000","text":"another thread"},{"ts":"200.000001","thread_ts":"200.000000","text":"its reply"}]}`
	})
	reader := workspaceReader{team: "T1", bot: "BKAM", token: "xoxb-test"}
	channel := host.DiscussionPlace{Channel: "C1"}
	since := time.Unix(50, 0)
	texts := func(messages []host.DiscussionMessage) string {
		var all []string
		for _, one := range messages {
			all = append(all, one.Text)
		}
		return strings.Join(all, "|")
	}
	slackCalls := func() int { return calls["conversations.history"] + calls["conversations.replies"] }

	first, err := reader.history(t.Context(), channel, since, "")
	if err != nil || slackCalls() != 4 || first.Cursor == "" || first.Wait != 0 {
		t.Fatalf("the first page asks four times and has more: %v, %d calls, %+v", err, slackCalls(), first)
	}
	if got := texts(first.Messages); got != "newest|a thread|another thread|a thread|reply one|reply two|another thread|its reply" {
		t.Fatalf("the first page: %s", got)
	}
	if asked[0] != "conversations.history   50" {
		t.Fatalf("the channel is read from since: %q", asked[0])
	}
	// Slack says it is asked too often: the page says to wait, and goes on where it was.
	limited = true
	waiting, err := reader.history(t.Context(), channel, since, first.Cursor)
	if err != nil || waiting.Wait != slackWait || waiting.Cursor != first.Cursor || len(waiting.Messages) != 0 {
		t.Fatalf("a wait keeps the cursor: %v %+v", err, waiting)
	}
	limited = false
	last, err := reader.history(t.Context(), channel, since, first.Cursor)
	if err != nil || last.Cursor != "" || texts(last.Messages) != "oldest" {
		t.Fatalf("the last page ends the reading: %v %+v", err, last)
	}

	// One thread is only its replies, from its start.
	before := slackCalls()
	thread, err := reader.history(t.Context(), host.DiscussionPlace{Channel: "C1", Thread: "200.000000"}, time.Time{}, "")
	if err != nil || thread.Cursor != "" || texts(thread.Messages) != "another thread|its reply" || slackCalls() != before+1 || calls["conversations.replies"] != 4 {
		t.Fatalf("a thread: %v %+v", err, thread)
	}
	// Where kam's app no longer is, there is nothing more to read.
	gone = true
	if page, err := reader.history(t.Context(), channel, since, first.Cursor); err != nil || page.Cursor != "" || len(page.Messages) != 0 {
		t.Fatalf("a channel the app left ends the reading: %v %+v", err, page)
	}
}

// A channel's name, reach and members, and the addresses of places.
func TestChannelFacts(t *testing.T) {
	calls := answerSlack(t, func(method string, req *http.Request) string {
		query := req.URL.Query()
		switch method {
		case "conversations.info":
			switch query.Get("channel") {
			case "CIN":
				return `{"ok":true,"channel":{"name":"planning","is_member":true}}`
			case "COUT":
				return `{"ok":true,"channel":{"name":"random","is_member":false}}`
			case "COLD":
				return `{"ok":true,"channel":{"name":"old","is_member":true,"is_archived":true}}`
			}
			return `{"ok":false,"error":"channel_not_found"}`
		case "conversations.members":
			if query.Get("cursor") == "" {
				return `{"ok":true,"members":["U111","UBOT"],"response_metadata":{"next_cursor":"m2"}}`
			}
			return `{"ok":true,"members":["UKAM","UNEW"]}`
		case "users.list":
			return `{"ok":true,"members":[{"id":"U111","real_name":"Meera Nair"},{"id":"UBOT","real_name":"Deploy Bot","is_bot":true,"profile":{"bot_id":"BDEPLOY"}},{"id":"UKAM","name":"kam","is_bot":true,"profile":{"bot_id":"BKAM"}}]}`
		}
		return users(method, req)
	})
	reader := workspaceReader{team: "T1", bot: "BKAM", token: "xoxb-test"}
	for channel, want := range map[string][2]any{"CIN": {"planning", false}, "COUT": {"random", true}, "COLD": {"old", true}, "CGONE": {"", true}} {
		got, err := reader.channel(t.Context(), channel)
		if err != nil || got.Workspace != "T1" || got.Key != channel || got.Name != want[0] || got.Unreachable != want[1] {
			t.Errorf("%s: %v %+v", channel, err, got)
		}
	}
	members, err := reader.members(t.Context(), "CIN")
	want := []host.DiscussionPerson{
		{Workspace: "T1", Key: "U111", Kind: host.DiscussionPersonKind, Name: "Meera Nair"},
		{Workspace: "T1", Key: "BDEPLOY", Kind: host.DiscussionAppKind, Name: "Deploy Bot"},
		{Workspace: "T1", Key: "BKAM", Kind: host.DiscussionSelfKind, Name: "kam"},
		{Workspace: "T1", Key: "UNEW", Kind: host.DiscussionPersonKind},
	}
	if err != nil || len(members) != len(want) {
		t.Fatalf("members: %v %+v", err, members)
	}
	for i := range want {
		if members[i] != want[i] {
			t.Errorf("member %d: %+v, want %+v", i, members[i], want[i])
		}
	}
	// One list names the members; only who it lacks is asked for alone.
	if calls["users.list"] != 1 || calls["users.info"] != 1 || calls["conversations.members"] != 2 {
		t.Errorf("calls: %v", calls)
	}

	link := placeLink(nil)
	for place, want := range map[host.DiscussionPlace]string{
		{Channel: "C123"}: "https://app.slack.com/archives/C123",
		{Channel: "C123", Thread: "1700000000.000100"}:                               "https://app.slack.com/archives/C123/p1700000000000100",
		{Channel: "C123", Thread: "1700000000.000100", Message: "1700000000.000200"}: "https://app.slack.com/archives/C123/p1700000000000200?cid=C123&thread_ts=1700000000.000100",
		{Channel: "nope"}:                 "",
		{Channel: "C123", Thread: "nope"}: "",
	} {
		if got, _ := link(t.Context(), place); got != want {
			t.Errorf("%+v: %q, want %q", place, got, want)
		}
	}
}
