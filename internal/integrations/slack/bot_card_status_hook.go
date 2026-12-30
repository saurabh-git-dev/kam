package slack

import (
	"context"
	"errors"
	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (h handlers) suggestSlackCardStatuses(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	key, number := h.ParseWorkKey(strings.TrimPrefix(payload.ActionID, StatusActionPrefix))
	if key == "" {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	options := []support.H{}
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, support.H{"options": options})
		return
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	item, err := h.as(actor).Items.Item(ctx, nil, key, number)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !item.CanEdit {
		c.JSON(http.StatusOK, support.H{"options": options})
		return
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	choices, err := h.as(actor).Items.Choices(ctx, nil, key, "status", support.Cut(strings.TrimSpace(payload.Value), 250), 30)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	for _, choice := range choices {
		options = append(options, Option(choice.ID.String(), choice.Name))
	}
	c.JSON(http.StatusOK, support.H{"options": options})
}

func (h handlers) changeSlackCardStatus(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, payload InteractionPayload) {
	action := payload.Actions[0]
	// The button under a warning says which item and status it stands for.
	anyway := action.ID == AnywayAction
	if anyway {
		var key string
		key, action.Selected.Value, _ = strings.Cut(action.Value, " ")
		action.ID = StatusActionPrefix + key
	}
	if action.Selected.Value == "" {
		c.Status(http.StatusOK)
		return
	}
	selection := strings.TrimPrefix(action.ID, StatusActionPrefix)
	key, number := h.ParseWorkKey(selection)
	state, err := uuid.Parse(action.Selected.Value)
	channel := payload.Channel.ID
	if key == "" || err != nil || state == uuid.Nil || !MessageTS.MatchString(action.Timestamp) || !ChannelID.MatchString(channel) && !kit.DMID.MatchString(channel) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	err = h.SaveCardStatus(ctx, account, key, number, state, action.Timestamp, anyway)
	if blocked, ok := errors.AsType[*host.BlockedWork](err); ok {
		h.warnSlackBlocked(c, ctx, settings, account, payload, selection, state, blocked)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusForbidden, "")
		return
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	h.respondWithSlackCard(c, ctx, settings, account, payload, selection, "Status saved")
}

// warnSlackBlocked shows what is still open. Where the project only warns, it can be completed anyway.
func (h handlers) warnSlackBlocked(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, payload InteractionPayload, selection string, state uuid.UUID, blocked *host.BlockedWork) {
	lines := []support.H{}
	for _, one := range blocked.Blockers[:min(10, len(blocked.Blockers))] {
		lines = append(lines, kit.CardText("\n• "+one.Key+" "+support.Cut(one.Title, 150)))
	}
	text, buttons := blocked.Error()+" Nothing was changed.", []support.H{}
	if blocked.Rule == "strict" {
		text += " This project needs the open work finished first."
	} else {
		buttons = append(buttons, Button(AnywayAction, selection+" "+state.String(), "Complete anyway"))
	}
	buttons = append(buttons, Button(refreshAction, selection, "Back to the item"))
	content := append([]support.H{kit.CardText(text)}, lines...)
	h.deliverSlackPrivateReply(c, ctx, settings, account, payload, text, []support.H{
		kit.RichBlock(support.H{"type": "rich_text_section", "elements": content}), {"type": "actions", "elements": buttons}})
}
