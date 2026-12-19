package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"kam/internal/integrations/slack/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (h handlers) submitSlackUpdate(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	if !ViewID.MatchString(payload.View.ID) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if payload.View.CallbackID == "pilot_choose_update" {
		actor, err := h.actor(ctx, nil, account.TeamID, account.SlackUserID)
		if err != nil {
			slackFormError(c, "item", ErrItemNotAvailable.Error())
			return
		}
		selection := payload.Input("item")
		if key, _ := h.ParseWorkKey(selection); key == "" {
			slackFormError(c, "item", "Choose a work item.")
			return
		}
		view, err := h.ExistingItemView(ctx, actor, "update", selection)
		if err != nil {
			slackFormError(c, "item", ErrItemNotAvailable.Error())
			return
		}
		c.JSON(http.StatusOK, support.H{"response_action": "update", "view": view})
		return
	}
	var metadata UpdateMetadata
	if json.Unmarshal([]byte(payload.View.Metadata), &metadata) != nil || !h.core.ValidProjectKey(metadata.Project) || metadata.Number < 1 {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	tx, err := h.BeginChange(ctx)
	if err != nil {
		slackFormError(c, "priority", product.Name+" is unavailable. Try again.")
		return
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	actor, err := h.actor(ctx, tx, account.TeamID, account.SlackUserID)
	if err != nil {
		slackFormError(c, "priority", ErrItemNotAvailable.Error())
		return
	}
	claimed, err := h.store.WithTx(tx).ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: payload.View.ID})
	if err != nil {
		slackFormError(c, "priority", product.Name+" is unavailable. Try again.")
		return
	}
	if claimed == 0 {
		c.Status(http.StatusOK)
		return
	}
	id, err := h.SaveWorkItemUpdate(ctx, tx, actor, metadata, payload)
	if fieldErr, ok := errors.AsType[ItemFieldError](err); ok {
		slackFormError(c, fieldErr.Field, fieldErr.Message)
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		slackFormError(c, "priority", ErrItemNotAvailable.Error())
		return
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		slackFormError(c, "priority", product.Name+" couldn't save these changes. Review the selected values and try again.")
		return
	}
	view := h.SavedView(ctx, actor, metadata.Project, metadata.Number, id, "Changes saved", fmt.Sprintf("Updated %s-%d.", metadata.Project, metadata.Number))
	c.JSON(http.StatusOK, support.H{"response_action": "update", "view": view})
}
