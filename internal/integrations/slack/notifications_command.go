package slack

import (
	"context"
	"strings"

	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
)

// slackNotificationsCommand answers /pilot notifications on and off.
func (h handlers) slackNotificationsCommand(c *gin.Context, ctx context.Context, account slackAccount, setting string) {
	setting = strings.ToLower(strings.TrimSpace(setting))
	if setting != "on" && setting != "off" {
		slackEphemeral(c, "Use `/pilot notifications on` or `/pilot notifications off`.")
		return
	}
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if err == nil {
		_, err = h.setNotifications(ctx, actor, setting == "on")
	}
	if err != nil {
		slackEphemeral(c, product.Name+" could not change your notifications. Try again shortly.")
		return
	}
	if setting == "off" {
		slackEphemeral(c, "Notifications are off. Updates still appear in your "+product.Name+" inbox.")
		return
	}
	slackEphemeral(c, "Notifications are on. Pilot will message you about assignments, comments and status changes.")
}
