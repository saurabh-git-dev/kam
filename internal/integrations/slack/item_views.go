package slack

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"kam/internal/contracts/chat"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

func (h Hub) ParseWorkKey(value string) (string, int64) {
	key, number, _ := strings.Cut(strings.ToUpper(strings.TrimSpace(value)), "-")
	parsed, err := strconv.ParseInt(number, 10, 64)
	if err != nil || !h.core.ValidProjectKey(key) || parsed < 1 {
		return "", 0
	}
	return key, parsed
}

func slackEscape(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

func (h Hub) ExistingItemView(ctx context.Context, actor uuid.UUID, action, selection, card string) (support.H, error) {
	key, number := h.ParseWorkKey(selection)
	if key == "" {
		if action == "details" {
			return nil, ErrItemNotAvailable
		}
		picker, err := h.slackItemPicker(ctx, actor, selection)
		if err != nil {
			return nil, err
		}
		return support.H{"type": "modal", "title": kit.Plain("Edit work item"), "callback_id": "pilot_choose_update",
			"submit": kit.Plain("Continue"), "close": kit.Plain("Cancel"), "blocks": []support.H{picker}}, nil
	}
	item, err := h.core.Item(ctx, nil, actor, key, number)
	if err != nil {
		return nil, errors.Join(ErrItemNotAvailable, err)
	}
	if action == "details" {
		return h.slackDetailsView(ctx, key, number, actor, item)
	}
	if !item.CanEdit {
		return nil, ErrItemNotAvailable
	}
	return h.slackUpdateView(ctx, key, number, actor, item, card)
}

type UpdateMetadata struct {
	Project string `json:"project"`
	Number  int64  `json:"number"`
	Card    string `json:"card,omitempty"`
}

func (h Hub) slackUpdateView(ctx context.Context, key string, number int64, actor uuid.UUID, item chat.Item, card string) (support.H, error) {
	choices, err := h.core.Choices(ctx, nil, actor, key, "", "", slackStaticOptionLimit+1)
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
	blocks = append(blocks, slackDateInput("Keep current due date"), h.slackOpenLink(key, item.ID))
	encoded, err := json.Marshal(UpdateMetadata{Project: key, Number: number, Card: card})
	if err != nil {
		return nil, err
	}
	return support.H{"type": "modal", "title": kit.Plain("Edit work item"), "callback_id": "pilot_update", "submit": kit.Plain("Save changes"),
		"close": kit.Plain("Cancel"), "blocks": blocks, "private_metadata": string(encoded)}, nil
}
