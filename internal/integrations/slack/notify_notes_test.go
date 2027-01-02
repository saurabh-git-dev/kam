package slack

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/notification"
)

func TestNoteBlocks(t *testing.T) {
	for markdown, want := range map[string][]string{
		"":                        {"context", "section", "actions"},
		"Call **Ana**":            {"context", "section", "rich_text", "actions"},
		"First\n\n- one\n- two\n": {"context", "section", "rich_text", "actions"},
		// A full report of about 5,000 characters goes whole, over two blocks.
		strings.Repeat("- ATL-1 a line of work that goes on for a while\n", 100): {"context", "section", "rich_text", "rich_text", "actions"},
	} {
		var got []string
		for _, block := range noteBlocks("https://kam.example", notification.Note{Title: "Call", Path: "/inbox", Markdown: markdown}, time.Now()) {
			got = append(got, block["type"].(string))
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: top-level blocks %v, want %v", markdown, got, want)
		}
	}
}

func TestReminderNoteSaysWhatItIs(t *testing.T) {
	zone := time.FixedZone("Berlin", 3600)
	now := time.Date(2026, 12, 26, 13, 0, 0, 0, zone)
	note := notification.Note{Title: "Check the release", Path: "/pilot/chats/1", Markdown: "Go", SetAt: now.Add(-9 * time.Minute), Repeat: "one-time",
		Item: &notification.NoteItem{Key: "KAM-52", Title: "Release", State: "Review", StateIcon: "review", Path: "/projects/KAM?item=KAM-52"}}
	raw, _ := json.Marshal(noteBlocks("https://kam.example", note, now))
	for _, want := range []string{"⏰ *Reminder* · set today at 12:51 · one-time", "KAM-52 · Release", "👀 Review", "Open chat"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the direct message misses %q: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "written") || strings.Contains(string(raw), "Review now") {
		t.Errorf("a note delivered when it was written says it was written earlier: %s", raw)
	}
	note.WrittenAt = now.Add(-50 * time.Minute)
	late, _ := json.Marshal(noteBlocks("https://kam.example", note, now))
	for _, want := range []string{"one-time · written today at 12:10", "👀 Review now"} {
		if !strings.Contains(string(late), want) {
			t.Errorf("a snoozed note misses %q: %s", want, late)
		}
	}
	note.WrittenAt = time.Time{}
	if got := setWords(now.AddDate(0, 0, -1), now); got != "yesterday at 13:00" {
		t.Errorf("a day ago is %q", got)
	}
	if got := placeName(json.RawMessage(`{"channel":"C1","name":"general","thread":"1.000001"}`), true); got != "#general · thread" {
		t.Errorf("a thread is named %q", got)
	}
	if got := placeName(json.RawMessage(`{"channel":"C1","name":"general","thread":"1.000001"}`), false); got != "#general" {
		t.Errorf("the channel is named %q", got)
	}
	note.Mention = []string{"Alex Guest", "Sam"}
	thread, _ := json.Marshal(threadNoteBlocks("https://kam.example", note, threadPlace{Channel: "C1", People: map[string]string{"Alex Guest": "UALEX"}}, "UOWNER", now))
	for _, want := range []string{`\u003c@UOWNER\u003e \u003c@UALEX\u003e @Sam ⏰`, "KAM-52 · Release"} {
		if !strings.Contains(string(thread), want) {
			t.Errorf("the thread post misses %q: %s", want, thread)
		}
	}
	if strings.Contains(string(thread), "Open") || strings.Contains(string(thread), "/pilot") {
		t.Errorf("the thread post links to the person's own pages: %s", thread)
	}
}
