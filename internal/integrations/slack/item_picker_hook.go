package slack

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// suggestSlackItems fills the item picker of the comment, link and update forms.
func (h handlers) suggestSlackItems(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	if payload.BlockID != "item" || payload.ActionID != "item" || (payload.View.CallbackID != "pilot_comment" && payload.View.CallbackID != "pilot_link" && payload.View.CallbackID != "pilot_choose_update") {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	search := strings.TrimSpace(payload.Value)
	options := []support.H{}
	if len(search) > 250 {
		c.JSON(http.StatusOK, support.H{"options": options})
		return
	}
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, support.H{"options": options})
		return
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	items, err := h.core.WritableItems(ctx, actor, search, true, 30)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	for _, item := range items {
		options = append(options, ItemOption(item))
	}
	c.JSON(http.StatusOK, support.H{"options": options})
}
