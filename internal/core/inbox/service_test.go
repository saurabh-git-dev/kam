package inbox

import (
	"testing"
	"time"
)

func TestCursor(t *testing.T) {
	at := time.Date(2026, 12, 31, 10, 4, 5, 123456000, time.FixedZone("x", 3600))
	gotAt, gotID, err := readCursor(cursorOf(at, 42))
	if err != nil || !gotAt.Time.Equal(at) || *gotID != 42 {
		t.Fatal(gotAt, gotID, err)
	}
	if at, id, err := readCursor(""); err != nil || at.Valid || id != nil {
		t.Fatal("no cursor is the first page")
	}
	for _, bad := range []string{"x", "eA", cursorOf(at, 1) + "A", "MjAyNgEx"} {
		if _, _, err := readCursor(bad); err != ErrBadCursor {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestChangeText(t *testing.T) {
	for _, c := range []struct {
		d    ItemEntryDetail
		want string
	}{
		{ItemEntryDetail{ActorName: "Sam", Field: "state", OldValue: "Todo", NewValue: "Done"}, "Sam changed state from Todo to Done"},
		{ItemEntryDetail{ActorName: "Robin", Field: "comment", NewValue: "see\n@you", Mentioned: true}, "Robin commented: see @you (mentions them)"},
		{ItemEntryDetail{ActorName: "Robin", Field: "comment", NewValue: "yes", Reply: true}, "Robin replied: yes"},
		{ItemEntryDetail{ActorName: "Kai", Field: "assignee", NewValue: "you"}, "Kai set assignee to you"},
		{ItemEntryDetail{ActorName: "Ann", Field: "reaction", Reaction: "👍", NewValue: "my text"}, "Ann reacted 👍 to your comment"},
	} {
		if got := ChangeText(c.d); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestItemLink(t *testing.T) {
	if got := itemLink(ItemEntryDetail{ProjectKey: "ATL", Number: 3, Field: "state"}); got != "/projects/ATL?item=ATL-3" {
		t.Fatal(got)
	}
	if got := itemLink(ItemEntryDetail{ProjectKey: "ATL", Number: 3, Field: "reaction", CommentID: 9}); got != "/projects/ATL?item=ATL-3&tab=comments#comment-9" {
		t.Fatal(got)
	}
}
