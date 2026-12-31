package slack

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
)

const CommandPath = "/api/webhooks/slack/commands"

func slackEphemeral(c *gin.Context, message string) {
	slackEphemeralBlocks(c, message, nil)
}

func slackEphemeralBlocks(c *gin.Context, text string, blocks []support.H) {
	response := support.H{"response_type": "ephemeral", "text": text, "unfurl_links": false, "unfurl_media": false}
	if len(blocks) > 0 {
		response["blocks"] = blocks
	}
	c.JSON(http.StatusOK, response)
}

const commandLimit = 96 << 10

func (h handlers) Command(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2300*time.Millisecond)
	defer cancel()
	form, settings, ok := h.verifiedSlackForm(c, ctx, commandLimit)
	if !ok {
		return
	}
	member := form.Get("user_id")
	if form.Get("team_id") != settings.TeamID || !kit.MemberID.MatchString(member) {
		h.web.Problem(c, http.StatusForbidden, "")
		return
	}
	search := strings.TrimSpace(form.Get("text"))
	action, argument, _ := strings.Cut(search, " ")
	asks := strings.EqualFold(action, "ask")
	commands, err := readCommands(ctx, h.store)
	if err != nil {
		slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
		return
	}
	command := form.Get("command")
	known := commands.Accepts(command)
	if !known || search == "" || search == "help" || len(search) > 250 && !asks || (action == "search" && strings.TrimSpace(argument) == "") {
		if !known {
			command = commands.Current
		}
		slackEphemeral(c, strings.ReplaceAll("Use `/c ask` and a question for an answer from Pilot AI that only you see, `/c list` or `/c list In Progress` to browse work, `/c search words` or `/c ATL-42` to find an item, `/c create` to create, `/c update ATL-42` to edit, `/c comment ATL-42` to comment, `/c subscribe ATL-42` to post an item's changes in this channel, `/c unsubscribe ATL-42` to stop that, `/c subscriptions` to see which items post here, `/c notifications off` to stop private updates, and `/c connect` to link your account.", "/c", command))
		return
	}
	actor := slackAccount{TeamID: settings.TeamID, SlackUserID: member}
	text, blocks, err := h.AccountPrompt(ctx, actor, search == "connect")
	if err != nil {
		slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
		return
	}
	if text != "" {
		slackEphemeralBlocks(c, text, blocks)
		return
	}
	if asks {
		h.slackAsk(c, ctx, actor, command, form.Get("response_url"), form.Get("channel_id"), argument)
		return
	}
	if action == "notifications" {
		h.slackNotificationsCommand(c, ctx, actor, command, argument)
		return
	}
	if subscriptionCommand(action) {
		h.slackSubscriptions(c, ctx, settings, actor, command, action, strings.TrimSpace(argument), form.Get("channel_id"))
		return
	}
	if action == "list" {
		text, blocks := h.ListCommand(ctx, actor, argument)
		slackEphemeralBlocks(c, text, blocks)
		return
	}
	if action == "create" || action == "comment" || action == "update" || action == "details" {
		err := h.OpenItemModal(ctx, settings, actor, form.Get("trigger_id"), action, strings.TrimSpace(argument), ThreadSource{})
		if errors.Is(err, ErrLinkedActor) || errors.Is(err, ErrNoWritableProject) || errors.Is(err, ErrNoWritableItem) || errors.Is(err, ErrItemNotAvailable) {
			slackEphemeral(c, err.Error())
		} else if err != nil {
			slackEphemeral(c, product.Name+" could not open the form. Check that Slack interactivity is configured in "+product.Name+" integrations, then try again.")
		} else {
			c.Status(http.StatusOK)
		}
		return
	}
	if action == "search" {
		search = strings.TrimSpace(argument)
	}
	text, blocks, err = h.Lookup(ctx, settings.TeamID, form.Get("user_id"), search)
	if err != nil {
		slackEphemeral(c, product.Name+" could not search work items. Try again shortly.")
		return
	}
	slackEphemeralBlocks(c, text, blocks)
}
