package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"kam/internal/contracts/host"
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
	if payload.View.CallbackID == chooseUpdateAction {
		actor, err := h.actor(ctx, account.TeamID, account.SlackUserID)
		if err != nil {
			slackFormError(c, "item", ErrItemNotAvailable.Error())
			return
		}
		selection := payload.Input("item")
		if key, _ := h.ParseWorkKey(selection); key == "" {
			slackFormError(c, "item", "Choose a work item.")
			return
		}
		view, err := h.ExistingItemView(ctx, account, actor, "update", selection, cardPlace{})
		if err != nil {
			slackFormError(c, "item", ErrItemNotAvailable.Error())
			return
		}
		c.JSON(http.StatusOK, support.H{"response_action": "update", "view": view})
		return
	}
	var metadata UpdateMetadata
	if json.Unmarshal([]byte(payload.View.Metadata), &metadata) != nil || !h.items.ValidProjectKey(metadata.Project) || metadata.Number < 1 {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	description, err := h.submittedDescription(ctx, account, metadata, payload)
	if fieldErr, ok := errors.AsType[ItemFieldError](err); ok {
		slackFormError(c, fieldErr.Field, fieldErr.Message)
		return
	}
	if err != nil {
		slackFormError(c, updateLastField, product.Name+" is unavailable. Try again.")
		return
	}
	began := false
	err = h.plug.Host.InTx(ctx, func(work host.Work) error {
		began = true
		tx := work.Tx()
		actor, err := h.actorInWork(ctx, work, account.TeamID, account.SlackUserID)
		if err != nil {
			slackFormError(c, updateLastField, ErrItemNotAvailable.Error())
			return errAnswered
		}
		claimed, err := h.store.WithTx(tx).ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: payload.View.ID})
		if err != nil {
			slackFormError(c, updateLastField, product.Name+" is unavailable. Try again.")
			return errAnswered
		}
		if claimed == 0 {
			c.Status(http.StatusOK)
			return errAnswered
		}
		err = h.SaveWorkItemUpdate(ctx, work, actor, metadata, payload, description)
		if fieldErr, ok := errors.AsType[ItemFieldError](err); ok {
			slackFormError(c, fieldErr.Field, fieldErr.Message)
			return errAnswered
		}
		if errors.Is(err, pgx.ErrNoRows) {
			slackFormError(c, updateLastField, ErrItemNotAvailable.Error())
			return errAnswered
		}
		return err
	})
	switch {
	case errors.Is(err, errAnswered):
		return
	case !began:
		slackFormError(c, updateLastField, product.Name+" is unavailable. Try again.")
		return
	case err != nil:
		slackFormError(c, updateLastField, product.Name+" couldn't save these changes. Review the selected values and try again.")
		return
	}
	c.Status(http.StatusOK)
	go h.redrawCard(context.WithoutCancel(ctx), account, metadata.Card, metadata.Project+"-"+strconv.FormatInt(metadata.Number, 10), "Changes saved")
}
