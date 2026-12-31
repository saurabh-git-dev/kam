package slack

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// What core asks of Slack for a work item that is subscribed to a channel: the item's card there, which core has
// changed in place, the channels to choose from, the notice that the updates stopped, and who kam's app is.

func postCard(p *provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Card) (string, discussion.Delivery, error) {
	return NewService(p).postItemCard
}

func changeCard(p *provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Card) (discussion.Delivery, error) {
	return func(ctx context.Context, place host.DiscussionPlace, card discussion.Card) (discussion.Delivery, error) {
		_, delivery, err := NewService(p).showItemCard(ctx, "chat.update", support.H{"channel": place.Channel, "ts": place.Message}, card)
		return delivery, err
	}
}

func places(p *provider.Plug) func(context.Context, uuid.UUID) ([]discussion.Channel, error) {
	return NewService(p).postingChannels
}

func announce(p *provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Notice) error {
	return NewService(p).postNotice
}

func self(p *provider.Plug) func(context.Context) (host.DiscussionPerson, error) {
	return func(ctx context.Context) (host.DiscussionPerson, error) {
		connection, err := NewService(p).store.GetSlackWorkspaceConnection(ctx)
		return host.DiscussionPerson{Workspace: connection.TeamID, Key: connection.BotID, Kind: host.DiscussionSelfKind, Name: product.Name}, err
	}
}

func (h Service) postItemCard(ctx context.Context, place host.DiscussionPlace, card discussion.Card) (string, discussion.Delivery, error) {
	return h.showItemCard(ctx, "chat.postMessage", support.H{"channel": place.Channel, "unfurl_links": false, "unfurl_media": false}, card)
}

// showItemCard posts the item's card or changes it in place, as the method and the message say, and answers its ts.
func (h Service) showItemCard(ctx context.Context, method string, message support.H, card discussion.Card) (string, discussion.Delivery, error) {
	token, err := Bot{Service: h}.botToken(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", discussion.Gone, nil
	}
	if err != nil {
		return "", discussion.Failed, err
	}
	message["text"], message["blocks"] = h.itemCard(card)
	var shown struct {
		TS string `json:"ts"`
	}
	err = kit.Call(ctx, kit.Client, token, http.MethodPost, method, message, &shown)
	delivery, err := postDelivery(err)
	return shown.TS, delivery, err
}

// postDelivery says how posting went: Slack takes no more posts there when the bot left the channel, or the channel
// or the message is gone.
func postDelivery(err error) (discussion.Delivery, error) {
	switch {
	case slackThreadGone(err) && kit.RecipientGone(err):
		return discussion.Gone, nil // An archived channel is no problem to note.
	case slackThreadGone(err):
		return discussion.Gone, err
	case err != nil:
		return discussion.Failed, err
	}
	return discussion.Delivered, nil
}

// itemCard shows what the whole channel may read of the item: its key, title, status and assignee, and who did what
// lately. Details opens the rest for the person who presses it, with their own rights.
func (h Service) itemCard(card discussion.Card) (string, []support.H) {
	key := fmt.Sprintf("%s-%d", card.ProjectKey, card.Number)
	state := icon.Prefixed(card.StateIcon, card.State)
	blocks := []support.H{kit.Heading(key, card.Title)}
	summary := "*Status*  " + slackEscape(state)
	if card.Assignee != "" {
		summary += "    *Assignee*  " + slackEscape(support.Cut(card.Assignee, 110))
	}
	blocks = append(blocks, slackTextSection(summary))
	heading := "Recent activity"
	for _, change := range card.Recent {
		text := slackActivityText(change.Field, change.ActorName, icon.Prefixed(change.ChangedIcon, change.ChangedState))
		at := pgtype.Timestamptz{Time: change.At, Valid: !change.At.IsZero()}
		blocks = append(blocks, slackActivityBlocks(heading, change.ActorName, text, at, "", new(bool))...)
		heading = ""
	}
	if strings.HasPrefix(h.interactionURL(), "https://") {
		blocks = append(blocks, support.H{"type": "actions", "elements": []support.H{Button(detailsAction, key, "Details")}})
	}
	note := "Updates turned on by " + slackEscape(support.Cut(card.SubscribedBy, 100)) + ". Status, assignee and comment changes are replies in this thread."
	blocks = append(blocks, slackFieldsLine(note), h.slackOpenLink(card.ProjectKey, card.ItemID))
	return slackEscape(fmt.Sprintf("%s · %s · %s", key, kit.Title(card.Title), state)), blocks
}

// postingChannels are the channels the bot is in, so it can post there, that the person can see: every public one,
// and a private one only when their own Slack account is in it. A guest sees only the channels they were added to.
func (h Service) postingChannels(ctx context.Context, person uuid.UUID) ([]discussion.Channel, error) {
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	token, err := h.open(connection.SealedToken, TokenScope)
	if err != nil {
		return nil, err
	}
	var account slackPerson
	member, err := h.store.SlackMember(ctx, person)
	if err == nil {
		account, err = slackPeople.look(ctx, kit.Client, string(token), member.SlackUserID)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	var found []discussion.Channel
	params := url.Values{"types": {"public_channel,private_channel"}, "exclude_archived": {"true"}, "limit": {"200"}}
	for {
		var page struct {
			Channels []struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				IsPrivate bool   `json:"is_private"`
			} `json:"channels"`
			Metadata struct {
				NextCursor string `json:"next_cursor"`
			} `json:"response_metadata"`
		}
		if err := kit.Call(ctx, kit.Client, string(token), http.MethodGet, "users.conversations?"+params.Encode(), nil, &page); err != nil {
			return nil, err
		}
		for _, one := range page.Channels {
			if !one.IsPrivate && !account.guest || account.channels[one.ID] {
				found = append(found, discussion.Channel{Workspace: connection.TeamID, Key: one.ID, Name: one.Name, Private: one.IsPrivate})
			}
		}
		cursor := page.Metadata.NextCursor
		if cursor == "" || cursor == params.Get("cursor") {
			break
		}
		params.Set("cursor", cursor)
	}
	slices.SortFunc(found, func(a, b discussion.Channel) int { return cmp.Compare(a.Name, b.Name) })
	return found, nil
}

// postNotice says in the place that an item's updates stopped there, or that kam keeps the messages of the channel
// or the thread from now on. Other notices are not Slack's to post.
func (h Service) postNotice(ctx context.Context, place host.DiscussionPlace, notice discussion.Notice) error {
	actor := support.Cut(notice.ActorName, 100)
	var text string
	switch {
	case notice.About == discussion.NoticeSubscription && !notice.On:
		text = fmt.Sprintf("%s turned off the updates of %s-%d · %s here.", actor, notice.ProjectKey, notice.Number, kit.Title(notice.Title))
	case notice.About == discussion.NoticeSync && notice.On:
		what := "channel"
		if place.Thread != "" {
			what = "thread"
		}
		text = fmt.Sprintf("%s turned sync on: %s keeps this %s's messages from now on. Members of this channel can read them in %s.", actor, product.Name, what, product.Name)
	default:
		return nil
	}
	token, err := Bot{Service: h}.botToken(ctx)
	if err != nil {
		return err
	}
	message := support.H{"channel": place.Channel, "text": slackEscape(text), "unfurl_links": false, "unfurl_media": false}
	if place.Thread != "" {
		message["thread_ts"] = place.Thread
	}
	err = kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.postMessage", message, nil)
	if slackThreadGone(err) {
		return nil // Nobody is left there to tell.
	}
	return err
}
