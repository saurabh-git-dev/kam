package discussions

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	"kam/internal/core/discussions/queries"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5/pgtype"
)

// entryPlace is where kam posts about one item through a provider, and keeps what it posted as messages of the
// channel: the entries about the item.
type entryPlace struct {
	s      Service
	driver discussion.Driver
	plug   *provider.Plug
	kind   string
	place  postPlace
}

// showCard brings the item's card in the channel up to date: it posts the card the first time and changes it in
// place after that. It answers the card's key, which the replies about the item go under.
func (to entryPlace) showCard(ctx context.Context, posts waitingPosts) (string, discussion.Delivery, error) {
	q := to.s.Queries
	row, err := q.GetSubscriptionCard(ctx, posts.subscription)
	if err != nil {
		return "", discussion.Failed, err
	}
	recent, err := q.ListCardActivity(ctx, queries.ListCardActivityParams{ItemID: row.ItemID, Comments: row.Comments})
	if err != nil {
		return "", discussion.Failed, err
	}
	card := discussion.Card{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State,
		StateGroup: row.StateGroup, StateIcon: row.StateIcon, Assignee: row.Assignee, SubscribedBy: row.SubscribedBy}
	for _, one := range slices.Backward(recent) {
		card.Recent = append(card.Recent, discussion.Change{ItemID: row.ItemID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title,
			ActivityID: one.ActivityID, Field: one.Field, At: one.At.Time, ActorName: one.ActorName, ChangedState: one.ChangedState,
			ChangedGroup: one.ChangedGroup, ChangedIcon: one.ChangedIcon})
	}
	place := host.DiscussionPlace{Channel: posts.channel, Message: posts.cardKey}
	if posts.cardKey != "" {
		if to.driver.Update == nil {
			return "", discussion.Failed, nil
		}
		delivery, err := to.driver.Update(to.plug)(ctx, place, card)
		if delivery == discussion.Delivered && err == nil {
			to.save(ctx, posts.cardKey, posts.cardKey, cardText(card), true)
		}
		return posts.cardKey, delivery, err
	}
	if to.driver.PostCard == nil {
		return "", discussion.Failed, nil
	}
	key, delivery, err := to.driver.PostCard(to.plug)(ctx, place, card)
	if delivery != discussion.Delivered || err != nil {
		return "", delivery, err
	}
	// Without the key the card would be posted again, so this failure is tried again like one of the provider.
	if err := q.SetSubscriptionCard(ctx, queries.SetSubscriptionCardParams{ID: posts.subscription, CardKey: key}); err != nil {
		return "", discussion.Failed, err
	}
	to.save(ctx, key, key, cardText(card), false)
	return key, discussion.Delivered, nil
}

// save keeps a message kam posted as an entry about the item, written by kam's own app there. The message is at the
// provider by now, and failing would only post it again, so a failure is logged.
func (to entryPlace) save(ctx context.Context, key, thread, text string, edited bool) {
	if key == "" {
		return
	}
	if thread == "" {
		thread = key
	}
	var author pgtype.UUID
	if to.driver.Self != nil {
		self, err := to.driver.Self(to.plug)(ctx)
		if err == nil && self.Key != "" {
			author.Bytes, err = to.s.Queries.SaveSelfPerson(ctx, queries.SaveSelfPersonParams{Provider: to.kind, Workspace: self.Workspace, Key: self.Key, Name: self.Name})
			author.Valid = err == nil
		}
		if err != nil {
			log.Printf("Could not keep who posted an entry of a discussion: %v", err)
		}
	}
	err := to.s.Queries.SaveEntry(ctx, queries.SaveEntryParams{ChannelID: to.place.channel, Key: key, ThreadKey: thread, AuthorID: author,
		ItemID: to.place.item, Body: support.ScrubSecrets(text), Edited: edited})
	if err != nil {
		log.Printf("Could not keep an entry of a discussion: %v", err)
	}
}

func itemLabel(key string, number int64, title string) string {
	return fmt.Sprintf("%s-%d · %s", key, number, title)
}

// cardText is the item's card as kam keeps it: what the channel is shown of the item.
func cardText(card discussion.Card) string {
	state := card.State
	if card.Assignee != "" {
		state += " · " + card.Assignee
	}
	return itemLabel(card.ProjectKey, card.Number, card.Title) + "\n" + state
}

// changesText is a post about an item's changes as kam keeps it, a line for each, under the item's name when titled.
func changesText(changes []discussion.Change, titled bool) string {
	var lines []string
	if titled {
		lines = append(lines, itemLabel(changes[0].ProjectKey, changes[0].Number, changes[0].Title))
	}
	for _, change := range changes {
		lines = append(lines, change.ActorName+" "+changeText(change))
	}
	return strings.Join(lines, "\n")
}

func changeText(change discussion.Change) string {
	switch {
	case change.Field == "comment":
		return "commented: " + change.Comment
	case change.Field == "state":
		return "set status " + change.ChangedState
	case change.Field == "assignee" && change.SelfAssigned:
		return "took this on"
	case change.Field == "assignee" && change.ChangedAssignee == "":
		return "removed the assignee"
	case change.Field == "assignee":
		return "assigned " + change.ChangedAssignee
	}
	return "updated this work item"
}
