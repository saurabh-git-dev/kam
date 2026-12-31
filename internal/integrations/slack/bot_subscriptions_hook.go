package slack

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// subscriptionCommand says whether the command's first word is about the updates of work items in a channel.
func subscriptionCommand(action string) bool {
	return action == "subscribe" || action == "unsubscribe" || action == "subscriptions"
}

// slackSubscriptions answers `subscribe ATL-42`, `unsubscribe ATL-42` and `subscriptions`: the item's changes are
// posted in the channel the command was typed in, which the bot must be in. Only the person sees the answer, but
// that the updates stopped, which the channel is told.
func (h handlers) slackSubscriptions(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, command, action, argument, channel string) {
	token, err := h.open(settings.SealedToken, TokenScope)
	if err != nil {
		slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
		return
	}
	if info, err := channelInfo(ctx, string(token), channel); !ChannelID.MatchString(channel) || err != nil || !info.IsMember {
		slackEphemeral(c, product.Name+" can post updates only in a channel its app is in. Type /invite here and pick the "+product.Name+" app, then try again.")
		return
	}
	if action == "subscriptions" {
		text, blocks, err := h.subscribedItems(ctx, account, command, channel)
		if err != nil {
			slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
			return
		}
		slackEphemeralBlocks(c, text, blocks)
		return
	}
	key, numberText, _ := strings.Cut(strings.ToUpper(argument), "-")
	number, _ := strconv.ParseInt(numberText, 10, 64)
	if !itemKeyPattern.MatchString(argument) || !h.items.ValidProjectKey(key) {
		slackEphemeral(c, "Use `"+command+" "+action+" ATL-42`, with the key of a work item.")
		return
	}
	item := fmt.Sprintf("%s-%d", key, number)
	var changed bool
	err = h.plug.Host.InTx(ctx, func(work host.Tx) error {
		actor, err := h.actorInTx(ctx, work, account.TeamID, account.SlackUserID)
		if err != nil {
			return err
		}
		id, err := work.As(actor).Items.WritableItem(ctx, key, number)
		if err != nil {
			return err
		}
		place := host.DiscussionPlace{Channel: channel}
		if action == "subscribe" {
			changed, err = work.As(actor).Discussions.Subscribe(ctx, id, place, true)
		} else {
			changed, err = work.As(actor).Discussions.Unsubscribe(ctx, id, place)
		}
		return err
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		slackEphemeral(c, "You can turn updates on or off only for a work item you can edit, and "+item+" is not one.")
	case err != nil:
		slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
	case action == "subscribe" && changed:
		slackEphemeral(c, "The changes of "+item+" are posted here from now on, as you: its card comes in a moment. Everyone in this channel sees its key, title, status, assignee and comments, also people who can't open its project.")
	case action == "subscribe":
		slackEphemeral(c, "The changes of "+item+" are already posted here.")
	case changed:
		c.JSON(http.StatusOK, support.H{"response_type": "in_channel", "text": "<@" + account.SlackUserID + "> turned off the updates of " + item + " here."})
	default:
		slackEphemeral(c, "The changes of "+item+" are not posted here.")
	}
}

// subscribedItems lists the items whose changes are posted in the channel, those the person may read.
func (h Service) subscribedItems(ctx context.Context, account slackAccount, command, channel string) (string, []support.H, error) {
	actor, err := h.actor(ctx, account.TeamID, account.SlackUserID)
	var items []host.Found
	if err == nil {
		items, err = h.as(actor).Discussions.SubscribedItems(ctx, channel)
	}
	if err != nil {
		return "", nil, err
	}
	if len(items) == 0 {
		return "No work item you can open posts its changes here. `" + command + " subscribe ATL-42` turns them on for one.", nil, nil
	}
	rows := make([]support.H, len(items))
	for i, item := range items {
		label := fmt.Sprintf("%s-%d · %s", item.ProjectKey, item.Number, kit.Title(item.Title))
		rows[i] = kit.Row(kit.Link(h.slackWorkItemURL(item.ProjectKey, item.ID), label), kit.CardText("  "+icon.Prefixed(item.StateIcon, item.State)))
	}
	text := fmt.Sprintf("%d work items post their changes here", len(items))
	if len(items) == 1 {
		text = "1 work item posts its changes here"
	}
	return text, []support.H{kit.RichBlock(kit.Row(kit.Bold(text)), support.H{"type": "rich_text_list", "style": "bullet", "elements": rows}),
		slackFieldsLine("`" + command + " unsubscribe ATL-42` turns them off for one.")}, nil
}
