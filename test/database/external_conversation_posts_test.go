package database

import (
	"context"
	"errors"
	"sync"
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/externalconversation"
	"kam/internal/contracts/provider"
	"kam/internal/core/externalconversations"

	"github.com/google/uuid"
)

// postingKind is a chat provider that only takes posts, as the test tells it to.
const postingKind = "chatposting"

type posting struct{}

var (
	postingOnce     sync.Once
	postingDelivery externalconversation.Delivery
	postingErr      error
	postingPlaces   []host.ConversationPlace
	postingChanges  [][]externalconversation.Change
)

func (posting) Kind() string { return postingKind }
func (posting) About() provider.About {
	return provider.About{Name: "Posting", Points: []string{externalconversation.Families.Name}}
}

func (posting) Register(*provider.Plug) error {
	externalconversation.Families.Implement(postingKind, externalconversation.Family{Kind: externalconversation.Kind{ID: postingKind, Name: "Posting"},
		Post: func(*provider.Plug) func(context.Context, host.ConversationPlace, []externalconversation.Change) (externalconversation.Delivery, error) {
			return func(_ context.Context, place host.ConversationPlace, changes []externalconversation.Change) (externalconversation.Delivery, error) {
				postingPlaces, postingChanges = append(postingPlaces, place), append(postingChanges, changes)
				return postingDelivery, postingErr
			}
		}})
	return nil
}

func TestExternalConversationPosts(t *testing.T) {
	c := newExternalConversationTest(t, "EXTERNAL_CONVERSATION_POSTS")
	ctx := t.Context()
	postingOnce.Do(func() {
		if err := provider.Register([]provider.Provider{posting{}}); err != nil {
			t.Fatal(err)
		}
	})
	s := externalconversations.NewService(c.s)
	links := s.InWork(postingKind, nil)
	c.links = links
	c.as = func(person uuid.UUID) host.ActingExternalConversationsInWork {
		return s.ActingInWork(postingKind, person, nil)
	}
	// send runs the job until nothing is due, and says which fields each post carried.
	send := func() [][]string {
		t.Helper()
		c.exec("UPDATE external_conversation_posts SET due_at=now() WHERE sent_at IS NULL")
		postingPlaces, postingChanges = nil, nil
		for {
			sent, err := s.SendPosts(ctx)
			if err != nil && postingErr == nil {
				t.Fatal(err)
			}
			if !sent {
				break
			}
		}
		var fields [][]string
		for _, changes := range postingChanges {
			var post []string
			for _, change := range changes {
				post = append(post, change.Field)
			}
			fields = append(fields, post)
		}
		return fields
	}
	if _, err := c.as(c.owner).Link(ctx, c.item, c.place, true); err != nil {
		t.Fatal(err)
	}
	link := c.link()

	// Quick changes go together, into the linked conversation.
	c.change("state", "")
	c.change("assignee", "")
	if got := send(); len(got) != 1 || len(got[0]) != 2 || postingPlaces[0] != c.place || postingChanges[0][0].ProjectKey != "TST" || postingChanges[0][0].ActorName != "Casey" {
		t.Fatalf("one post with both changes: %v %+v", got, postingChanges)
	}
	if c.count("SELECT count(*) FROM external_conversation_posts") != 0 {
		t.Fatal("delivered changes are forgotten")
	}

	// An undo before sending takes the change and its undo away; after sending, the undo is posted.
	undone := c.change("state", "")
	reverted := c.change("state", "")
	if err := externalconversations.CancelUndone(ctx, c.db, []int64{undone}, []int64{reverted}); err != nil {
		t.Fatal(err)
	}
	if got := send(); len(got) != 0 {
		t.Fatalf("nothing of an undone change is posted: %v", got)
	}
	undone = c.change("state", "")
	send()
	reverted = c.change("state", "")
	if err := externalconversations.CancelUndone(ctx, c.db, []int64{undone}, []int64{reverted}); err != nil {
		t.Fatal(err)
	}
	if got := send(); len(got) != 1 {
		t.Fatalf("the undo of a posted change is posted: %v", got)
	}

	// A shared comment is kept once delivered; a failure is tried again later.
	var comment int64
	if err := c.db.QueryRow(ctx, addComment, c.item, c.owner, "A note").Scan(&comment); err != nil {
		t.Fatal(err)
	}
	if _, err := c.as(c.owner).Share(ctx, "TST", c.item, link, comment); err != nil {
		t.Fatal(err)
	}
	postingDelivery, postingErr = externalconversation.Failed, errors.New("try later")
	if got := send(); len(got) != 1 || c.count("SELECT count(*) FROM external_conversation_posts WHERE sent_at IS NULL AND attempts=1 AND due_at>now()") != 1 {
		t.Fatalf("a failed post waits for its next attempt: %v", got)
	}
	postingDelivery, postingErr = externalconversation.Delivered, nil
	if got := send(); len(got) != 1 || got[0][0] != "comment" || c.count("SELECT count(*) FROM external_conversation_posts WHERE sent_at IS NOT NULL") != 1 {
		t.Fatalf("the shared comment is kept as sent: %v", got)
	}

	// Whoever turned updates on must still be able to edit the item.
	c.exec("UPDATE project_members SET role='viewer' WHERE person_id=$1", c.owner)
	c.change("state", "")
	if got := send(); len(got) != 0 || c.waiting() != 0 {
		t.Fatalf("nothing is posted for who lost access: %v", got)
	}
	c.exec("UPDATE project_members SET role='admin' WHERE person_id=$1", c.owner)

	// A conversation that is gone turns updates off.
	postingDelivery = externalconversation.Gone
	c.change("state", "")
	send()
	postingDelivery = externalconversation.Delivered
	if listed, _ := c.as(c.owner).Links(ctx, "TST", c.item); len(listed) != 1 || listed[0].Updates {
		t.Fatalf("updates are off once the conversation is gone: %+v", listed)
	}
	c.change("state", "")
	if c.waiting() != 0 {
		t.Fatal("nothing waits with updates off")
	}
}
