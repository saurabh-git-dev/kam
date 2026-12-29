package web

import (
	"encoding/json"
	"testing"

	"kam/internal/contracts/points/notification"
)

func TestMessage(t *testing.T) {
	mention := notification.Notice{ActivityID: 4, ProjectKey: "KAM", Number: 3, Title: "Fix login", Field: "comment", ActorName: "Ravi", Mentioned: true, Comment: "secret"}
	var got map[string]string
	if err := json.Unmarshal(Message([]notification.Notice{mention}), &got); err != nil {
		t.Fatal(err)
	}
	if got["title"] != "KAM-3 · Fix login" || got["body"] != "Ravi mentioned you on KAM-3" || got["path"] != "/projects/KAM?item=KAM-3" {
		t.Errorf("one: %v", got)
	}
	if err := json.Unmarshal(Message([]notification.Notice{mention, mention, mention}), &got); err != nil {
		t.Fatal(err)
	}
	if got["body"] != "3 new updates in your inbox" || got["path"] != "/inbox" {
		t.Errorf("several: %v", got)
	}
}
