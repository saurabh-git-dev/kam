package slack

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
)

// The card shows the channel only the item's key, title, status and assignee, and who did what: never a comment's text.
func TestItemCard(t *testing.T) {
	h := Service{plug: &provider.Plug{Origin: "https://kam.test"}}
	card := discussion.Card{ProjectKey: "ATL", Number: 42, Title: "Fix <!channel> login", State: "Done", StateGroup: "completed", StateIcon: "check",
		Assignee: "Meera", SubscribedBy: "Asha",
		Recent: []discussion.Change{
			{Field: "state", ActorName: "Asha", ChangedState: "Done", At: time.Unix(1700000000, 0)},
			{Field: "comment", ActorName: "Meera", Comment: "A secret plan"},
		}}
	text, blocks := h.itemCard(card)
	raw, err := json.Marshal(blocks)
	if err != nil {
		t.Fatal(err)
	}
	shown := strings.ReplaceAll(string(raw), `\u0026`, "&")
	for _, expected := range []string{"ATL-42", "*Assignee*  Meera", "*Asha* changed the status to", "*Meera* commented", "Updates turned on by Asha", `"action_id":"pilot_details","text":{"text":"Details"`, "Open in kam"} {
		if !strings.Contains(shown, expected) {
			t.Errorf("the card misses %q: %s", expected, shown)
		}
	}
	if strings.Contains(shown, "A secret plan") || strings.Contains(text, "<!channel>") {
		t.Errorf("the card shows a comment's text, or its text lets a title notify the channel: %s %s", text, shown)
	}
	// Without an address Slack can send a press to, the card has no button.
	_, blocks = Service{plug: &provider.Plug{Origin: "http://localhost:8080"}}.itemCard(card)
	if raw, _ := json.Marshal(blocks); strings.Contains(string(raw), "pilot_details") {
		t.Errorf("a button that Slack cannot answer: %s", raw)
	}
}

func TestPostDelivery(t *testing.T) {
	for _, one := range []struct {
		err   error
		want  discussion.Delivery
		noted bool
	}{
		{nil, discussion.Delivered, false},
		{kit.APIError("not_in_channel"), discussion.Gone, true},
		{kit.APIError("message_not_found"), discussion.Gone, true},
		{kit.APIError("is_archived"), discussion.Gone, false},
		{kit.APIError("ratelimited"), discussion.Failed, true},
		{errors.New("no answer"), discussion.Failed, true},
	} {
		if got, err := postDelivery(one.err); got != one.want || (err != nil) != one.noted {
			t.Errorf("%v: delivery %v and error %v, want %v and an error: %v", one.err, got, err, one.want, one.noted)
		}
	}
}

// A reply under the item's card does not name the item again; a post in a linked thread does.
func TestThreadMessageTitle(t *testing.T) {
	h := Service{plug: &provider.Plug{Origin: "https://kam.test"}}
	change := discussion.Change{ProjectKey: "ATL", Number: 42, Title: "Fix login", Field: "comment", ActorName: "Meera", Comment: "Looks fine"}
	text, blocks := h.slackThreadMessage([]discussion.Change{change}, true)
	raw, _ := json.Marshal(blocks)
	if !strings.Contains(text, "ATL-42 · Fix login") || !strings.Contains(string(raw), "ATL-42") || !strings.Contains(string(raw), "Looks fine") {
		t.Errorf("a post in a thread names the item: %s %s", text, raw)
	}
	change.UnderCard = true
	text, blocks = h.slackThreadMessage([]discussion.Change{change}, true)
	raw, _ = json.Marshal(blocks)
	if strings.Contains(text, "ATL-42") || strings.Contains(string(raw), "ATL-42") || strings.Contains(string(raw), "Fix login") {
		t.Errorf("a reply under the card repeats the item: %s %s", text, raw)
	}
	if text != "Meera commented" || !strings.Contains(string(raw), "Looks fine") {
		t.Errorf("a reply under the card says what changed: %s %s", text, raw)
	}
}
