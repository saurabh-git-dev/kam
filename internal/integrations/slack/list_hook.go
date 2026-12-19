package slack

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"

	"kam/internal/integrations/slack/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
)

// ListCommand answers /pilot list with a text, and the list when there is one.
func (h Hub) ListCommand(ctx context.Context, account slackAccount, input string) (string, []support.H) {
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if err != nil {
		return product.Name + " could not look up your access. Try again shortly.", nil
	}
	filters, err := h.ResolveListFilters(ctx, input, actor)
	if err != nil {
		if errors.Is(err, ErrListUnknownStatus) || errors.Is(err, ErrListAmbiguous) || errors.Is(err, ErrListQuotes) || errors.Is(err, ErrListMissing) {
			return err.Error(), nil
		}
		return product.Name + " could not resolve your list filters. Try again shortly.", nil
	}
	text, blocks, err := h.ListPage(ctx, actor, ListPage{Filters: filters})
	if err != nil {
		return product.Name + " could not list work items. Try again shortly.", nil
	}
	return text, blocks
}

func (h handlers) changeSlackListPage(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, payload InteractionPayload) {
	var page ListPage
	value := payload.Actions[0].Value
	if len(value) > 2000 || json.Unmarshal([]byte(value), &page) != nil || page.Offset < 0 || page.Offset%ListSize != 0 || page.Offset > math.MaxInt32-ListSize {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
	if err != nil {
		h.web.Problem(c, http.StatusForbidden, "")
		return
	}
	text, blocks, err := h.ListPage(ctx, actor, page)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	h.deliverSlackPrivateReply(c, ctx, settings, account, payload, text, blocks)
}
