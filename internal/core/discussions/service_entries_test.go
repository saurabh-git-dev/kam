package discussions

import (
	"testing"

	"kam/internal/contracts/points/discussion"
)

// What kam keeps of its own posts says what the channel was shown.
func TestEntryText(t *testing.T) {
	card := discussion.Card{ProjectKey: "ATL", Number: 42, Title: "Fix login", State: "In Progress", Assignee: "Meera"}
	if got := cardText(card); got != "ATL-42 · Fix login\nIn Progress · Meera" {
		t.Errorf("the card: %q", got)
	}
	card.Assignee = ""
	if got := cardText(card); got != "ATL-42 · Fix login\nIn Progress" {
		t.Errorf("the card of an item nobody has: %q", got)
	}
	changes := []discussion.Change{
		{ProjectKey: "ATL", Number: 42, Title: "Fix login", Field: "state", ActorName: "Asha", ChangedState: "Done"},
		{Field: "assignee", ActorName: "Ravi", ChangedAssignee: "Meera"},
		{Field: "assignee", ActorName: "Meera", ChangedAssignee: "Meera", SelfAssigned: true},
		{Field: "assignee", ActorName: "Ravi"},
		{Field: "comment", ActorName: "Meera", Comment: "Works."},
	}
	reply := "Asha set status Done\nRavi assigned Meera\nMeera took this on\nRavi removed the assignee\nMeera commented: Works."
	if got := changesText(changes, false); got != reply {
		t.Errorf("a reply under the card: %q", got)
	}
	if got := changesText(changes, true); got != "ATL-42 · Fix login\n"+reply {
		t.Errorf("a post in a thread names the item: %q", got)
	}
}
