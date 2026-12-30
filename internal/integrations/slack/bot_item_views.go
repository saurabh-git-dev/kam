package slack

import (
	"context"
	"encoding/json"
	"errors"
	"kam/internal/contracts/host"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

func (h Service) ParseWorkKey(value string) (string, int64) {
	key, number, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(value)), "-")
	parsed, err := strconv.ParseInt(number, 10, 64)
	if err != nil || !h.items.ValidProjectKey(key) || parsed < 1 {
		return "", 0
	}
	return key, parsed
}

func slackEscape(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

func (h Service) ExistingItemView(ctx context.Context, account slackAccount, actor uuid.UUID, action, selection string, card cardPlace) (support.H, error) {
	key, number := h.ParseWorkKey(selection)
	if key == "" {
		if action == "details" {
			return nil, ErrItemNotAvailable
		}
		picker, err := h.slackItemPicker(ctx, actor, selection)
		if err != nil {
			return nil, err
		}
		return support.H{"type": "modal", "title": kit.Plain("Edit work item"), "callback_id": chooseUpdateAction,
			"submit": kit.Plain("Continue"), "close": kit.Plain("Cancel"), "blocks": []support.H{picker}}, nil
	}
	item, err := h.as(actor).Items.Item(ctx, key, number)
	if err != nil {
		return nil, errors.Join(ErrItemNotAvailable, err)
	}
	if action == "details" {
		return h.slackDetailsView(ctx, key, number, actor, item)
	}
	if !item.CanEdit {
		return nil, ErrItemNotAvailable
	}
	return h.slackUpdateView(ctx, account, key, number, actor, item, card)
}

type UpdateMetadata struct {
	Project string    `json:"project"`
	Number  int64     `json:"number"`
	Card    cardPlace `json:"card,omitzero"`
	// Description tells whether the description is still the one the form started with, and Shown whether the person
	// changed it in the form.
	Description string `json:"description,omitempty"`
	Shown       string `json:"shown,omitempty"`
}

func (h Service) slackUpdateView(ctx context.Context, account slackAccount, key string, number int64, actor uuid.UUID, item host.Item, card cardPlace) (support.H, error) {
	choices, err := h.as(actor).Items.Choices(ctx, key, "", "", slackStaticOptionLimit+1)
	if err != nil {
		return nil, err
	}
	byField := map[string][]support.H{
		"assignee": {NamedOption("clear", "Unassigned")}, "module": {NamedOption("clear", "No module")}, "cycle": {NamedOption("clear", "No cycle")},
	}
	for _, choice := range choices {
		byField[choice.Field] = append(byField[choice.Field], Option(choice.ID.String(), choice.Name))
	}
	byField["priority"] = slackPriorityOptions()
	blocks := append(slackContextSummary(key, number, item).blocks(), support.H{"type": "divider"})
	for _, field := range []struct{ id, label string }{
		{"status_" + key, "Status"}, {"priority", "Priority"}, {"assignee_" + key, "Assignee"}, {"module_" + key, "Module"}, {"cycle_" + key, "Cycle"},
	} {
		if options := byField[strings.ToLower(field.label)]; len(options) > 0 {
			block := slackCreateChoiceInput(field.id, field.label, options, true, false)
			block["element"].(support.H)["placeholder"] = kit.Plain("Keep current " + strings.ToLower(field.label))
			blocks = append(blocks, block)
		}
	}
	metadata := UpdateMetadata{Project: key, Number: number, Card: card}
	description, shown, err := h.descriptionInput(ctx, account, actor, key, item.Description)
	if err != nil {
		return nil, err
	}
	if description == nil {
		blocks = append(blocks, kit.Note("The description has formatting that Slack's text box can't keep. Edit it in "+product.Name+"."))
	} else {
		blocks = append(blocks, description)
		metadata.Description, metadata.Shown = textMark(item.Description), textMark(shown)
	}
	blocks = append(blocks, slackDateInput("Keep current due date"), h.slackOpenLink(key, item.ID))
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}
	return support.H{"type": "modal", "title": kit.Plain("Edit work item"), "callback_id": updateAction, "submit": kit.Plain("Save changes"),
		"close": kit.Plain("Cancel"), "blocks": blocks, "private_metadata": string(encoded)}, nil
}
