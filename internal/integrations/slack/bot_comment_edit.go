package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The Edit button under a comment that was just saved opens a form with that comment's text, which saves it again
// through core as its next version.
// commentRef names a comment of a work item, in its Edit button and the form's metadata.
type commentRef struct {
	Item    string `json:"item"`
	Comment int64  `json:"comment"`
}

func editCommentButton(item string, comment int64) support.H {
	return Button(editCommentAction, item+":"+strconv.FormatInt(comment, 10), "Edit")
}

func parseCommentRef(value string) (commentRef, bool) {
	item, id, _ := strings.Cut(value, ":")
	comment, err := strconv.ParseInt(id, 10, 64)
	return commentRef{Item: strings.ToUpper(item), Comment: comment}, err == nil && comment > 0 && itemKeyPattern.MatchString(item)
}

func (h handlers) openCommentEdit(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, payload InteractionPayload) {
	ref, ok := parseCommentRef(payload.Actions[0].Value)
	if !ok || payload.Trigger == "" || len(payload.Trigger) > 255 {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	err := h.commentForm(ctx, settings, account, payload.Trigger, ref)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		h.formProblem(ctx, settings, payload.Trigger, notOwnComment)
	case err != nil:
		h.ShortcutError(ctx, settings, payload.Trigger, err)
	}
	c.Status(http.StatusOK)
}

const notOwnComment = "This comment was deleted, or you can no longer edit it."

func (h handlers) commentForm(ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, trigger string, ref commentRef) error {
	actor, err := h.actor(ctx, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrLinkedActor
	}
	if err != nil {
		return err
	}
	key, number := h.ParseWorkKey(ref.Item)
	item, err := h.as(actor).Items.Item(ctx, key, number)
	var body string
	if err == nil {
		// Reading a comment to edit locks it, so it is a unit of work of its own.
		err = h.plug.Host.InTx(ctx, func(work host.Tx) error {
			var err error
			body, err = work.As(actor).Edits.OwnComment(ctx, key, item.ID, ref.Comment)
			return err
		})
	}
	if err != nil {
		return err
	}
	token, err := h.open(settings.EncryptedToken, TokenScope)
	if err != nil {
		return err
	}
	chat := Bot{Service: h.Service, Token: string(token), Account: account}
	blocks := append(slackContextSummary(key, number, item).blocks(), support.H{"type": "divider"},
		slackRichInput("comment", "Comment visible in "+product.Name, "Write a comment.", key))
	if err := chat.fillText(ctx, blocks, "comment", body); err != nil {
		return err
	}
	encoded, err := json.Marshal(ref)
	if err != nil {
		return err
	}
	return kit.Call(ctx, kit.Client, string(token), http.MethodPost, "views.open", support.H{"trigger_id": trigger,
		"view": support.H{"type": "modal", "title": kit.Plain("Edit comment"), "submit": kit.Plain("Save"), "close": kit.Plain("Cancel"),
			"callback_id": editCommentAction, "private_metadata": string(encoded), "blocks": blocks}}, nil)
}

func (h handlers) submitCommentEdit(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	var ref commentRef
	if !ViewID.MatchString(payload.View.ID) || json.Unmarshal([]byte(payload.View.Metadata), &ref) != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if _, ok := parseCommentRef(ref.Item + ":" + strconv.FormatInt(ref.Comment, 10)); !ok {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	key, number := h.ParseWorkKey(ref.Item)
	text, err := h.submittedText(ctx, account, key, commentAction, payload)
	if fieldError, ok := errors.AsType[ItemFieldError](err); ok {
		slackFormError(c, fieldError.Field, fieldError.Message)
		return
	}
	unavailable := product.Name + " is unavailable. Try submitting again."
	if err != nil {
		slackFormError(c, "comment", unavailable)
		return
	}
	var actor uuid.UUID
	var item host.Item
	began := false
	err = h.plug.Host.InTx(ctx, func(work host.Tx) error {
		began = true
		tx := work.Tx()
		var err error
		actor, err = h.actorInTx(ctx, work, account.TeamID, account.SlackUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			slackFormError(c, "comment", ErrLinkedActor.Error())
			return errAnswered
		}
		if err != nil {
			slackFormError(c, "comment", unavailable)
			return errAnswered
		}
		claimed, err := h.store.WithTx(tx).ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: payload.View.ID})
		if err != nil || claimed == 0 {
			if err != nil {
				slackFormError(c, "comment", unavailable)
			} else {
				c.Status(http.StatusOK)
			}
			return errAnswered
		}
		item, err = work.As(actor).Items.Item(ctx, key, number)
		if err == nil {
			err = work.As(actor).Edits.EditOwnComment(ctx, key, item.ID, ref.Comment, text)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			slackFormError(c, "comment", notOwnComment)
			return errAnswered
		}
		return err
	})
	switch {
	case errors.Is(err, errAnswered):
		return
	case !began:
		slackFormError(c, "comment", unavailable)
		return
	case err != nil:
		slackFormError(c, "comment", product.Name+" could not save this change. Try submitting again.")
		return
	}
	view := h.SavedView(ctx, actor, key, number, item.ID, "Comment saved", "Changed your comment on "+ref.Item+".")
	c.JSON(http.StatusOK, support.H{"response_action": "update", "view": view})
}
