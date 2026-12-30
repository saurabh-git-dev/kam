package slack

import (
	"context"
	"kam/internal/contracts/host"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

const slackStaticOptionLimit = 100

func ItemOption(item host.ItemChoice) support.H {
	key := item.ProjectKey + "-" + strconv.FormatInt(item.Number, 10)
	return support.H{"text": kit.Plain(support.Cut(key+" · "+kit.Title(item.Title), 75)), "value": key,
		"description": kit.Plain(support.Cut(item.State, 75))}
}

func (h Service) slackItemPicker(ctx context.Context, actor uuid.UUID, initial string) (support.H, error) {
	items, err := h.as(actor).Items.WritableItems(ctx, initial, false, slackStaticOptionLimit+1)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, ErrNoWritableItem
	}
	var element support.H
	placeholder := kit.Plain("Search by key or title")
	if len(items) > slackStaticOptionLimit {
		element = support.H{"type": "external_select", "action_id": "item", "min_query_length": 0, "placeholder": placeholder}
	} else {
		options := make([]support.H, 0, len(items))
		for _, item := range items {
			options = append(options, ItemOption(item))
		}
		element = support.H{"type": "static_select", "action_id": "item", "options": options, "placeholder": placeholder}
	}
	if option := ItemOption(items[0]); strings.EqualFold(option["value"].(string), initial) {
		element["initial_option"] = option
	}
	return support.H{"type": "input", "block_id": "item", "label": kit.Plain("Work item"), "element": element}, nil
}
