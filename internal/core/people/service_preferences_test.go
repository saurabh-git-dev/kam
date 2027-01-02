package people

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMergePreferences(t *testing.T) {
	yes := true
	current := Preferences{Appearance: &Appearance{Theme: "dark", Density: "compact"}, Keyboard: &Keyboard{Keys: map[string][]string{"board.next": {"j"}}}}
	change := Preferences{Appearance: &Appearance{TextSize: "large", ReduceMotion: &yes}, Keyboard: &Keyboard{Keys: map[string][]string{"board.prev": {"k"}}}}
	merged, err := MergePreferences(current, change, []string{"appearance.density"})
	if err != nil {
		t.Fatal(err)
	}
	a := merged.Appearance
	if a.Theme != "dark" || a.TextSize != "large" || a.Density != "" || a.ReduceMotion == nil || !*a.ReduceMotion {
		t.Errorf("appearance = %+v, want dark and large kept, density reset, motion reduced", *a)
	}
	if len(merged.Keyboard.Keys) != 2 {
		t.Errorf("keys = %v, want both commands", merged.Keyboard.Keys)
	}
	if merged, _ = MergePreferences(merged, Preferences{}, []string{"keyboard"}); merged.Keyboard != nil {
		t.Errorf("a reset part stayed: %+v", merged.Keyboard)
	}
}

func TestEffectivePreferences(t *testing.T) {
	defaults := Preferences{Appearance: &Appearance{Theme: "light", Density: "comfortable"}, Layout: &Layout{StartPage: "/my-work"}}
	own := Preferences{Appearance: &Appearance{Theme: "dark"}}
	got := Effective(defaults, own)
	if got.Appearance.Theme != "dark" || got.Appearance.Density != "comfortable" || got.Layout.StartPage != "/my-work" {
		t.Errorf("effective = %+v %+v, want own theme over the workspace's density and start page", *got.Appearance, *got.Layout)
	}
	if defaults.Appearance.Theme != "light" {
		t.Error("the defaults changed")
	}
}

func TestReadPreferencesLeavesOutUnknownKeys(t *testing.T) {
	got, err := ReadPreferences([]byte(`{"appearance":{"theme":"dark","glow":true},"gone":1}`))
	if err != nil || got.Appearance.Theme != "dark" {
		t.Fatalf("got %+v, %v", got, err)
	}
	document, _ := json.Marshal(got)
	if string(document) != `{"appearance":{"theme":"dark"}}` {
		t.Errorf("stored %s", document)
	}
}

func TestEmptyListTurnsTheLastOneOff(t *testing.T) {
	current := Preferences{Layout: &Layout{Fields: []string{"labels"}, Sidebar: &Sidebar{Pinned: []string{"p1"}}}}
	var change Preferences
	if err := json.Unmarshal([]byte(`{"layout":{"fields":[],"sidebar":{"pinned":[]}}}`), &change); err != nil {
		t.Fatal(err)
	}
	merged, err := MergePreferences(current, change, nil)
	if err != nil {
		t.Fatal(err)
	}
	if merged.Layout.Fields == nil || len(merged.Layout.Fields) != 0 || len(merged.Layout.Sidebar.Pinned) != 0 {
		t.Errorf("merged = %+v %+v, want both lists kept empty", *merged.Layout, *merged.Layout.Sidebar)
	}
	document, _ := json.Marshal(merged)
	stored, _ := ReadPreferences(document)
	if got := Effective(current, stored); len(got.Layout.Sidebar.Pinned) != 0 {
		t.Errorf("effective pins = %v, want the empty own list over the defaults", got.Layout.Sidebar.Pinned)
	}
}

func TestTipsOfBeforeBecomeLinesOfThePattern(t *testing.T) {
	got, err := ReadPreferences([]byte(`{"formats":{"date":"iso","tips":["utc","rfc2822","gone"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultTip + "\n{UTC} YYYY-MM-DD HH:mm:ss [UTC]\nddd, DD MMM YYYY HH:mm:ss ZZ"
	if got.Formats.Tip != want || got.Formats.Date != "iso" {
		t.Errorf("formats = %+v, want the switches as lines after the default", *got.Formats)
	}
	document, _ := json.Marshal(got)
	if strings.Contains(string(document), "tips") {
		t.Errorf("stored again as %s, with the switches", document)
	}
	again, _ := ReadPreferences(document)
	if again.Formats.Tip != want {
		t.Errorf("read again: %q", again.Formats.Tip)
	}
	own, _ := ReadPreferences([]byte(`{"formats":{"tip":"HH:mm","tips":["iso8601"]}}`))
	if own.Formats.Tip != "HH:mm\nYYYY-MM-DD[T]HH:mm:ssZ" {
		t.Errorf("a pattern of one's own with a switch became %q", own.Formats.Tip)
	}
}
