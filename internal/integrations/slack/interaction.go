package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var itemKeyPattern = regexp.MustCompile(`(?i)^[A-Z]{2,6}-[0-9]{1,19}$`)

func (h handlers) Interaction(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2300*time.Millisecond)
	defer cancel()
	form, settings, ok := h.verifiedSlackForm(c, ctx, interactionLimit)
	if !ok {
		return
	}
	var payload InteractionPayload
	if json.Unmarshal([]byte(form.Get("payload")), &payload) != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if payload.Team.ID != settings.TeamID || !kit.MemberID.MatchString(payload.User.ID) {
		h.web.Problem(c, http.StatusForbidden, "")
		return
	}
	actor := slackAccount{TeamID: settings.TeamID, SlackUserID: payload.User.ID}
	switch payload.Type {
	case "message_action":
		action := ""
		var files []string
		switch payload.CallbackID {
		case createFromMessageAction:
			action, files = "create", h.FileIDs(payload.Message.Files)
		case linkThreadAction:
			action = "link"
		}
		thread := payload.Message.ThreadTS
		if thread == "" {
			thread = payload.Message.TS
		}
		source := ThreadSource{Channel: payload.Channel.ID, Thread: thread}
		if action == "" || !source.Valid() {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
		if err := h.OpenItemModalWith(ctx, settings, actor, payload.Trigger, action, "", source, FormStart{Files: files}); err != nil {
			// A shortcut has no channel-wide response. Show feedback in a private modal when Slack accepts the trigger.
			h.ShortcutError(ctx, settings, payload.Trigger, err)
		}
		c.Status(http.StatusOK)
	case "view_submission":
		if payload.View.CallbackID == updateAction || payload.View.CallbackID == chooseUpdateAction {
			h.submitSlackUpdate(c, ctx, actor, payload)
			return
		}
		if payload.View.CallbackID == editCommentAction {
			h.submitCommentEdit(c, ctx, actor, payload)
			return
		}
		h.submitSlackItemModal(c, ctx, actor, payload)
	case "block_suggestion":
		if payload.BlockID == cardStatusBlock && strings.HasPrefix(payload.ActionID, StatusActionPrefix) {
			h.suggestSlackCardStatuses(c, ctx, actor, payload)
			return
		}
		if (payload.View.CallbackID == createAction || payload.View.CallbackID == updateAction) && payload.BlockID == payload.ActionID && payload.ActionID != "" {
			h.suggestSlackCreateChoices(c, ctx, actor, payload)
			return
		}
		h.suggestSlackItems(c, ctx, actor, payload)
	case "block_actions":
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, listPageAction) {
			h.changeSlackListPage(c, ctx, settings, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && (payload.Actions[0].ID == AnywayAction || strings.HasPrefix(payload.Actions[0].ID, StatusActionPrefix)) {
			h.changeSlackCardStatus(c, ctx, settings, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, choiceAction+":") {
			h.chooseAnswer(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, todoAction+":") {
			h.moveToTodo(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, planAction+":") {
			h.pressPlan(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, heldAction+":") {
			h.heldAnswer(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && (payload.Actions[0].ID == shareAction || payload.Actions[0].ID == shareCancel) {
			h.shareAnswer(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, ReminderActionPrefix) {
			h.reminderAction(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && payload.Actions[0].ID == syncOffAction {
			h.turnSyncOff(c, ctx, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && strings.HasPrefix(payload.Actions[0].ID, BotActionPrefix) {
			h.botAction(c, ctx, settings, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && payload.Actions[0].ID == editCommentAction {
			h.openCommentEdit(c, ctx, settings, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && payload.Actions[0].ID == refreshAction {
			h.refreshSlackCard(c, ctx, settings, actor, payload)
			return
		}
		if payload.View.CallbackID == createAction && len(payload.Actions) == 1 && payload.Actions[0].ID == "project" {
			h.updateSlackCreateView(c, ctx, settings, actor, payload)
			return
		}
		if len(payload.Actions) == 1 && (payload.Actions[0].ID == connectAction || payload.Actions[0].ID == openAction) {
			c.Status(http.StatusOK)
			return
		}
		if len(payload.Actions) != 1 || !itemKeyPattern.MatchString(payload.Actions[0].Value) {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
		action, rowKey, isRow := strings.Cut(strings.TrimPrefix(payload.Actions[0].ID, actionPrefix), ":")
		if isRow && (rowKey != payload.Actions[0].Value || action != "details" && action != "update") {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
		if action != "comment" && action != "update" && action != "details" {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
		if err := h.OpenItemModalWith(ctx, settings, actor, payload.Trigger, action, payload.Actions[0].Value, ThreadSource{}, FormStart{card: payload.card()}); err != nil {
			h.ShortcutError(ctx, settings, payload.Trigger, err)
		}
		c.Status(http.StatusOK)
	default:
		h.web.Problem(c, http.StatusBadRequest, "")
	}
}

func slackFormError(c *gin.Context, field, message string) {
	c.JSON(http.StatusOK, support.H{"response_action": "errors", "errors": support.H{field: message}})
}

func (h handlers) submitSlackItemModal(c *gin.Context, ctx context.Context, account slackAccount, payload InteractionPayload) {
	action, field := payload.View.CallbackID, "item"
	if action == createAction {
		field = "project"
	}
	if !ViewID.MatchString(payload.View.ID) || (action != createAction && action != linkAction && action != commentAction) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	var metadata ItemMetadata
	err := json.Unmarshal([]byte(payload.View.Metadata), &metadata)
	source := metadata.ThreadSource
	if action == commentAction && metadata.Item != "" {
		field = "comment"
	}
	if err != nil || (source != (ThreadSource{}) && !source.Valid()) || (action == linkAction && !source.Valid()) {
		slackFormError(c, field, "Open a fresh form and try again.")
		return
	}
	var key string
	var number int64

	if action == createAction {
		key = strings.ToUpper(payload.Input("project"))
		if title := payload.Input("title"); title == "" || utf8.RuneCountInString(title) > 250 {
			slackFormError(c, "title", "Enter a title of up to 250 characters.")
			return
		}

	} else {
		var numberText string
		selection := payload.Input("item")
		if selection == "" {
			selection = metadata.Item
		}
		key, numberText, _ = strings.Cut(strings.ToUpper(selection), "-")
		number, _ = strconv.ParseInt(numberText, 10, 64)
	}
	if !h.items.ValidProjectKey(key) || (action != createAction && number < 1) {
		slackFormError(c, field, "Enter a valid "+product.Name+" project or work item key.")
		return
	}
	text, err := h.submittedText(ctx, account, key, action, payload)
	if fieldError, ok := errors.AsType[ItemFieldError](err); ok {
		slackFormError(c, fieldError.Field, fieldError.Message)
		return
	}
	if err != nil {
		slackFormError(c, field, product.Name+" is unavailable. Try submitting again.")
		return
	}
	var actor, id uuid.UUID
	var files []string
	var synced *syncedThread
	began := false
	err = h.plug.Host.InTx(ctx, func(work host.Tx) error {
		began = true
		tx := work.Tx()
		var err error
		actor, err = h.actorInTx(ctx, work, account.TeamID, account.SlackUserID)
		if errors.Is(err, pgx.ErrNoRows) {
			slackFormError(c, field, ErrLinkedActor.Error())
			return errAnswered
		}
		if err != nil {
			slackFormError(c, field, product.Name+" is unavailable. Try submitting again.")
			return errAnswered
		}
		claimed, err := h.store.WithTx(tx).ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: account.TeamID, ViewID: payload.View.ID})
		if err != nil {
			slackFormError(c, field, product.Name+" is unavailable. Try submitting again.")
			return errAnswered
		}
		if claimed == 0 {
			c.Status(http.StatusOK)
			return errAnswered
		}
		if len(payload.View.State.Values["files"]["files"].Selections) > 0 {
			files = ValidFiles(metadata.Files)
		}
		var before []host.Found
		if source.Valid() && action == linkAction {
			if before, err = work.As(actor).Discussions.LinkedItems(ctx, source.place()); err != nil {
				return err
			}
		}
		id, number, err = h.SaveItemAction(ctx, work, account, actor, action, key, number, payload, text, source, files, metadata.Origin)
		if err == nil && source.Valid() && action != commentAction && !slices.ContainsFunc(before, func(found host.Found) bool { return found.ID == id }) {
			synced = &syncedThread{Source: source, Actor: actor}
		}
		if fieldError, ok := errors.AsType[ItemFieldError](err); ok {
			slackFormError(c, fieldError.Field, fieldError.Message)
			return errAnswered
		}
		if errors.Is(err, pgx.ErrNoRows) {
			slackFormError(c, field, "You don't have permission to update this work item or project.")
			return errAnswered
		}
		return err
	})
	switch {
	case errors.Is(err, errAnswered):
		return
	case !began:
		slackFormError(c, field, product.Name+" is unavailable. Try submitting again.")
		return
	case err != nil:
		slackFormError(c, field, product.Name+" could not save this change. Try submitting again.")
		return
	}
	result := key + "-" + strconv.FormatInt(number, 10)
	if action == commentAction {
		c.Status(http.StatusOK)
		go h.redrawCard(context.WithoutCancel(ctx), account, metadata.Card, result, "Comment added")
		return
	}
	if synced != nil {
		synced.Item = result
		h.announceSynced(ctx, synced)
	}
	title := map[string]string{createAction: "Work item created", linkAction: "Thread synced"}[action]
	message := map[string]string{createAction: "Created ", linkAction: "Synced the thread to "}[action] + result + "." + FilesNote(files)
	view := h.SavedView(ctx, actor, key, number, id, title, message)
	c.JSON(http.StatusOK, support.H{"response_action": "update", "view": view})
}
